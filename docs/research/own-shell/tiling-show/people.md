# Живой портрет: кто и как живёт на тайлинговых

Дата: 2026-12-23. Это чужие снимки и чужие отзывы, на стенде здесь ничего не запускалось. Съёмка на стенде — в соседних
файлах этой папки, рамки и кнопки окон — в [`window-frames.md`](window-frames.md).

**Общего победителя нет, и отчёт его не называет.** Порядок — по звёздам на GitHub на 23.12.2026. Звёзды показывают интерес, а
не число пользователей. Второе число — доля установок среди 33 571 участника опроса
[pkgstats Arch](https://pkgstats.archlinux.de) за ноябрь 2026: у одного человека может стоять несколько менеджеров.

**Как читать ссылки.** Hacker News, блоги и GitHub взяты из оригинала. Reddit напрямую не открылся: смысл взят из
пересказа поисковика, поэтому цитат оттуда нет, а дата со знаком ≈ вычислена по номеру поста. Один отзыв — это один человек, а не
статистика.

**Что на снимках чьё.** Менеджер рисует места окон, рамку, зазоры, тени и движение. Бар, обои, меню и цвета внутри окон — другие
программы. Исключения — COSMIC и Plasma: там панель идёт в комплекте.

## 1. По каждому

### Hyprland

**Популярность:** 41 037 звёзд; стоит у 20,8 % участников опроса Arch.  
**Лист:** `~/yt-notes/research/own-shell/img/tiling-show/people-hyprland.jpg`, снимки 1–6.

**За что выбирают**

- Много окон держат группами и быстро прыгают между столами с клавиатуры: [mythz, 21.08.2026](https://news.ycombinator.com/item?id=49391123), больше года на сборке Omarchy.
- Есть готовые красивые сборки, собирать самому не обязательно: [valanha, 07.02.2026](https://news.ycombinator.com/item?id=46927627).
- Настройки пишутся кодом на Lua, результат виден сразу: [xiphias2, 25.08.2026](https://news.ycombinator.com/item?id=49434403).
- Есть HDR и обычные раскладки, а не только лента: [r/niri, ≈27.02.2026](https://www.reddit.com/comments/1rg18uu), [r/archlinux, ≈21.04.2026](https://www.reddit.com/comments/1sr5hfu).
- Ломается часто, но чинится легко: [gchamonlive, 20.07.2026](https://news.ycombinator.com/item?id=48983183).

**Почему уходят**

- Настройки ломались после обновлений: [kelvinjps10, 20.07.2026](https://news.ycombinator.com/item?id=48982164), [r/LinuxPorn, ≈21.06.2026](https://www.reddit.com/comments/1ubdax6).
- Новые ошибки с каждым обновлением, экран блокировки падал примерно раз из двадцати: [r/swaywm, ≈27.01.2026](https://www.reddit.com/comments/1qoflk5).
- Чёрный экран: [r/cachyos, ≈26.09.2026](https://www.reddit.com/comments/1wqvk49) (NVIDIA), [r/cachyos, ≈15.10.2026](https://www.reddit.com/comments/1x69z97).
- Настройка съедает вечера: [форум EndeavourOS, 25.10.2026](https://forum.endeavouros.com/t/my-honest-thoughts-on-hyprland-frustrated-and-moving-back-to-plasma/82149); бар, уведомления и меню надо собирать из 6–10 программ: [Shaun Li, 22.08.2026](https://shaunli.com/blog/23-hyprland-compositor-not-a-desktop/).
- Слишком суетно: [hackeraccount, 21.07.2026](https://news.ycombinator.com/item?id=48991583).

> **Твоё, если** хочется настраивать всё, включая движение окон, и не жалко чинить настройки после обновлений.  
> **Не твоё, если** хочется настроить один раз и год не открывать конфиг.

### niri

**Популярность:** 29 704 звезды; 8,2 % опроса Arch.  
**Лист:** `~/yt-notes/research/own-shell/img/tiling-show/people-niri.jpg`, снимки 7–12.

**За что выбирают**

- Новое окно не сжимает остальные, поэтому они не мигают: [Sergei Trofimovich, 30.05.2026](https://trofi.github.io/posts/351-trying-out-niri.html), месяц после sway.
- Удобно на широком мониторе: [breakds, 25.04.2026](https://news.ycombinator.com/item?id=47902997), [dinkleberg, 25.04.2026](https://news.ycombinator.com/item?id=47903119).
- Обновления редко ломают настройки: [nickjj, 25.04.2026](https://news.ycombinator.com/item?id=47904816), [r/niri, ≈27.02.2026](https://www.reddit.com/comments/1rg18uu).
- Плавный и цельный: [dTal, 12.06.2026](https://news.ycombinator.com/item?id=48507045), перешёл с Plasma на ноутбуке.
- Нагрузка упала больше чем вдвое после Hyprland, но автор сменил и бар: [r/niri, ≈05.04.2026](https://www.reddit.com/comments/1sdh72d).

**Почему уходят**

- Окна за краем забываются. [arijan.dev, 01.06.2026](https://arijan.dev/posts/niri-not-for-me/): после года собирается обратно на sway, терминалы теряются, вкладки слабые. То же про «где терминал, слева или справа»: [_rousbound, 28.04.2026](https://news.ycombinator.com/item?id=47935998).
- Прокрутка не легла на привычки: [r/niri, ≈15.03.2026](https://www.reddit.com/comments/1rtvctt) (вернулся на sway), [r/niri, ≈01.03.2026](https://www.reddit.com/comments/1rhtqhc).
- Старые программы (X11) ведут себя хуже, чем в sway: [r/swaywm, ≈21.09.2026](https://www.reddit.com/comments/1wm82yr).
- Нет HDR и дублирования экрана: [r/niri, ≈27.02.2026](https://www.reddit.com/comments/1rg18uu), [r/NixOS, ≈27.08.2026](https://www.reddit.com/comments/1vz3fqi).
- Игра зависает при переключении: [r/kde, ≈10.09.2026](https://www.reddit.com/comments/1wci57f).

> **Твоё, если** окна должны сохранять размер, а искать соседа прокруткой тебе нормально.  
> **Не твоё, если** важно видеть все окна стола сразу.

### sway

**Популярность:** 17 647 звёзд; 11,8 % опроса Arch.  
**Лист:** `~/yt-notes/research/own-shell/img/tiling-show/people-sway.jpg`, снимки 13–18.

**За что выбирают**

- Надёжный: [r/swaywm, ≈16.07.2026](https://www.reddit.com/comments/1uy4z2j) (каждый день с 2018 года), [r/swaywm, ≈27.01.2026](https://www.reddit.com/comments/1qoflk5) (перешёл с Hyprland).
- Настройки не меняются под руками: [r/swaywm, ≈22.11.2026](https://www.reddit.com/comments/1y3iwl0).
- Почти то же, что i3: [badgersnake, 15.03.2026](https://news.ycombinator.com/item?id=47390242), [rand846633, 05.01.2026](https://news.ycombinator.com/item?id=46504654).
- Любые окна складываются во вкладки, а вкладки — в части экрана: [arijan.dev, 01.06.2026](https://arijan.dev/posts/niri-not-for-me/).
- Нет украшений, и это плюс: [r/swaywm, ≈17.10.2026](https://www.reddit.com/comments/1x8c932).

**Почему уходят**

- Нет эффектов: [r/swaywm, ≈17.10.2026](https://www.reddit.com/comments/1x85zwp), один из ответивших из-за этого ушёл на mango.
- NVIDIA официально не поддержана, дробный масштаб не устроил: [strobe, 03.06.2026](https://news.ycombinator.com/item?id=48382976).
- Больше трёх окон в ряд — уже тесно: [cycomanic, 25.04.2026](https://news.ycombinator.com/item?id=47903992).
- На встроенной графике Intel падал чаще, чем i3: [yjftsjthsd-h, 04.01.2026](https://news.ycombinator.com/item?id=46491513).

> **Твоё, если** нужен спокойный инструмент, который годами ведёт себя одинаково.  
> **Не твоё, если** хочется размытия, скруглений и анимации без сторонних версий.

### COSMIC

**Популярность:** 7 146 звёзд (cosmic-epoch); 3,0 % опроса Arch. Пользователей Pop!_OS опрос не видит.  
**Лист:** `~/yt-notes/research/own-shell/img/tiling-show/people-cosmic.jpg`, снимки 19–24.

**За что выбирают**

- Плитка включается кнопкой, настраивать почти нечего: [SmirkingRevenge, 09.11.2026](https://news.ycombinator.com/item?id=50428452).
- В первый день заработали печать, наушники, звонок и показ экрана: [Julien Wittouck, 20.01.2026](https://codeka.io/en/2026/01/20/pop_os-24.04-a-cosmic-experience/).
- Плитка и обычные окна живут рядом, на каждом столе своё: [Botmonster, 23.06.2026](https://botmonster.com/self-hosting/cosmic-desktop-1-0-daily-driving-system76-rust-de/).
- Редактор слева, терминал и журналы справа встают сами: [Michael Dominick, 28.03.2026](https://dominickm.com/warp-factor-9-my-daily-dev-workflow-on-the-cosmic-desktop/).
- Год без серьёзных проблем: [plqbfbv, 03.10.2026](https://news.ycombinator.com/item?id=49947959).

**Почему уходят**

- Плохо с несколькими мониторами, система зависала при их выключении: [VHRanger, 20.03.2026](https://news.ycombinator.com/item?id=47449175).
- Ощущение сырости, фокус прыгает: [r/pop_os, ≈30.12.2025](https://www.reddit.com/comments/1pytw4t); оформление окон кажется грубым: [r/pop_os, ≈27.12.2025](https://www.reddit.com/comments/1pwg2kc).
- Перепробовал и вернулся на GNOME: [leecommamichael, 07.11.2026](https://news.ycombinator.com/item?id=50402198).
- После сна иногда не работает переключение окон: [com2kid, 04.11.2026](https://news.ycombinator.com/item?id=50372239).

> **Твоё, если** хочется готовую среду с настройками мышью и плиткой по кнопке.  
> **Не твоё, если** собираешься заменить панель и меню своей оболочкой или работаешь на нескольких мониторах.

### river

**Популярность:** 4 380 звёзд на GitHub, 1 370 на Codeberg, где идёт разработка; 0,6 % опроса Arch.  
**Лист:** `~/yt-notes/research/own-shell/img/tiling-show/people-river.jpg`, снимки 25–30.

**За что выбирают**

- Раскладку можно написать самому: [oofbaroomf, 15.03.2026](https://news.ycombinator.com/item?id=47389972), ушёл с Hyprland ради окон равной площади.
- Простота, ничего лишнего: [imiric, 15.03.2026](https://news.ycombinator.com/item?id=47391780).
- Метки вместо столов: [r/unixporn, ≈27.02.2026](https://www.reddit.com/comments/1rg6e5a).
- Близок к Xmonad и bspwm: [kyorochan, 15.03.2026](https://news.ycombinator.com/item?id=47391523), [semilin, 02.01.2026](https://news.ycombinator.com/item?id=46460775).

**Почему уходят**

- С версии 0.4 окна расставляет отдельная программа, старые настройки не работают ([Gentoo wiki](https://wiki.gentoo.org/wiki/River)). Для несогласных сделали [river-classic](https://codeberg.org/river/river-classic).
- Настроить труднее, чем sway: [r/swaywm, ≈22.11.2026](https://www.reddit.com/comments/1y3iwl0).
- Ушёл на niri, пока ждал эту переделку, и думает вернуться: [kyorochan, 15.03.2026](https://news.ycombinator.com/item?id=47391523).
- В дистрибутивах лежит старая версия: [r/voidlinux, ≈14.09.2026](https://www.reddit.com/comments/1wg6itp).

> **Твоё, если** хочется самому решать, куда встаёт каждое окно, вплоть до своей программы.  
> **Не твоё, если** нужен готовый инструмент, а выбирать для него ещё и расстановщик окон не хочется.

### mango (MangoWM)

**Популярность:** 4 236 звёзд; 0,6 % опроса Arch.  
**Лист:** `~/yt-notes/research/own-shell/img/tiling-show/people-mango.jpg`, снимки 31–36.

**За что выбирают**

- Много раскладок, своя на каждой метке: [It's FOSS, 22.07.2026](https://itsfoss.com/mangowm-explore/), [r/wayland, ≈01.04.2026](https://www.reddit.com/comments/1s9rh5z).
- Лёгкий, дольше держит батарея: [rjzzleep, 25.04.2026](https://news.ycombinator.com/item?id=47903318), [r/wayland, ≈01.04.2026](https://www.reddit.com/comments/1s9rh5z).
- Размытие и тени без заметной нагрузки на встроенной графике: [It's FOSS](https://itsfoss.com/mangowm-explore/).
- Автор быстро чинит ошибки: [rjzzleep, 20.08.2026](https://news.ycombinator.com/item?id=49369821).
- Постоянная карта меток вместо бесконечных столов: [Mr Green, 10.05.2026](https://mrgreen.blog/mango-window-manager/).

**Почему уходят**

- В итоге мешал работе, ушёл на обычные окна IceWM: [inatreecrown2, 13.11.2026](https://news.ycombinator.com/item?id=50479141).
- Маленькое сообщество, документация местами тонкая: [Mr Green](https://mrgreen.blog/mango-window-manager/).
- Не было HDR: [rjzzleep, 25.04.2026](https://news.ycombinator.com/item?id=47903318).
- Попробовали и выбрали niri: [r/wayland, ≈01.04.2026](https://www.reddit.com/comments/1s9rh5z), [r/linux4noobs, ≈31.05.2026](https://www.reddit.com/comments/1tryy11).

> **Твоё, если** нравятся и «главное окно со стопкой», и лента, и хочется переключать их по столам.  
> **Не твоё, если** важны большое сообщество и готовый ответ на любой вопрос.

### Umbriel

**Популярность:** 2 557 звёзд, первый код в августе 2026; 0,1 % опроса Arch.  
**Лист:** `~/yt-notes/research/own-shell/img/tiling-show/people-umbriel.jpg`, снимки 37–42.

**За что выбирают**

- С оболочкой Noctalia работает сразу: [r/cachyos, ≈26.09.2026](https://www.reddit.com/comments/1wqvk49), [r/archlinux, ≈19.09.2026](https://www.reddit.com/comments/1wjrq1l).
- Лента, главное окно со стопкой и скрытый стол в одном: [r/archlinux, ≈08.09.2026](https://www.reddit.com/comments/1wahj3e), [r/NixOS, ≈27.08.2026](https://www.reddit.com/comments/1vz3fqi).
- Окна не сжимаются, и всё это на Debian 13: [addy-dclxvi, 11.2026](https://github.com/addy-dclxvi/debian-umbriel-dotfiles).
- Заработал там, где у Hyprland был чёрный экран: [r/cachyos, ≈15.10.2026](https://www.reddit.com/comments/1x69z97).

**Почему уходят**

- Попробовал и вернулся на sway: [r/swaywm, ≈22.11.2026](https://www.reddit.com/comments/1y3iwl0).
- Ошибки после сна открыты: виден стол вместо блокировки ([#1202, 15.12.2026](https://github.com/noctalia-dev/umbriel/issues/1202)), чёрные мониторы на NVIDIA ([#1234, 17.12.2026](https://github.com/noctalia-dev/umbriel/issues/1234)).
- Молодой, новое каждую неделю: [r/archlinux, ≈08.09.2026](https://www.reddit.com/comments/1wahj3e).
- Нравится, но хочется гибче: [jauntywundrkind, 08.11.2026](https://news.ycombinator.com/item?id=50416717), задумал своё на river.

Рассказов об уходе мало: стабильной версии две недели.

> **Твоё, если** нравится вид Noctalia и хочется несколько раскладок без долгой сборки.  
> **Не твоё, если** ноутбук часто спит, а ошибки молодой программы недопустимы.

### KDE Plasma с тайлингом

**Популярность:** Krohnkite 1 223 звезды, Karousel 1 218. Сама Plasma стоит у 41,2 % опроса Arch, скрипты — у 0,1–0,3 %. По звёздам скриптов KDE последняя в списке, по числу людей на Plasma была бы первой.  
**Лист:** `~/yt-notes/research/own-shell/img/tiling-show/people-kde.jpg`, снимки 43–48.

**За что выбирают**

- Плитка без переезда, для работы легко выключить: [r/unixporn, ≈13.10.2026](https://www.reddit.com/comments/1x5fd1r), [dbjacobs, 30.01.2026](https://news.ycombinator.com/item?id=46821508).
- Панель, сеть, звук и настройки уже есть: [r/cachyos, ≈08.11.2026](https://www.reddit.com/comments/1xpwecb) (вернулся с Hyprland).
- Рамки можно сделать тонкими, как в i3: [setopt, 27.03.2026](https://news.ycombinator.com/item?id=47548488).
- HDR и стабильность: [r/kde, ≈12.10.2026](https://www.reddit.com/comments/1x4auot), вернулся с Hyprland.

**Почему уходят**

- После настоящего тайлингового разница режет: [HiPhish, 02.06.2026](https://news.ycombinator.com/item?id=48375789).
- Окна налезают друг на друга: [r/kde, ≈03.10.2025](https://www.reddit.com/comments/1nxbgdr). Отзыв старый, Krohnkite с тех пор обновлялся.
- Karousel не подошёл для двух мониторов: [r/kde, ≈11.05.2026](https://www.reddit.com/comments/1t9jdcw). Окно само возвращается в плитку: [#180, 14.06.2026](https://github.com/peterfajdiga/karousel/issues/180).
- Важные настройки Krohnkite просят перезагрузки: [MakeUseOf, 05.2026](https://www.makeuseof.com/this-extension-finally-turns-kde-into-a-tiling-window-manager). Ленту Karousel не прокрутить мышью: [XDA, 12.2025](https://www.xda-developers.com/didnt-believe-tiling-window-managers-this-one-changed-my-mind/).

> **Твоё, если** нужна обычная полная среда, а плитка — приятная добавка.  
> **Не твоё, если** плитка для тебя главное и любые её сбои раздражают.

## 2. Кто куда переходил

| Откуда → куда | Почему | Источник |
|---|---|---|
| Hyprland → niri | плагины ленты глючили, niri стабильнее | [nickjj, 25.04.2026](https://news.ycombinator.com/item?id=47904816) |
| Hyprland → niri | надоели сбои и смена настроек | [r/LinuxPorn, ≈21.06.2026](https://www.reddit.com/comments/1ubdax6) |
| niri → Hyprland | нужен HDR, ленту включил плагином | [r/niri, ≈27.02.2026](https://www.reddit.com/comments/1rg18uu) |
| niri → Hyprland | правила окон не срабатывали, нет дублирования экрана | [r/NixOS, ≈27.08.2026](https://www.reddit.com/comments/1vz3fqi) |
| sway → niri | окна не меняют размер | [Sergei Trofimovich, 30.05.2026](https://trofi.github.io/posts/351-trying-out-niri.html) |
| niri → sway | окна теряются за краем | [arijan.dev, 01.06.2026](https://arijan.dev/posts/niri-not-for-me/) |
| Hyprland → sway | ошибки после обновлений | [r/swaywm, ≈27.01.2026](https://www.reddit.com/comments/1qoflk5) |
| sway → Hyprland → niri | в Hyprland суетно | [hackeraccount, 21.07.2026](https://news.ycombinator.com/item?id=48991583) |
| sway → Hyprland → niri → Umbriel → sway | лишнее всё равно выключал | [r/swaywm, ≈22.11.2026](https://www.reddit.com/comments/1y3iwl0) |
| Hyprland → mango | 90 % настроек перенеслись, стало стабильнее | [r/wayland, ≈01.04.2026](https://www.reddit.com/comments/1s9rh5z) |
| Hyprland → river | своя раскладка | [oofbaroomf, 15.03.2026](https://news.ycombinator.com/item?id=47389972) |
| Hyprland → Umbriel | чёрный экран | [r/cachyos, ≈15.10.2026](https://www.reddit.com/comments/1x69z97) |
| Hyprland → KDE | устал настраивать | [EndeavourOS, 25.10.2026](https://forum.endeavouros.com/t/my-honest-thoughts-on-hyprland-frustrated-and-moving-back-to-plasma/82149) |
| KDE → niri | плавность, ноутбук | [dTal, 12.06.2026](https://news.ycombinator.com/item?id=48507045) |

## 3. IDEA

**Общее для всех.** С 2026.1 IDEA сама работает в Wayland напрямую ([JetBrains, 04.02.2026](https://blog.jetbrains.com/platform/2026/02/wayland-by-default-in-2026-1-eap/)),
с 2026.3 рисует через видеокарту ([20.11.2026](https://blog.jetbrains.com/platform/2026/11/vulkan-rendering-is-now-the-default-on-linux-wayland/)).
Поэтому жалобы до весны 2026 часто устарели. Открыты на сегодня:

- размытый текст при дробном масштабе ([JBR-10582](https://youtrack.jetbrains.com/issue/JBR-10582)); у ноутбука Сёмы масштаб 1.75, это его случай;
- у части людей не срабатывает двойной Shift ([JBR-9845](https://youtrack.jetbrains.com/issue/JBR-9845));
- из просмотра Markdown не вставляется скопированный текст ([IJPL-215310](https://youtrack.jetbrains.com/issue/IJPL-215310)).

На части Intel IDEA ломается с Mesa 26.3.0–26.3.2 ([JBR-10845](https://youtrack.jetbrains.com/issue/JBR-10845)). В Debian 13 Mesa 25.0.7, в backports 26.1.6: не задето.

| Менеджер | Что было с IDEA |
|---|---|
| Hyprland | Открыто: плавающая панель роняет систему окон ([#14345](https://github.com/hyprwm/Hyprland/discussions/14345), версия 0.54.3); после смены стола не печатается ([#17130](https://github.com/hyprwm/Hyprland/discussions/17130), 0.57.2, 29.11.2026). Мигание подсказок исправили в 2026.2 ([IJPL-238819](https://youtrack.jetbrains.com/issue/IJPL-238819)) |
| niri | Потеря фокуса ушла с родным Wayland ([#2882](https://github.com/niri-wm/niri/issues/2882)); окно сравнения не меняло размер, закрыто 19.09.2026 ([#4347](https://github.com/niri-wm/niri/issues/4347)). Открыто: тормоза двух окон на NVIDIA ([#4242](https://github.com/niri-wm/niri/discussions/4242)), то же повторили на sway и COSMIC |
| sway | [gib444, 09.04.2026](https://news.ycombinator.com/item?id=47711601): IDEA «freaked out», ушёл на X11. Падение на нескольких мониторах исправлено 06.05.2026 ([JBR-10226](https://youtrack.jetbrains.com/issue/JBR-10226)) |
| COSMIC | Долго нельзя было ввести имя нового файла; закрыто 27.04.2026 ([#874](https://github.com/pop-os/cosmic-comp/issues/874)), но похожая [#3048](https://github.com/pop-os/cosmic-epoch/issues/3048) открыта |
| river | Свежих отзывов не нашёл |
| mango | Отзывов не нашёл, в задачах проекта жалоб на IDEA нет |
| Umbriel | Программы старого типа (X11) не получают фокус, ввод через fcitx5 ломается; JetBrains назван в примерах ([#1155](https://github.com/noctalia-dev/umbriel/issues/1155), 13.12.2026). Отзывов о родном режиме не нашёл |
| KDE | Копирование из окон плагинов исправлено 11.11.2026 ([JBR-10222](https://youtrack.jetbrains.com/issue/JBR-10222)); размытие при дробном масштабе подтверждено здесь же |

Рассказа именно Java-разработчика «живу на таком-то менеджере с IDEA» с подробностями не нашёл ни для одного.

## 4. Что расходится с прежними отчётами

1. **niri.** `compositor.md` и `tiling.md` главным минусом считают пустоту после закрытия окна. В найденных отзывах чаще другое:
   окна за краем забываются. В обоих отчётах этого нет.
2. **Hyprland.** «Четыре релиза из пяти ломали конфиг» отзывы подтверждают. Но часть людей это не пугает: чинится быстро, а один
   пришёл с niri и остаётся из-за надёжности после перехода на Lua ([r/NixOS, ≈27.08.2026](https://www.reddit.com/comments/1vz3fqi)).
3. **IDEA на Hyprland.** В `compositor.md` стоит «✔ [не проверено]», у #14345 версия «не сверена». Версия там 0.54.3, и
   добавилась #17130 на 0.57.2.
4. **sway.** `compositor.md` пишет «выбывает»: нет размытия и списка столов для оболочки. Это мерка для нашей оболочки. А для
   работы на sway люди как раз возвращаются — за спокойствием.
5. **river.** `compositor.md`: «своего WM нет — его надо написать». Писать не обязательно: есть готовые, например kwm (снимки 26 и
   27). В `tiling.md` 1,4 тыс. звёзд — это Codeberg, на GitHub 4 380.
6. **COSMIC.** В `tiling.md` нет жалоб на несколько мониторов и на ввод в окнах IDEA.
7. **Umbriel.** «Рано» подтверждается открытыми ошибками сна. Но на Debian 13 им уже пользуются каждый день (снимок 39).

## 5. Чего не хватает

- **Снимки.** По 6 на каждый нашлось, но не все равноценны. Старые: 5, 14, 15 (2024), 17 (2020), 29 (до 03.2025), 30 (2024). У 40 даты нет.
  На 42 нет ни одного окна, на 21 и 23 окна не плиткой. 1 и 4 — витрина сборки, 41 — картинка из новости о выпуске.
- **IDEA в кадре** не нашлась ни у кого: код на снимках в Neovim, Emacs, Helix или VS Code.
- **Уход с river, mango и Umbriel** описан скупо: людей мало.
- **Reddit** целиком не читался, часть смысла могла потеряться в пересказе.
- На снимке 20 обрезан низ: там была видна почта автора.

## 6. Источники снимков

| № | Источник |
|---|---|
| 1 | Omarchy, тема Matte Black, 12.2026 — https://github.com/omacom/omarchy |
| 2 | petobens, 09.2026 — https://github.com/petobens/dotfiles |
| 3 | theamallalgi, 10.2026 — https://github.com/theamallalgi/dotfiles |
| 4 | Omarchy, тема Flexoki Light, 12.2026 — https://github.com/omacom/omarchy |
| 5 | sajran, 09.2024 — https://lemmy.ml/post/20261983 |
| 6 | hexonide, 01.2026 — https://github.com/hexonide/rumda |
| 7 | dogfew, 04.2026 — https://github.com/niri-wm/niri/discussions/325#discussioncomment-16628848 |
| 8 | auralisx, 10.2025 — https://github.com/niri-wm/niri/discussions/325#discussioncomment-14668677 |
| 9 | miku4k, 11.2025 — https://github.com/niri-wm/niri/discussions/325#discussioncomment-14963410 |
| 10 | zeroby0, 12.2025 — https://github.com/niri-wm/niri/discussions/325#discussioncomment-15329897 |
| 11 | faukah, 12.2025 — https://github.com/niri-wm/niri/discussions/325#discussioncomment-15261495 |
| 12 | Etch9, 03.2026 — https://github.com/niri-wm/niri/discussions/325#discussioncomment-16150500 |
| 13 | somegeek, 11.2026 — https://programming.dev/post/60071726 |
| 14 | Eaglesrl, 07.2024 — https://lemmy.blahaj.zone/post/13913743 |
| 15 | TheMaxMur, 10.2024 — https://github.com/TheMaxMur/NixOS-Configuration |
| 16 | mccd, 05.2025 — https://lemmy.sdf.org/post/34793978 |
| 17 | max-baz, снимок 2020 года — https://github.com/max-baz/dotfiles |
| 18 | Yoddel_Hickory, 02.2026 — https://piefed.ca/c/unixporn/p/507865/sway-with-a-light-theme-for-daily-use |
| 19 | wezm, 04.2026 — https://github.com/pop-os/cosmic-comp/issues/2261 |
| 20 | kascesar, 04.2025 — https://github.com/pop-os/cosmic-comp/issues/1368 |
| 21 | b92c, 01.2026 — https://github.com/pop-os/cosmic-epoch/issues/2876 |
| 22 | KodeBarista, 02.2026 — https://github.com/KodeBarista/cosmic-themes |
| 23 | atraxsrc, 10.2026 — https://github.com/atraxsrc/cosmic-monochrome-theme |
| 24 | waterproof, 12.2025 — https://sh.itjust.works/post/52065353 |
| 25 | loutre, 10.2026 — https://jlai.lu/post/45037065 |
| 26 | proycon, 03.2026 — https://lemmy.world/post/44898804 |
| 27 | kewuaa, автор kwm, 01.2026 — https://github.com/kewuaa/kwm |
| 28 | spodobaev, 03.2026 — https://lemmy.ml/post/45144247 |
| 29 | Shinyzenith, снимок до 03.2025 — https://github.com/Shinyzenith/.dotfiles |
| 30 | GentooIsBased, 03.2024 — https://lemmy.ml/post/13021894 |
| 31 | mnpqraven, 11.2026 — https://github.com/mangowm/mango/issues/1605 |
| 32 | Mr Green, 05.2026 — https://mrgreen.blog/mango-window-manager/ |
| 33 | kevsantamaria, 06.2026 — https://github.com/kevsantamaria/mango-dotfiles |
| 34 | defce74, 05.2026 — https://github.com/mangowm/mango/issues/949 |
| 35 | Venomous27, 11.2026 — https://lemmy.world/post/53937929 |
| 36 | fxmfxmfx, 10.2026 — https://github.com/fxmfxmfx/mango-dotfiles |
| 37 | msakhraoui, 11.2026 — https://github.com/msakhraoui/umbriel-dotfiles |
| 38 | descryx, 11.2026 — https://github.com/descryx/nix-config |
| 39 | addy-dclxvi, Debian 13, 11.2026 — https://github.com/addy-dclxvi/debian-umbriel-dotfiles |
| 40 | alaserloon, без даты — https://github.com/alaserloon/dotfiles |
| 41 | Снимок к выходу 1.0, 12.2026 — https://linuxiac.com/noctalia-releases-umbriel-1-0-its-own-wayland-compositor/ |
| 42 | Schnee111, 10.2026 — https://github.com/Schnee111/dotfiles |
| 43 | ShamalLakshan, 08.2026 — https://github.com/ShamalLakshan/KDE_Plasma_Native_Pywal_EOS |
| 44 | Ashking-tech, 09.2026 — https://github.com/Ashking-tech/dotfiles |
| 45 | revaljonathan, 02.2026 — https://github.com/revaljonathan/Rice |
| 46 | prudhvibungatavula, 06.2026 — https://github.com/prudhvibungatavula/socrates-KDE |
| 47 | MakeUseOf, 05.2026 — https://www.makeuseof.com/this-extension-finally-turns-kde-into-a-tiling-window-manager |
| 48 | XDA, 12.2025 — https://www.xda-developers.com/didnt-believe-tiling-window-managers-this-one-changed-my-mind/ |
