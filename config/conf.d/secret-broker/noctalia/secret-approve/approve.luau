--!nonstrict
-- Окно одобрения запроса к посреднику секретов.
--
-- Открывает брокер: `noctalia msg panel-open dotfox/secret-approve:approve <id>:<ключ>` (или
-- approve-quiet — то же окно без клавиатуры, когда окно запросчика не в фокусе). Данные запроса
-- (кто, какие записи и поля, куда, команда) — `sb approver show <id>`, ответ —
-- `sb approver decide <id> <решение> <ключ>`: ключ брокер дал только этому экземпляру окна.
-- Значений секретов здесь нет и быть не может: брокер отдаёт их только самому `sb run`.
--
-- Спокойно, как системные окна macOS: один шрифт (Inter), два кегля, два начертания, все строки —
-- из translations/. На виду — кто и что хочет использовать, что нужно и куда уйдёт, причина;
-- остальное под «Подробнее». Таймера нет (его нет ни у 1Password, ни у Связки ключей, ни у
-- ssh-add -c): брокер сам откажет, если никто не ответит (policy.toml, defaults.timeout).
--
-- «Отклонить» / «Разрешить» (Enter) + переключатель «Не спрашивать снова в этом терминале» — как
-- сессия 1Password CLI: пока пользуются (10 мин без использования, 12 ч максимум), пока жива вкладка.
-- Клавиши (только в approve): Enter — «Разрешить», Esc — закрыть = «Отклонить».
-- Кнопки и Enter работают через 0,6 с после показа, чтобы Enter, нажатый в редакторе, не одобрил запрос.

local SB = "/usr/local/bin/sb"
local ARM_MS = 600
local TITLE_SIZE = 15
local BODY_SIZE = 13

local id = nil
local token = nil -- ключ окна от брокера; без него решение не примут
local req = nil -- сводка запроса из брокера
local who = "" -- имя запросчика словами, считается один раз на запрос
local itemNames = {} -- id записи → название словами
local decided = false
local armed = false
local remember = false -- «Не спрашивать снова в этом терминале»
local shownAt = 0
local details = false
local detailsHover = false
local loadError = nil

local function tr(key, subst)
  return noctalia.tr(key, subst)
end

-- перевод, если он есть; нет — nil (tr возвращает сам ключ)
local function trMaybe(key, subst)
  local s = tr(key, subst)
  if s == key then
    return nil
  end
  return s
end

-- русское множественное: 1 запись, 2 записи, 5 записей; английское: 1 item, 2 items
local function pluralKey(base, n)
  if tr("plural_rule") == "ru" then
    local m10, m100 = n % 10, n % 100
    if m10 == 1 and m100 ~= 11 then
      return base .. ".one"
    elseif m10 >= 2 and m10 <= 4 and (m100 < 12 or m100 > 14) then
      return base .. ".few"
    end
    return base .. ".many"
  end
  return if n == 1 then base .. ".one" else base .. ".other"
end

local KNOWN_FIELDS = { password = true, username = true, totp = true, notes = true, uri = true }

-- (ключ перевода, подстановка) для поля записи: password → field.password, fields.X → field.custom
local function fieldKey(prefix, f)
  if KNOWN_FIELDS[f] then
    return prefix .. f, nil
  end
  local custom = string.match(f, "^fields%.(.+)$")
  return prefix .. "custom", { name = custom or f }
end

local function joinFields(fields)
  local names = {}
  for _, f in fields do
    local key, subst = fieldKey("field.", f)
    table.insert(names, tr(key, subst))
  end
  if #names <= 1 then
    return names[1] or ""
  end
  local last = table.remove(names)
  return table.concat(names, ", ") .. tr("and") .. last
end

-- «Нужны: пароль и одноразовый код» / «Нужен: пароль»
local function needText(fields)
  if #fields == 1 then
    local key, subst = fieldKey("need.one.", fields[1])
    return tr(key, subst)
  end
  return tr("need.many", { fields = joinFields(fields) })
end

-- Кто просит — словами. Известный запросчик — имя из переводов (requester.<name>), иначе title из
-- policy.toml; по SSH — «Команда по SSH» (откуда — в подробностях); неизвестный — имя его
-- бинарника; процесс уже завершился — «Фоновая команда <имя команды>».
local function requesterName()
  local w = req.who
  if w.known then
    return trMaybe("requester." .. w.name) or (if w.title ~= "" then w.title else w.name)
  end
  if w.via_ssh then
    return tr("who.ssh")
  end
  if req.app and req.app ~= "" then
    return req.app
  end
  if req.command_name and req.command_name ~= "" then
    return tr("who.background", { name = req.command_name })
  end
  return tr("who.unknown")
end

local function label(text, color, opts)
  local p = { text = text, color = color or "on_surface_variant", fontSize = BODY_SIZE, maxLines = 3 }
  if opts then
    for k, v in opts do
      p[k] = v
    end
  end
  return ui.label(p)
end

local function decide(decision)
  if decided or not armed or id == nil or token == nil then
    return
  end
  decided = true
  noctalia.runAsync({ SB, "approver", "decide", id, decision, token }, function(res)
    if res.exitCode ~= 0 then
      noctalia.log("secret-approve: decide " .. decision .. " failed: " .. (res.stderr or ""))
    end
  end, 5000)
  panel.close()
end

function onAllow()
  decide(if remember and req ~= nil and req.grant_ttl_s > 0 then "allow_ttl" else "allow_once")
end

function onDeny()
  decide("deny")
end

function onToggleDetails()
  details = not details
  render()
end

function onToggleRemember()
  if armed then
    remember = not remember
    render()
  end
end

local function fact(name, value)
  -- подпись — в колонке фиксированной ширины, чтобы значения стояли ровно
  return ui.row({ gap = 12, align = "start" }, {
    ui.column({ width = 96 }, { label(name) }),
    label(value, "on_surface", { flexGrow = 1 }),
  })
end

local function detailRows()
  local d = {}
  if req.command ~= "" then
    table.insert(d, fact(tr("fact.command"), req.command))
  end
  table.insert(d, fact(tr("fact.cwd"), req.cwd))
  if req.who.via_ssh and req.ssh_from and req.ssh_from ~= "" then
    table.insert(d, fact(tr("fact.from"), tr("from.ssh", { host = req.ssh_from })))
  elseif req.who.terminal and req.who.terminal ~= "" then
    table.insert(d, fact(tr("fact.from"), tr("from.terminal", { name = req.who.terminal })))
  end
  if req.who.process and req.who.process.exe ~= "" then
    table.insert(d, fact(tr("fact.program"), req.who.process.exe))
  end
  if (req.coalesced or 1) > 1 then
    table.insert(d, fact(tr("fact.coalesced"), tostring(req.coalesced)))
  end
  return d
end

function render()
  if req == nil then
    panel.render(ui.column({ gap = 16, padding = 8 }, {
      label(loadError or tr("loading")),
      ui.row({ justify = "end" }, {
        ui.button({ text = tr("button.close"), fontSize = BODY_SIZE, variant = "default", onClick = function() panel.close() end }),
      }),
    }))
    return
  end

  -- шапка: кто и что хочет использовать; что нужно и куда уйдёт; причина со слов программы
  local head = {}
  local cmd = if req.command_name ~= "" then req.command_name else "—"
  local n = #req.items
  local titleText
  if n == 1 then
    titleText = tr("title.one", { who = who, item = itemNames[req.items[1].item] })
  else
    titleText = tr(pluralKey("title.many", n), { who = who, n = tostring(n) })
  end
  table.insert(head, ui.label({ text = titleText, fontSize = TITLE_SIZE, fontWeight = "semibold", color = "on_surface", maxLines = 3 }))
  if n == 1 then
    local it = req.items[1]
    -- что нужно и куда уйдёт — двумя короткими строками: склейка через «·» рвалась на имени команды
    table.insert(head, label(needText(it.fields)))
    if req.delivery ~= "stdout" then
      table.insert(head, label(tr(if #it.fields == 1 then "dest.env.one" else "dest.env.many", { cmd = cmd })))
    end
  else
    for _, it in req.items do
      table.insert(head, label(itemNames[it.item] .. " — " .. joinFields(it.fields)))
    end
    if req.delivery ~= "stdout" then
      table.insert(head, label(tr("dest.env.all", { cmd = cmd })))
    end
  end
  if req.delivery == "stdout" then
    -- единственный цветной текст в окне: значение увидит модель
    table.insert(head, label(tr("dest.stdout"), "error"))
  end
  if req.reason and req.reason ~= "" then
    table.insert(head, label(tr("reason.quoted", { text = req.reason })))
  end

  local body = { ui.column({ gap = 4 }, head) }

  -- подробности свёрнуты: строка-раскрывашка вровень с текстом
  local discColor = if detailsHover then "on_surface" else "on_surface_variant"
  local more = {
    ui.row({}, {
      ui.row({
        gap = 2,
        align = "center",
        onClick = "onToggleDetails",
        onHover = function(state)
          detailsHover = state == "true"
          render()
        end,
      }, {
        ui.glyph({ name = if details then "chevron-down" else "chevron-right", size = BODY_SIZE, color = discColor }),
        label(tr("details"), discColor),
      }),
      ui.spacer({ flexGrow = 1 }),
    }),
  }
  if details then
    table.insert(more, ui.column({ gap = 4, paddingH = 16 }, detailRows()))
  end
  table.insert(body, ui.column({ gap = 8 }, more))

  -- «Не спрашивать снова в этом терминале» — только где правило это разрешает (grant_ttl > 0)
  if req.grant_ttl_s > 0 then
    table.insert(body, ui.row({ gap = 8, align = "center" }, {
      ui.toggle({
        checked = remember,
        enabled = armed,
        onChange = function(v)
          remember = v == "true"
          render()
        end,
      }),
      ui.row({ onClick = "onToggleRemember" }, { label(tr("remember"), "on_surface") }),
      ui.spacer({ flexGrow = 1 }),
    }))
  end

  -- «Отклонить» слева, «Разрешить» — единственная залитая и кнопка по умолчанию (Enter), справа
  table.insert(body, ui.row({ gap = 8, align = "center" }, {
    ui.button({ text = tr("button.deny"), fontSize = BODY_SIZE, variant = "default", enabled = armed, onClick = "onDeny" }),
    ui.spacer({ flexGrow = 1 }),
    ui.button({ text = tr("button.allow"), fontSize = BODY_SIZE, variant = "primary", enabled = armed, onClick = "onAllow" }),
  }))

  panel.render(ui.column({ gap = 16, padding = 8 }, body))
end

function onOpen(context)
  id, token = nil, nil
  if type(context) == "string" then
    local i, t = string.match(noctalia.string.trim(context), "^(%x+):(%x+)$")
    id, token = i, t
  end
  req = nil
  who = ""
  itemNames = {}
  decided = false
  armed = false
  remember = false
  details = false
  detailsHover = false
  loadError = nil
  shownAt = noctalia.nowMs()
  panel.setNeedsFrameTick(true)
  panel.setWantsSecondTicks(true)
  render()
  if id == nil then
    -- открыли не брокером — без ключа ответить всё равно нельзя
    loadError = tr("error.bad_reply")
    render()
    return
  end
  noctalia.runAsync({ SB, "approver", "show", id }, function(res)
    if res.exitCode ~= 0 then
      -- запрос уже решён или истёк — закрываемся без ответа
      noctalia.log("secret-approve: show failed: " .. (res.stderr or ""))
      decided = true
      panel.close()
      return
    end
    local data = noctalia.json.decode(res.stdout)
    if type(data) ~= "table" or type(data.items) ~= "table" or type(data.who) ~= "table" then
      loadError = tr("error.bad_reply")
      render()
      return
    end
    req = data
    who = requesterName()
    -- название записи: перевод item.<id> (служебные записи вроде самопроверки), иначе title из items.toml
    for _, it in req.items do
      itemNames[it.item] = trMaybe("item." .. it.item) or it.title
    end
    render()
  end, 5000)
end

-- задержка против промаха: кнопки оживают через ARM_MS после показа. Кадры — для точности,
-- update() раз в секунду — запасной путь, если кадров не будет.
-- (Серая «Разрешить» под курсором — это наведение: hover в Noctalia заменяет заливку.)
local function tryArm()
  if not armed and noctalia.nowMs() - shownAt >= ARM_MS then
    armed = true
    panel.setNeedsFrameTick(false)
    panel.setWantsSecondTicks(false)
    return true
  end
  return false
end

function onFrameTick(_deltaMs)
  if tryArm() then
    render()
  end
end

function update()
  if tryArm() then
    render()
  end
end

function onKey(chord, pressed)
  if pressed and chord == "Return" then
    onAllow()
  end
end

-- Esc, закрытие брокером (таймаут, блокировка экрана), любое закрытие без ответа = «Отклонить».
-- Если окно закрыл брокер, он уже сменил ключ — этот отказ не засчитается.
function onClose()
  panel.setWantsSecondTicks(false)
  panel.setNeedsFrameTick(false)
  if not decided and id ~= nil and token ~= nil then
    decided = true
    noctalia.runAsync({ SB, "approver", "decide", id, "deny", token }, function(_res) end, 5000)
  end
  req = nil
end
