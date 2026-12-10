--!nonstrict
-- Окно одобрения запроса к посреднику секретов — компактное, как окно SSH-агента 1Password
-- (docs/specs/2026-12-10-secret-approve-v3-design.md):
--
--   [значок кто] ─•─ [значок менеджера паролей записи — из запроса; нет — замок]
--   Разрешить {кто} использовать {что}
--   [ключ] запись            (одна запись — второй строкой команда; несколько — команда под списком)
--   [Отклонить] [Разрешить]
--
-- Открывает брокер: `noctalia msg panel-open dotfox/secret-approve:approve <id>:<ключ>` (или
-- approve-quiet — то же окно без клавиатуры, когда окно запросчика не в фокусе). Данные запроса —
-- `sb approver show <id>`, ответ — `sb approver decide <id> <решение> <ключ>`: ключ брокер дал только
-- этому экземпляру окна. Значений секретов здесь нет и быть не может.
--
-- Галочки «не спрашивать снова» нет (решение Сёмы, как в 1Password CLI): «Разрешить» само держит
-- разрешение на эту запись в этой вкладке, пока им пользуются (правило grant_ttl > 0 → allow_ttl).
-- Таймера нет: брокер сам откажет без ответа и пришлёт уведомление (sb-notify-expired).
-- Клавиши (только в approve): Enter — «Разрешить», Esc — закрыть = «Отклонить». Кнопки и Enter
-- оживают через 0,6 с после показа, чтобы Enter, нажатый в редакторе, не одобрил запрос.
-- Все строки — translations/; имена программ и записей — данные (policy.toml, items.toml).

local SB = "/usr/local/bin/sb"
local ARM_MS = 600
local TITLE_SIZE = 15
local BODY_SIZE = 13
local MONO_SIZE = 12
local ICON = 40 -- значки «кто → менеджер паролей»
local ROW_ICON = 28 -- плашка значка записи

local id = nil
local token = nil -- ключ окна от брокера; без него решение не примут
local req = nil -- сводка запроса из брокера
local whoText = "" -- «кому разрешить», считается один раз на запрос
local whoIcon = nil -- путь к значку запросчика или nil (тогда глиф)
local whoGlyph = "terminal-2"
local backendIcon = nil
local decided = false
local armed = false
local shownAt = 0
local loadError = nil

local function tr(key, subst)
  return noctalia.tr(key, subst)
end

-- русское множественное: 1 запись, 2 записи, 5 записей; английское: 1 item, 2 items
local function plural(base, n)
  local form
  if tr("plural_rule") == "ru" then
    local m10, m100 = n % 10, n % 100
    if m10 == 1 and m100 ~= 11 then
      form = "one"
    elseif m10 >= 2 and m10 <= 4 and (m100 < 12 or m100 > 14) then
      form = "few"
    else
      form = "many"
    end
  else
    form = if n == 1 then "one" else "other"
  end
  return tr(base .. "." .. form, { n = tostring(n) })
end

local KNOWN_FIELDS = { password = true, username = true, totp = true, notes = true, uri = true }

local function fieldName(f)
  if KNOWN_FIELDS[f] then
    return tr("field." .. f)
  end
  local custom = string.match(f, "^fields%.(.+)$")
  return tr("field.custom", { name = custom or f })
end

-- «пароль и код», «логин, пароль и код»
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

local function capitalize(s)
  return string.upper(string.sub(s, 1, 1)) .. string.sub(s, 2)
end

-- Кому разрешить и каким значком (так же считает sb-notify-expired для уведомления):
-- известный запросчик — title и icon из policy.toml; иначе — терминал, из которого пришёл запрос;
-- по SSH — «{имя} с {машина}» или просто машина, значок — сервер; иначе — «неизвестной программе».
local function resolveWho()
  local w = req.who
  local name = if w.known and w.title ~= "" then w.title else nil
  local icon = if w.known and w.icon and w.icon ~= "" then noctalia.appIconPath(w.icon, 128) else nil
  if name == nil and w.terminal and w.terminal ~= "" then
    name = capitalize(w.terminal)
    icon = noctalia.appIconPath(w.terminal, 128)
  end
  if w.via_ssh then
    whoGlyph = "server"
    whoIcon = nil -- запрос с другой машины: значок машины, а не программы
    local host = req.ssh_from or ""
    if host ~= "" then
      whoText = if name then tr("who.remote", { name = name, host = host }) else host
    else
      whoText = name or tr("who.remote_unknown.to")
    end
    return
  end
  whoIcon = icon
  whoGlyph = if w.kind == "agent" then "robot" else "terminal-2"
  whoText = name or tr("who.unknown.to")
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

-- «Разрешить» держит разрешение на вкладку, где правило это допускает (grant_ttl > 0)
function onAllow()
  decide(if req ~= nil and (req.grant_ttl_s or 0) > 0 then "allow_ttl" else "allow_once")
end

function onDeny()
  decide("deny")
end

local function label(text, opts)
  local p = { text = text, color = "on_surface", fontSize = BODY_SIZE, maxLines = 2 }
  for k, v in opts or {} do
    p[k] = v
  end
  return ui.label(p)
end

-- значок в плашке: картинка, если нашлась, иначе глиф
local function badge(path, glyph, size)
  if path then
    return ui.image({ path = path, width = size, height = size, radius = 9, fit = "contain" })
  end
  return ui.row({ width = size, height = size, radius = 9, fill = "surface_container", border = "outline_variant",
    borderWidth = 1, align = "center", justify = "center" }, {
    ui.glyph({ name = glyph, size = math.floor(size * 0.55), color = "on_surface_variant" }),
  })
end

local function header()
  return ui.row({ align = "center", justify = "center", gap = 0 }, {
    badge(whoIcon, whoGlyph, ICON),
    ui.row({ width = 18, height = 1, fill = "outline_variant" }, {}),
    ui.row({ width = 7, height = 7, radius = 4, fill = "on_surface_variant" }, {}),
    ui.row({ width = 18, height = 1, fill = "outline_variant" }, {}),
    badge(backendIcon, "lock", ICON),
  })
end

local function itemRow(title, command)
  local text = { label(title, { fontWeight = "semibold", maxLines = 1 }) }
  if command then
    table.insert(text, label(command, { color = "on_surface_variant", fontFamily = "JetBrains Mono", fontSize = MONO_SIZE, maxLines = 2 }))
  end
  return ui.row({ gap = 10, align = "center", padding = 10, radius = 8, fill = "surface_container" }, {
    ui.row({ width = ROW_ICON, height = ROW_ICON, radius = 6, fill = "hover", align = "center", justify = "center" }, {
      ui.glyph({ name = "key", size = 16, color = "on_surface_variant" }),
    }),
    ui.column({ gap = 2, flexGrow = 1 }, text),
  })
end

function render()
  if req == nil then
    panel.render(ui.column({ gap = 16, padding = 12 }, {
      label(loadError or tr("loading"), { color = "on_surface_variant" }),
      ui.row({ justify = "end" }, {
        ui.button({ text = tr("button.close"), fontSize = BODY_SIZE, variant = "default", onClick = function() panel.close() end }),
      }),
    }))
    return
  end

  local n = #req.items
  local what = if n == 1 then joinFields(req.items[1].fields) else plural("items", n)
  local command = if req.command ~= "" then req.command else nil

  local rows = {}
  if n == 1 then
    table.insert(rows, itemRow(req.items[1].title, command))
  else
    for _, it in req.items do
      table.insert(rows, itemRow(it.title, nil))
    end
    if command then
      table.insert(rows, label(command, { color = "on_surface_variant", fontFamily = "JetBrains Mono", fontSize = MONO_SIZE, maxLines = 2 }))
    end
  end

  panel.render(ui.column({ gap = 14, padding = 12 }, {
    header(),
    ui.label({ text = tr("title", { who = whoText, what = what }), fontSize = TITLE_SIZE, fontWeight = "semibold",
      color = "on_surface", textAlign = "center", maxLines = 3 }),
    ui.column({ gap = 6 }, rows),
    ui.row({ gap = 8 }, {
      ui.button({ text = tr("button.deny"), fontSize = BODY_SIZE, variant = "default", enabled = armed, flexGrow = 1, onClick = "onDeny" }),
      ui.button({ text = tr("button.allow"), fontSize = BODY_SIZE, variant = "primary", enabled = armed, flexGrow = 1, onClick = "onAllow" }),
    }),
  }))
end

function onOpen(context)
  id, token = nil, nil
  if type(context) == "string" then
    local i, t = string.match(noctalia.string.trim(context), "^(%x+):(%x+)$")
    id, token = i, t
  end
  req = nil
  whoText, whoIcon, whoGlyph, backendIcon = "", nil, "terminal-2", nil
  decided = false
  armed = false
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
    resolveWho()
    -- значок менеджера паролей приходит в запросе (policy.toml [backends.*] icon); нет — глиф «замок»
    local bi = req.items[1] and req.items[1].backend_icon
    backendIcon = if bi and bi ~= "" then noctalia.appIconPath(bi, 128) else nil
    render()
  end, 5000)
end

-- задержка против промаха: кнопки оживают через ARM_MS после показа. Кадры — для точности,
-- update() раз в секунду — запасной путь, если кадров не будет.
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
