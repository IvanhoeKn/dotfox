--!nonstrict
-- Окно одобрения запроса к посреднику секретов.
--
-- Открывает брокер: `noctalia msg panel-open dotfox/secret-approve:approve <id>:<ключ>` (или
-- approve-quiet — то же окно без клавиатуры, когда окно запросчика не в фокусе). Данные запроса
-- (кто, какие записи и поля, куда, команда) — `sb approver show <id>`, ответ —
-- `sb approver decide <id> <решение> <ключ>`: ключ брокер дал только этому экземпляру окна.
-- Значений секретов здесь нет и быть не может: брокер отдаёт их только самому `sb run`.
--
-- На виду — кто и к чему просит доступ, что нужно и куда уйдёт, причина со слов программы.
-- Остальное (команда, папка, цепочка процессов, SSH, правило) — под «Подробнее».
--
-- Клавиши (только в approve): Enter — «Разрешить» (один раз), Esc — закрыть = «Отклонить».
-- Кнопки и Enter работают через 0,6 с после показа, чтобы Enter, нажатый в редакторе, не одобрил запрос.

local SB = "/usr/local/bin/sb"
local ARM_MS = 600

local id = nil
local token = nil -- ключ окна от брокера; без него решение не примут
local req = nil -- сводка запроса из брокера
local who = "" -- имя запросчика словами, считается один раз на запрос
local decided = false
local armed = false
local shownAt = 0 -- noctalia.nowMs() в момент открытия панели (для задержки против промаха)
local openedAt = 0 -- noctalia.nowMs() в момент получения сводки
local details = false
local detailsHover = false
local loadError = nil

local function tr(key, subst)
  return noctalia.tr(key, subst)
end

-- русское множественное: 1 минуту, 2 минуты, 5 минут; английское: 1 minute, 15 minutes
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
-- policy.toml; по SSH — откуда; неизвестный — имя его бинарника; процесс уже завершился —
-- «фоновая команда <имя команды>».
local function requesterName()
  local w = req.who
  if w.known then
    local key = "requester." .. w.name
    local s = tr(key)
    if s ~= key then
      return s
    end
    return if w.title ~= "" then w.title else w.name
  end
  if w.via_ssh then
    if req.ssh_from and req.ssh_from ~= "" then
      return tr("who.ssh_from", { host = req.ssh_from })
    end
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

local function remainingS()
  if req == nil then
    return 0
  end
  local left = req.expires_in_s - (noctalia.nowMs() - openedAt) / 1000
  return math.max(0, left)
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

function onAllowOnce()
  decide("allow_once")
end

function onAllowTTL()
  decide("allow_ttl")
end

function onDeny()
  decide("deny")
end

function onToggleDetails()
  details = not details
  render()
end

local function fact(label, value, color, mono)
  -- подпись — в колонке фиксированной ширины, чтобы значения стояли ровно
  return ui.row({ gap = 12, align = "start" }, {
    ui.column({ width = 112 }, { ui.label({ text = label, color = "on_surface_variant", fontSize = 12 }) }),
    ui.label({
      text = value,
      color = color or "on_surface",
      fontFamily = if mono then "JetBrains Mono" else nil,
      fontSize = 12,
      flexGrow = 1,
      maxLines = 3,
    }),
  })
end

local function detailRows()
  local d = {}
  if req.command ~= "" then
    table.insert(d, fact(tr("fact.command"), req.command, nil, true))
  end
  table.insert(d, fact(tr("fact.cwd"), req.cwd, nil, true))
  if req.who.process and req.who.process.exe ~= "" then
    table.insert(d, fact(tr("fact.program"), req.who.process.exe, nil, true))
  end
  table.insert(d, fact(tr("fact.chain"), table.concat(req.chain, " ← "), nil, true))
  if req.who.via_ssh and req.ssh_from and req.ssh_from ~= "" then
    table.insert(d, fact(tr("fact.ssh"), tr("fact.ssh_from", { host = req.ssh_from })))
  end
  for _, it in req.items do
    local name = if it.title ~= it.item then it.title .. " (" .. it.item .. ")" else it.item
    table.insert(d, fact(tr("fact.item"), name .. " · " .. it.backend))
  end
  table.insert(d, fact(tr("fact.rule"), req.rule, "on_surface_variant", true))
  if (req.coalesced or 1) > 1 then
    table.insert(d, fact(tr("fact.coalesced"), tostring(req.coalesced)))
  end
  return d
end

function render()
  if req == nil then
    panel.render(ui.column({ gap = 12, padding = 8 }, {
      ui.label({ text = loadError or tr("loading"), color = "on_surface_variant" }),
      ui.row({ justify = "end" }, {
        ui.button({ text = tr("button.close"), variant = "default", onClick = function() panel.close() end }),
      }),
    }))
    return
  end

  -- шапка: кто + к чему, что нужно и куда уйдёт, причина со слов программы
  local head = {}
  local cmd = if req.command_name ~= "" then req.command_name else "—"
  if #req.items == 1 then
    local it = req.items[1]
    table.insert(head, ui.label({
      text = tr("title.one", { who = who, item = it.title }),
      fontSize = 16, fontWeight = "semibold", maxLines = 3,
    }))
    local line = needText(it.fields)
    if req.delivery ~= "stdout" then
      local dest = tr(if #it.fields == 1 then "dest.env.one" else "dest.env.many", { cmd = cmd })
      line = line .. " · " .. dest
    end
    table.insert(head, ui.label({ text = line, color = "on_surface_variant", maxLines = 3 }))
  else
    local n = #req.items
    table.insert(head, ui.label({
      text = tr(pluralKey("title.many", n), { who = who, n = tostring(n) }),
      fontSize = 16, fontWeight = "semibold", maxLines = 3,
    }))
    local rows = {}
    for _, it in req.items do
      table.insert(rows, ui.label({ text = it.title .. " — " .. joinFields(it.fields), color = "on_surface_variant", maxLines = 2 }))
    end
    if req.delivery ~= "stdout" then
      table.insert(rows, ui.label({ text = tr("dest.env.all", { cmd = cmd }), color = "on_surface_variant" }))
    end
    table.insert(head, ui.column({ gap = 2 }, rows))
  end
  if req.delivery == "stdout" then
    -- единственный цветной текст в окне: значение увидит модель
    table.insert(head, ui.label({ text = tr("dest.stdout"), color = "error", maxLines = 2 }))
  end
  if req.reason and req.reason ~= "" then
    table.insert(head, ui.label({ text = tr("reason.quoted", { text = req.reason }), color = "on_surface", maxLines = 3 }))
  end

  local body = { ui.column({ gap = 6 }, head) }

  -- подробности свёрнуты: строка-раскрывашка вровень с текстом (у кнопки свои поля — край прыгает)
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
        ui.glyph({ name = if details then "chevron-down" else "chevron-right", size = 14, color = discColor }),
        ui.label({ text = tr("button.details"), color = discColor }),
      }),
      ui.spacer({ flexGrow = 1 }),
    }),
  }
  if details then
    table.insert(more, ui.column({ gap = 6, padding = 12, fill = "surface_container", radius = 6 }, detailRows()))
  end
  table.insert(body, ui.column({ gap = 8 }, more))

  -- таймер: сколько осталось до автоматического отказа. Нейтральный: это не «важно», а справка.
  local left = remainingS()
  table.insert(body, ui.column({ gap = 4 }, {
    ui.progress({
      progress = if req.timeout_s > 0 then left / req.timeout_s else 0,
      fill = "on_surface_variant/0.5", track = "outline_variant", height = 2,
    }),
    ui.label({
      text = tr("timer", { s = tostring(math.ceil(left)) })
        .. (if req.queue > 0 then " · " .. tr("queue", { n = tostring(req.queue) }) else ""),
      color = "on_surface_variant",
      fontSize = 12,
    }),
  }))

  -- «Отклонить» слева, «Разрешить» — единственная залитая и кнопка по умолчанию (Enter), справа
  local buttons = {
    ui.button({ text = tr("button.deny"), variant = "default", enabled = armed, onClick = "onDeny" }),
    ui.spacer({ flexGrow = 1 }),
  }
  if req.grant_ttl_s > 0 then
    local min = math.floor(req.grant_ttl_s / 60)
    table.insert(buttons, ui.button({
      text = tr(pluralKey("button.allow_ttl", min), { n = tostring(min) }),
      variant = "default",
      enabled = armed,
      onClick = "onAllowTTL",
    }))
  end
  table.insert(buttons, ui.button({ text = tr("button.allow"), variant = "primary", enabled = armed, onClick = "onAllowOnce" }))
  table.insert(body, ui.row({ gap = 8, align = "center" }, buttons))

  panel.render(ui.column({ gap = 14, padding = 8 }, body))
end

function onOpen(context)
  id, token = nil, nil
  if type(context) == "string" then
    local i, t = string.match(noctalia.string.trim(context), "^(%x+):(%x+)$")
    id, token = i, t
  end
  req = nil
  who = ""
  decided = false
  armed = false
  details = false
  detailsHover = false
  loadError = nil
  shownAt = noctalia.nowMs()
  panel.setNeedsFrameTick(true)
  panel.setWantsSecondTicks(true)
  render()
  if id == nil then
    -- открыли не брокером (или старый формат) — без ключа ответить всё равно нельзя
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
    openedAt = noctalia.nowMs()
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
    return true
  end
  return false
end

function onFrameTick(_deltaMs)
  if tryArm() then
    render()
  end
end

-- раз в секунду: таймер (и запасной путь для задержки)
function update()
  tryArm()
  if req ~= nil and not decided then
    render()
  end
end

function onKey(chord, pressed)
  if pressed and chord == "Return" then
    onAllowOnce()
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
