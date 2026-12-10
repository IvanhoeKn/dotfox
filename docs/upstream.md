# Что можно отдать наверх (PR в чужие проекты)

Пока всё делаем **локально** (патч или настройка в этом репо, без костылей). Этот файл — напоминалка:
что из нашей доработки имеет смысл предложить авторам, когда дойдут руки. Добавлять сюда каждую
локальную правку чужого проекта и каждый найденный баг, который чинится у них, а не у нас.

| Проект | Что | Где у нас сейчас | Статус |
|---|---|---|---|
| yamusic-rs (SpolzerMod) | Внешние команды `--wave <настройки>` (без сидов — сброс, значения сверяются с сервером, занятие вместе с настройками), `--liked`, `--like/--unlike/--toggle-like`, `--wave-settings` (JSON для виджета), `--show wave-settings`; в MPRIS лайк (`xesam:userRating`) и источник (`yamusic:source`, `yamusic:sourceId`) | `config/conf.d/yamusic/patches/` (сборка `1.2.1+dotfox2`) | ⏳ по правилам проекта — сначала обсуждение в Discussions → Ideas; форк Сёма делает сам |
| yamusic-rs (SpolzerMod) | Память на Linux: арена malloc на каждый `thread::spawn`, RSS растёт на ~100 МБ за 20 загрузок «Мне нравится» и не возвращается; `mallopt(M_ARENA_MAX, 2)` — рост ~10 МБ | в том же патче (`limit_malloc_arenas`) | ⏳ отдельный маленький PR или issue |
| yamusic-rs (SpolzerMod) | Кнопка «Сбросить» у челки волны шлёт `Cmd::Wave(Source::Wave)`, а новая сессия берёт настройки из `/rotor/wave/last` — похоже, не сбрасывает (по коду; вживую проверен только тот же путь из CLI). Сброс — `Cmd::TuneWave(vec![])` | не чиним в окне; `--wave` без сидов в патче сбрасывает | ⏳ проверить в окне, потом issue |
| Noctalia | `desktopWidget.outputName()` — плагин-виджет стола не знает, на каком он мониторе (нужно для нескольких экранов) | не делаем обход; на ноутбуке один экран | ⏳ |
| Noctalia | IPC `panel-open launcher "/bw "` обрезает пробел в контексте, провайдер не включается | обход в niri: `wtype ' '` после открытия (`config/conf.d/niri/config.kdl`) | ⏳ баг-репорт |
| Noctalia | Обои по теме (светлая/тёмная) — сейчас не переключаются сами | планируется хук `theme_mode_changed` (backlog п. 67) | ⏳ идея для фичи |
| Noctalia | Клавиша, разбудившая погасший экран блокировки, печатается в поле пароля (на niri клавиша доходит до клиента). Как в KDE: первое нажатие на тёмном экране только будит, повторы этой клавиши тоже съедаются, недонабранный пароль стирается при гашении; `[lockscreen] wake_key = swallow\|type`. Жалоба уже есть: issue #3015, рядом #5167 | `config/conf.d/noctalia/patches/lockscreen-wake-key.patch` (класс `WakeKeyGuard` + тест, правки в `lock_screen.cpp`), своя сборка `5.7.0-1+deb13u1+dotfox1`; разбор — `~/yt-notes/research/lock-ux/wake-keypress.md`. Для PR: добавить настройку `[lockscreen] wake_key = swallow\|type`, перевести на их стиль тестов | 🔄 обкатываем |
| Noctalia | Масштаб виджетов стола от размера экрана (сейчас двигаются позиции, размеры нет) | генератор позиций на машину (backlog п. 66) | ⏳ идея для фичи |
| Noctalia | Любой `[[plugins.source]]` в `config.toml` убирает встроенные `official`/`community` (5.7.0) — в доках не сказано | `noctalia/config.toml`: оба источника перечислены явно | ⏳ баг-репорт или строка в доках |
| Noctalia | Переводы плагина не следуют смене `[shell] lang` на лету — только после выключения/включения плагина | ничего (язык меняют редко) | ⏳ баг-репорт |
| Noctalia | Наведение на `ui.button` `variant = "primary"` заменяет акцентную заливку серым hover — главная кнопка под курсором выглядит неглавной | ничего (окно `dotfox/secret-approve`) | ⏳ идея: hover как оттенок акцента |
| mihomo (MetaCubeX) | AmneziaWG 3: `PersistentKeepalive` в `.conf` бывает диапазоном (`25-35`, amneziawg-tools `u16_range_from_string`), а `persistent-keepalive` в mihomo — только целое (v1.19.34, `adapter/outbound/wireguard.go`) | `mihomo-render` берёт нижнюю границу (`config/conf.d/mihomo/mihomo-render`) | ⏳ issue/PR: принимать диапазон, как для `rekey-after-time` |
| bitwarden/clients | `bw serve` на unix-сокете отвечает 403 без `Host: localhost:8087` (issue #22867 уже есть) | посредник секретов шлёт заголовок | следим |
| Bitwarden desktop | Автонабор (autotype) на Linux — заглушка `todo!` | посредник секретов + плагин `/bw` | следим |
