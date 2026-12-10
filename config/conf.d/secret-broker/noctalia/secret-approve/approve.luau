--!nonstrict
-- Окно одобрения запроса к посреднику секретов.
--
-- Открывает брокер: `noctalia msg panel-open dotfox/secret-approve:approve <id>`. Данные запроса
-- (кто, какие записи и поля, куда, команда) — `sb approver show <id>`, ответ — `sb approver decide`.
-- Значений секретов здесь нет и быть не может: брокер отдаёт их только самому `sb run`.
--
-- Клавиши: Enter — «Разрешить» (один раз), Esc — закрыть = «Отклонить». Кнопки и Enter
-- работают через 0,6 с после показа, чтобы Enter, нажатый в редакторе, не одобрил запрос.

local SB = "/usr/local/bin/sb"
local ARM_MS = 600

local id = nil
local req = nil -- сводка запроса из брокера
local decided = false
local armed = false
local shownAt = 0 -- noctalia.nowMs() в момент открытия панели (для задержки против промаха)
local openedAt = 0 -- noctalia.nowMs() в момент получения сводки
local details = false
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

local function fieldName(f)
  if f == "password" or f == "username" or f == "totp" or f == "notes" or f == "uri" then
    return tr("field." .. f)
  end
  local custom = string.match(f, "^fields%.(.+)$")
  if custom then
    return tr("field.custom", { name = custom })
  end
  return f
end

local function joinFields(fields)
  local names = {}
  for _, f in fields do
    table.insert(names, fieldName(f))
  end
  if #names <= 1 then
    return names[1] or ""
  end
  local last = table.remove(names)
  return table.concat(names, ", ") .. tr("and") .. last
end

local function whoTitle()
  local w = req.who
  if w.known and w.title ~= "" then
    return w.title
  end
  if w.kind == "remote" then
    return tr("who.remote")
  end
  local comm = w.process and w.process.comm
  if comm == nil or comm == "" then
    -- родитель sb уже завершился (sb запустили в фоне и бросили) — кто просил, не узнать
    return tr("who.detached")
  end
  return tr("who.program", { name = comm })
end

local function remainingS()
  if req == nil then
    return 0
  end
  local left = req.expires_in_s - (noctalia.nowMs() - openedAt) / 1000
  return math.max(0, left)
end

local function decide(decision)
  if decided or not armed or id == nil then
    return
  end
  decided = true
  noctalia.runAsync({ SB, "approver", "decide", id, decision }, function(res)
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
    ui.column({ width = 104 }, { ui.label({ text = label, color = "on_surface_variant" }) }),
    ui.label({
      text = value,
      color = color or "on_surface",
      fontFamily = if mono then "JetBrains Mono" else nil,
      fontSize = if mono then 12 else nil,
      flexGrow = 1,
      maxLines = 3,
    }),
  })
end

function render()
  if req == nil then
    panel.render(ui.column({ gap = 12, padding = 8 }, {
      ui.label({ text = loadError or tr("loading"), color = "on_surface_variant" }),
      ui.row({ justify = "end" }, {
        ui.button({ text = tr("button.close"), variant = "ghost", onClick = function() panel.close() end }),
      }),
    }))
    return
  end

  local title
  if #req.items == 1 then
    title = tr("title.one", { who = whoTitle(), fields = joinFields(req.items[1].fields) })
  else
    title = tr("title.many", { who = whoTitle() })
  end

  local body = {
    ui.label({ text = title, fontSize = 16, fontWeight = "semibold", maxLines = 3 }),
  }

  -- что: запись и поля (по строке на запись)
  for _, it in req.items do
    local name = it.title
    if it.title ~= it.item then
      name = it.title .. " (" .. it.item .. ")"
    end
    if #req.items == 1 then
      table.insert(body, ui.label({ text = name .. " · " .. it.backend, color = "on_surface_variant" }))
    else
      table.insert(body, fact(name, joinFields(it.fields)))
    end
  end

  local facts = {}
  -- «кто» в строке фактов: имя запросчика или программа, плюс откуда (SSH / эмулятор терминала)
  local comm = req.who.process and req.who.process.comm
  local whoLine = if req.who.known or comm == nil or comm == "" then whoTitle() else comm
  if req.who.via_ssh then
    whoLine = whoLine .. " · " .. tr("who.via_ssh")
  elseif req.who.terminal ~= "" then
    whoLine = whoLine .. " · " .. req.who.terminal
  end
  table.insert(facts, fact(tr("fact.who"), whoLine))
  if req.delivery == "stdout" then
    table.insert(facts, fact(tr("fact.delivery"), tr("delivery.stdout"), "error"))
  else
    table.insert(facts, fact(tr("fact.delivery"), tr("delivery.env")))
  end
  table.insert(body, ui.column({ gap = 6, padding = 12, fill = "surface_container", radius = 8 }, facts))

  -- подробности свёрнуты
  table.insert(body, ui.row({ justify = "start" }, {
    ui.button({
      text = if details then tr("button.hide_details") else tr("button.details"),
      variant = "ghost",
      controlSize = "sm",
      onClick = "onToggleDetails",
    }),
  }))
  if details then
    local d = {}
    if req.command ~= "" then
      table.insert(d, fact(tr("fact.command"), req.command, nil, true))
    end
    table.insert(d, fact(tr("fact.cwd"), req.cwd, nil, true))
    if req.who.process and req.who.process.exe ~= "" then
      table.insert(d, fact(tr("fact.program"), req.who.process.exe, nil, true))
    end
    table.insert(d, fact(tr("fact.chain"), table.concat(req.chain, " ← "), nil, true))
    if req.reason and req.reason ~= "" then
      table.insert(d, fact(tr("fact.reason"), "«" .. req.reason .. "» — " .. tr("reason.unverified"), "on_surface_variant"))
    end
    table.insert(d, fact(tr("fact.rule"), req.rule, "on_surface_variant", true))
    table.insert(d, fact(tr("fact.request"), req.id, "on_surface_variant", true))
    table.insert(body, ui.column({ gap = 6, paddingH = 4 }, d))
  end

  -- таймер: сколько осталось до автоматического отказа
  local left = remainingS()
  table.insert(body, ui.column({ gap = 4 }, {
    ui.progress({ progress = if req.timeout_s > 0 then left / req.timeout_s else 0, fill = "primary", track = "outline_variant", height = 3 }),
    ui.label({
      text = tr("timer", { s = tostring(math.ceil(left)) })
        .. (if req.queue > 0 then " · " .. tr("queue", { n = tostring(req.queue) }) else ""),
      color = "on_surface_variant",
      fontSize = 12,
    }),
  }))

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

  panel.render(ui.column({ gap = 12, padding = 8 }, body))
end

function onOpen(context)
  id = if type(context) == "string" and context ~= "" then noctalia.string.trim(context) else nil
  req = nil
  decided = false
  armed = false
  details = false
  loadError = nil
  shownAt = noctalia.nowMs()
  panel.setNeedsFrameTick(true)
  panel.setWantsSecondTicks(true)
  render()
  local argv = { SB, "approver", "show" }
  if id ~= nil then
    table.insert(argv, id)
  end
  noctalia.runAsync(argv, function(res)
    if res.exitCode ~= 0 then
      -- запрос уже решён или истёк — закрываемся без ответа
      noctalia.log("secret-approve: show failed: " .. (res.stderr or ""))
      decided = true
      panel.close()
      return
    end
    local data = noctalia.json.decode(res.stdout)
    if type(data) ~= "table" or type(data.items) ~= "table" then
      loadError = tr("error.bad_reply")
      render()
      return
    end
    req = data
    id = data.id
    openedAt = noctalia.nowMs()
    render()
  end, 5000)
end

-- задержка против промаха: кнопки оживают через ARM_MS после показа. Кадры — для точности,
-- update() раз в секунду — запасной путь, если кадров не будет.
-- (Серая «Разрешить» на скриншотах — это наведение курсора: hover в Noctalia заменяет заливку.)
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

-- Esc, закрытие брокером по таймауту, любое закрытие без ответа = «Отклонить»
function onClose()
  panel.setWantsSecondTicks(false)
  panel.setNeedsFrameTick(false)
  if not decided and id ~= nil then
    decided = true
    noctalia.runAsync({ SB, "approver", "decide", id, "deny" }, function(_res) end, 5000)
  end
  req = nil
end
