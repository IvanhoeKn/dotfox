# Экран блокировки «как macOS» — дизайн (задача 6, backlog п. 23)

Решения Сёмы 2026-12-10. Макеты: `~/yt-notes/gallery/login2/lock-mock-2.jpg` (поле и состояния),
`lock-confirm-1.jpg` (варианты подтверждения), `lock-countdown-1.jpg` (выбранный отсчёт).
Исследования: `~/yt-notes/research/lock-ux/` (`buttons.md`, `confirm.md`, `wake-keypress.md`).

## Что на экране

| Элемент | Как |
|---|---|
| Часы и дата | виджеты блокировки сверху по центру, как на рабочем столе (вариант A); формат даты — из локали |
| Фон | обои, лёгкое размытие (0.35) + затемнение ролью `surface` |
| Аватар | круг над полем; настройка `avatar`, иначе `~/.face.icon`, `~/.face`, значок AccountsService, иначе первая буква подписи |
| Подпись | `{user}@{host}` (настройка `user_label`; плейсхолдеры `{user}`, `{host}`, `{name}` — имя из GECOS; по умолчанию `{name}`) |
| Поле | «пилюля» без рамки, заливка `on_surface` с прозрачностью, текст по центру, курсор — `primary` |
| Раскладка | тихая подпись `EN` внутри поля справа; при Caps Lock на её месте значок ⇪ |
| Под полем | одна строка: «Incorrect password» / «Caps Lock is on»; при ошибке поле вздрагивает |
| Кнопки | внизу экрана по центру: круглые «Сон / Перезагрузка / Выключение», подпись под значком. «Выйти» на блокировке нет |
| Подтверждение | у «Перезагрузки» и «Выключения» — отсчёт **10 с** вместо вопроса: вместо аватара и поля крупно «Shutting down in N s», полоска, тихие кнопки «Cancel» и «Shut Down Now». Esc — отмена, Enter — сейчас. Пояснительной строки нет |
| Цвета | только роли палитры (JetBrains), обе темы; ни одного своего цвета |
| Тексты | файлы переводов en/ru, язык — из системной локали (`vars.system_locale`) |

## Как сделано

Локальный патч Noctalia `config/conf.d/noctalia/patches/lockscreen-minimal.patch` (сборка — та же
инфраструктура, что у будящей клавиши: `setup.sh` / `build.sh`, `+dotfoxN`; порядок патчей —
`patches/series`, этот патч сделан поверх двух других). Код: `lock_surface_minimal.cpp` (сцена),
`lockscreen_minimal.{h,cpp}` (чистые функции, тест `tests/lockscreen_minimal_test.cpp`). Всё — опции, по умолчанию
поведение Noctalia не меняется (кандидат в PR, `docs/upstream.md`):

- `[lockscreen_widgets.widget."lockscreen-login-box@…".settings] layout = "minimal"` — новый вид карточки;
  `user_label`, `avatar` — настройки этого вида.
- `[[shell.session.actions]] show_on_lockscreen = false` — действие есть в меню на баре, но не на блокировке.
- `countdown_seconds` действия (уже есть в Noctalia для меню на баре) на блокировке в виде `minimal`
  показывается отсчётом на весь экран; горячая клавиша действия (`lockscreen_shortcut`) тоже запускает отсчёт.
- Раскладка подписью EN/RU — штатное `[shell.keyboard_layout.custom_labels]` (то же на баре и в OSD).
- Раздел `[lockscreen_widgets]` задаёт репо: Noctalia копирует его в `settings.toml`, и копия перекрыла бы
  репо, поэтому хук `final` (`noctalia/lockscreen-state.py`) убирает копию при каждом bootstrap.
- Ошибка пароля: PAM отдаёт «Authentication failure» — на экране «Incorrect password» / «Неверный пароль»;
  другие ответы PAM (учётка истекла и т. п.) показываются как есть.

## Проверка

Скрипт снимков: `~/.hermes/cache/scratch/task6/t5-minimal.sh` (через `with-screen`; действия питания в тестовом
конфиге заменены на `notify-send`, разблокировка — временный `grace_period_seconds` + клавиша).
