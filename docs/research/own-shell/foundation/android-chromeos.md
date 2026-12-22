# Android SystemUI и ChromeOS Ash: чему учат оболочки больших команд

Исследование 2026-12-22 (backlog п. 93, ТЗ — `docs/prompts/own-shell-foundation.md`). Ничего не ставилось.

**Что прочитано.** Android — ветка `android17-qpr2-release`, коммит от 2 ноября 2026: ветка `main` в открытом
Android с 27 марта 2025 только для чтения ([доки][aosp-faq]). Chromium — `main` от 22 декабря 2026. Ссылки ведут на эти коммиты.

**Пометки.** «По докам», «в коде», «со слов автора», «вывод» (моё суждение), «не проверено». Цифры без ссылки
посчитаны скриптом по списку файлов этих коммитов.

---

## 1. Вывод

Обе оболочки пишут сотни людей годами. Полезны у них не слои сами по себе, а **правила, к которым они пришли
после переделок**. Почти все эти правила дешёвые. Дорогие механизмы вокруг них нужны, чтобы сотни людей не мешали
друг другу, и тебе не нужны.

### Берём

1. **Правда живёт не в том, кто рисует.** Умерла оболочка — Android всё равно считает экран закрытым, пока новая
   не докажет обратное. У тебя: заблокирован ли экран, решает композитор; что с VPN — файл `netguard`.
2. **Данные вниз, команды вверх.** Нажал на плитку Wi-Fi — плитка сама себя не перекрашивает. Она просит систему
   и ждёт нового состояния. То же правило уже записано для щита VPN.
3. **Чужой объект переписываем в свою простую запись на входе.** Экран видит «сеть Home, 3 деления, интернета
   нет», а не живой объект NetworkManager.
4. **Запреты проверяет машина, с первого дня и ошибкой.** SystemUI ввела проверку поздно и предупреждением —
   накопила 188 известных нарушений слоёв.
5. **Правила для ИИ-агентов — по одному на файл, рядом с кодом.** Ash уже так делает: «правило, почему, плохо,
   хорошо», и агент-ревьюер получает только правила той папки, которую меняли. Это самая свежая находка и самая
   близкая к твоему случаю.
6. **Демо-режим.** Одна команда показывает «Wi-Fi одно деление, батарея 7 %, щит красный» без железа. Нужен для
   снимков, для макетов и для агентов, у которых нет ноутбука.
7. **Безопасный запуск.** Падает несколько раз подряд — следующий запуск идёт без твоих правок, на умолчаниях.
8. **Цвета по ролям и галерея деталей рядом с кодом.**

### Не берём

Dagger, обязательный слой interactor, пары «интерфейс + реализация» на каждую тему, свою библиотеку потоков, Scene
Framework, API плагинов, сотни флагов, свой протокол между частями оболочки, сравнение снимков до пикселя. Причина
по каждому — в разделе 6.

### Где это расходится с первым заходом

- **Блокировка отдельным процессом** (`architecture.md` §4) — не единственный правильный вид. У Android блокировка
  живёт в одном процессе со шторкой, и это безопасно, потому что правду держит другой процесс. Отдельный процесс
  оставить можно: он дешёв. Но довод у него другой — «падение бара не трогает блокировку», а не «иначе опасно».
- **Уведомления внутри оболочки** (`backend.md` §4) — слабее, чем у Android. Там их хранит системный процесс, и
  перезапуск оболочки ничего не теряет. Это первый кандидат в отдельную службу на Go. Когда — раздел 7.
- **Проверка зависимостей скриптом** (`architecture.md` §8) — подтверждена обеими системами.

---

## 2. Android SystemUI

### Словарь для Java-разработчика

- **Repository** — как `@Repository` в Spring, только ходит не в базу, а в системную службу.
- **Interactor** — как `@Service`: правила предметной области. Не путать с системной службой.
- **View model** — готовый ответ для страницы: какой значок, виден ли, какая подпись.
- **View binder** — код, который перекладывает этот ответ в виджет.
- **Flow** — подписка на значение: изменилось — всем пришло новое.
- **Dagger** — внедрение зависимостей, как в Spring, но связи проверяются при сборке, а не при запуске.

### 1. Кто есть кто

```
system_server                      главный системный процесс, почти без рисования
├── WindowManagerService           где какое окно, кто сверху, закрыт ли экран
├── NotificationManagerService     принимает и хранит уведомления всех программ
├── StatusBarManagerService        почтовый ящик между системой и SystemUI
└── WifiService и другие           правда о железе
com.android.systemui               один постоянный процесс: всё, что «не приложение»
├── статус-бар, шторка, быстрые настройки
├── блокировка и ввод пароля
├── громкость, меню питания, отпечаток пальца, диалоги
└── WMShell                        окна рядом, перетаскивание; отдельная часть внутри процесса
com.android.systemui:screenshot    снимок экрана — отдельный процесс
com.android.launcher3              рабочий стол, список программ, недавние программы
surfaceflinger                     складывает готовые картинки всех окон в кадр
```

- SystemUI сама описывает себя так: «Everything you see in Android that's not an app» — постоянный процесс, который
  рисует интерфейс системы **вне** `system_server` ([README][sui-readme], по докам).
- Процесс один и помечен `persistent` ([манифест][sui-manifest], в коде). Отдельно вынесены снимок экрана и пара
  мелочей.
- **Launcher3 — отдельная программа.** Экран недавних программ тоже его: имя записано в настройке системы
  ([config.xml][fw-config], в коде). SystemUI говорит с ним через [`LauncherProxyService`][sui-launcher] и
  переподключается, если тот умер.
- Окна в кадр складывает SurfaceFlinger, сведения о них даёт WindowManager ([доки][sf]).

### 2. Почему граница именно здесь

- **Падения.** В коде службы статус-бара прямо написано: если он умрёт, `system_server` вместе с ним не умирает
  ([`StatusBarManagerService`][fw-sbms], в коде).
- **Права.** Решения («закрыт ли экран», «кому показать уведомление») принимает `system_server`, SystemUI их
  показывает (вывод из кода).
- **Замена.** Производитель телефона собирает свою SystemUI, не трогая ядро системы: для этого оставлены точки
  входа ([README][sui-readme]). Рабочий стол меняет и сам пользователь.
- Почему SystemUI когда-то вынесли из `system_server`, со слов авторов не нашёл: история коммитов на сайте закрыта.

### 3. Как части разговаривают

Вход один: система вызывает `IStatusBar`, внутри его принимает `CommandQueue` и раздаёт подписчикам. Выход —
обычные системные API ([README][sui-readme]).

**Весь путь значка Wi-Fi, от службы до пикселей** (в коде; файлы без пути лежат в
[`statusbar/pipeline/wifi/`][wifi-dir]):

```
WifiService (system_server)              роутер стал хуже слышен
   │  системные события
BaseWifiTracker.java                     библиотека внутри SystemUI, подписана на сеть
   │  «что-то изменилось»
data/   WifiRepositoryImpl.kt            переписал в свою запись WifiNetworkModel
        WifiRepositorySwitcher.kt        настоящие данные или демо-режим?
   │
domain/ WifiInteractor.kt                правила: значок скрыт принудительно? есть другие сети?
   │
ui/     viewmodel/WifiViewModel.kt       показывать ли вообще
        model/WifiIcon.kt                уровень 2, интернета нет → картинка с «!»
   │
        ├─ старый путь: WifiUiAdapter.kt → ModernStatusBarWifiView.kt + binder/WifiViewBinder.kt
        └─ новый путь:  WifiIconViewModel.kt → SystemStatusIcons.kt → compose/WifiIcon.kt
   │
окно статус-бара → SurfaceFlinger → пиксели
```

Какой из двух последних путей работает, решает флаг `SystemStatusIconsInCompose`. Его значение на телефонах не
проверено.

Три детали стоят дороже всей схемы:

- **Зачем своя запись.** Библиотека отдаёт *тот же самый* объект с новыми внутренностями. Подписка сравнивает,
  видит «тот же» и молчит. Поэтому его сразу переписывают в новую запись ([комментарий в коде][wifi-repo]). У
  niri-island та же беда с сетью в QML (`architecture.md` §3, урок 2).
- **Демо-режим — вторая реализация источника.** Всё, что ниже, не знает, что данные ненастоящие
  ([`WifiRepositorySwitcher`][wifi-switcher]).
- **Цена.** На один значок — 21 файл и 2598 строк вместе с лицензиями, без тестов. В interactor 9 полей, и 6 из них
  просто передают значение дальше ([код][wifi-interactor]).

**Обратный путь, нажатие на плитку:** [`WifiTileUserActionInteractor`][wifi-click] → `WifiRepository.scanForWifi()`
→ системный `WifiManager`. Новое состояние приходит обратно той же дорогой, снизу вверх. В доках это правило
сформулировано прямо: состояние плитки «is not directly modified by a user action» ([qs-tiles.md][sui-qs]).

Чтобы человек не гадал, сработало ли, рядом есть отдельное поле «ищу сеть». Оно само гаснет через 10 секунд, если
связь не появилась ([код][wifi-repo]). Готовый образец для кнопки «Войти» у щита: «Выполняется…», а потом либо
новое состояние, либо «не получилось».

### 4. Что будет, если часть упадёт

- **Упала SystemUI.** Бар и шторка пропадают и возвращаются. Перезапуск настолько обычен, что в доках его
  предлагают командой `am crash com.android.systemui` ([scene.md][sui-scene]).
- **Значки** `system_server` помнит и отдаёт новому процессу при регистрации ([код][fw-sbms]).
- **Уведомления** целы: их хранит не SystemUI. Она при подключении забирает список заново
  ([`NotificationListener`][sui-notif]).
- **Блокировка.** Связь пропала — `system_server` сразу ставит «экран закрыт», а новому процессу передаёт прежнее
  состояние. Комментарий в коде: «Assume keyguard is showing and secure until we know for sure»
  ([`KeyguardServiceDelegate`][fw-keyguard]).
- **Падает по кругу.** Больше пяти раз за 30 секунд — включается Rescue Party: по шагам сбрасывает настройки, в
  самом конце предлагает сброс телефона ([доки][rescue]).
- **Перед смертью** SystemUI пишет в файл последние записи журнала из памяти ([`LogBufferEulogizer`][sui-eulogy]).
  Поэтому причина видна, хотя обычно подробный журнал никуда не пишется.

### 5. Где настройки

- **Умолчания** — ресурсы сборки (`config.xml`), производитель накладывает поверх свои.
- **Выбор человека** — системная база `Settings.Secure`. Порядок плиток — строка через запятую.
- **Хозяин один.** Пока SystemUI работает, список плиток в памяти главный, а правку в базе мимо неё она **откатит**
  ([qs-tiles.md][sui-qs], по докам). Это честная защита от двух хозяев. Нам подходит обратный выбор: хозяин — файл в
  репо, оболочка его только читает.
- **Флаги** — отдельный слой для разработчиков, не настройки.

### 6. Как расширяется

- **Своя часть** — класс `CoreStartable`: «маленькая служба» с методом `start()`. Попал в список Dagger — запустился.
  Совет авторов: новая задача — новый класс, а не строчка в чужом ([corestartable.md][sui-start]).
- **Чужая плитка** — `TileService`: программа живёт в своём процессе, SystemUI рисует её плитку сама и отвязывается
  через 30 секунд после закрытия панели ([qs-tiles.md][sui-qs]).
- **Плагины** — чужой код прямо внутри процесса. Поэтому только для отладочных сборок и только с подписью системы.
  Упало — ищут виновника по стеку; не нашли — выключают **все** плагины ([plugins.md][sui-plugins]).
- **Доки здесь отстали от кода.** В обычной сборке плагины тоже грузятся, если пакет в списке доверенных
  ([`PluginActionManager`][sui-plugin-am], [список][sui-config]); так приходят часы для блокировки
  ([clock-plugins.md][sui-clock]).

### 7. Что переделывали и о чём жалели

**Огромные классы.** Комментарий авторов над [`CentralSurfacesImpl`][sui-central]: «In an ideal world, this class
would not exist… please avoid adding additional code to this monstrous class!» У него 96 зависимостей в конструкторе.
Строк в файле по версиям:

| Android | Статус-бар (`StatusBar` → `CentralSurfacesImpl`) | Панель шторки (`NotificationPanelView…`) |
|---|---|---|
| 8 | 7022 | 2552 |
| 10 | 4508 | 3161 |
| 13 | 4591 | 5181 |
| 15 | 3295 | 5387 |
| 17 QPR2 | 2816 | 4312 |

Девять лет разбирают первый файл, а второй за это время вырос вдвое и только потом начал худеть. *Вывод:* сложность
переехала к соседу. Предел на длину файла полезен, но сам по себе не лечит.

**Слои — с Android 14.** Первыми переписали значки Wi-Fi и сотовой связи. Старый код оставили рядом на одну версию
«just in case» и обещали полностью удалить в Android 15
([status-bar-data-pipeline.md][sui-pipeline]). Но в 17 QPR2 файлы `WifiSignalController` и `MobileSignalController`,
которые новая схема «completely replaces», всё ещё лежат в дереве. Кто ими пользуется, не проверено. *Вывод:* о
сроке удаления старого кода должна напоминать машина.

**Scene Framework.** Блокировка, ввод пароля, шторка и быстрые настройки стали отдельными «сценами», а переходы
описаны отдельно от содержимого: иначе анимации прорастают в каждый экран, и это «becomes unscalable over time».
Включён по умолчанию с выпуска 26Q3, старый код обещают удалить в 27Q1 ([scene.md][sui-scene]). До тех пор живут оба.

**Новую архитектуру уже поправляют:**
- в 2023-м view model отдавала наружу Flow; теперь линтер об этом предупреждает: «This is primarily a performance optimization»
  ([правило][lint-flow]), и таких мест в списке известных нарушений 887;
- переключение `mapLatest` дёргало кадры, ради него переписывают восемь ключевых цепочек ([документ][sui-mapdirect]).

**Проверка слоёв опоздала.** Правило «ui → domain → data» проверяет линтер ([код][lint-arch]), но это предупреждение
с припиской «не на новой архитектуре — не обращай внимания». В [списке прощённых][lint-base] 2836 замечаний, из них
188 — про слои.

**Документы врут, если их не проверять.** В доках: порядок запуска `CoreStartable` задать нельзя. В коде зависимости
между ними есть, их сортируют при старте ([`SystemUIApplicationImpl`][sui-app]).

### 8. Нам

- **Взять:** свою запись на входе, демо-источник, поле «жду ответа» с пределом времени, «не знаем — значит закрыто»,
  журнал в памяти с записью при падении.
- **Не брать:** устройство в пять ступеней на значок. Источник → (функция, если есть что решать) → экран.
- **Передумать,** если у темы появится второй экран с теми же правилами: тогда правило выносится в функцию, но не
  раньше.

---

## 3. ChromeOS Ash

### 1. Кто есть кто

```
session_manager                    запускает Chrome, следит, перезапускает
chrome                             один процесс: и оболочка, и главный процесс браузера
├── //ash                          окна, полка, быстрые настройки, уведомления, вход, блокировка
└── //chrome                       браузер, профили, синхронизация; знает про ash, а не наоборот
процессы страниц                   каждая вкладка отдельно
shill, powerd и другие             сеть, питание; разговор по D-Bus
```

- Ash — «the window manager and system UI for Chrome OS» ([README][ash-readme]). То есть **композитор и оболочка
  здесь одно целое**, как GNOME Shell, а не как niri с Quickshell.
- **Полка (shelf)** — четыре отдельных окошка: фон, кнопка «домой», значки программ, область состояния справа
  ([shelf/README][ash-shelf]).
- **UnifiedSystemTray** — кнопка с часами и батареей в углу; нажал — открылись быстрые настройки
  ([код][ash-tray]).

### 2. Почему граница именно здесь

Граница проходит внутри одного процесса, по папкам. **Ash не имеет права знать про `//chrome`**
([README][ash-readme]). Когда оболочке нужен браузер («открой настройки Bluetooth»), она вызывает интерфейс, который
объявила сама, а реализует его браузер:

```
ash/public/cpp/system_tray_client.h                         «покажи настройки Bluetooth» — объявлено в ash
chrome/browser/ui/ash/system/system_tray_client_impl.cc     как именно — написано в chrome
```

Это обычная инверсия зависимостей. Общий вход — [`ShellDelegate`][ash-delegate]. Зачем: оконному менеджеру не место в
зависимости от движка страниц ([webui/README][ash-webui]), а тесты поднимают почти весь интерфейс Ash без браузера
([README][ash-readme]).

**Держит границу файл [`DEPS`][ash-deps]:** список, что папке можно включать. Рядом с запретами написана причина. Вот
почему нельзя брать состояние входа из второго места: «Using both sources could create subtle inconsistencies».

**Обратная сторона:** делегаты распухают. В `SystemTrayClient` 58 обязательных методов, в `ShellDelegate` — 33.

### 3. Как части разговаривают

Значок Wi-Fi здесь короче:

```
shill                              системная служба сети
   │  D-Bus
cros_network_config.mojom          описание разговора о сети: типы и вызовы
   │
TrayNetworkStateModel              состояние сети для всей области состояния
   │
ActiveNetworkIcon                  какую картинку показать, с замочком VPN или без
   │
NetworkTrayView → UpdateIcon()     поставил картинку и попросил перерисовать
```

Файлы: [`tray_network_state_model.h`][ash-netmodel], [`network_tray_view.cc`][ash-nettray]. Одна модель на всех
зрителей, отдельного слоя «правил» нет. Модель ещё и притормаживает частые обновления списка сетей, чтобы не
перерисовывать зря. *Вывод:* это ближе к тому, что нужно нам, чем цепочка Android.

**Mojo** — язык описания вызовов между процессами Chromium, вроде gRPC. В Ash он остался там, где данные приходят из
служб. Большую часть разговора с браузером вернули к обычным вызовам (п. 7).

**Приём из полки: сначала прицелься, потом двигайся.** Части не подписываются на смену размера каждая сама. Один
распорядитель спрашивает у всех, где они хотят оказаться, и только потом двигает. Иначе часть на ходу узнаёт, что
сосед подвинулся, и дёргается ([shelf/README][ash-shelf]). Пригодится, если всплывашки, OSD и поповер окажутся в
одном углу.

### 4. Что будет, если часть упадёт

Падает Chrome — падает всё: и окна, и оболочка, и браузер. Поднимает `session_manager`
([README][cros-sm], по докам):

- экран не был закрыт — Chrome запускается снова в том же сеансе;
- **экран был закрыт — сеанс завершается**, «to avoid exposing a logged-in desktop on a potentially-unattended
  system»;
- падает по кругу — система перезагружается, потом перестаёт и ждёт обновления.

Отдельная хитрость ([`browser_job.cc`][cros-job], в коде): если Chrome несколько раз быстро умер, следующий запуск
идёт **без дополнительных флагов**, которые включил человек. Вдруг виноваты они.

### 5. Где настройки

Свой механизм `prefs`: настройки пользователя, настройки устройства и отдельные — для экрана входа. Умолчание
объявляет тот класс, который настройкой пользуется: такие классы «have the best knowledge of default
values» ([README][ash-readme]). Текстового конфига для человека нет.

### 6. Как расширяется

Оболочка — никак. Список плиток быстрых настроек вписан в код функцией [`InitFeatureTiles()`][ash-tiles]. Расширения
браузера и веб-приложения живут внутри браузера; на полку попадает только их значок. За это заплатили гибкостью, но
и ломать нечего.

### 7. Что переделывали и о чём жалели

**Границу «оболочка — браузер» пытались провести по процессам дважды.**

- **Mash, остановлен в апреле 2019.** Цель — оболочка в одном процессе, браузер в другом: чтобы тяжёлый браузер не
  тормозил систему и было видно, где чьё ([mus+ash][mash]). После остановки многие интерфейсы Mojo превратили в
  обычные ([README][ash-readme]). Но след остался: у списка программ до сих пор **две модели**, в `//ash` и в
  `//chrome`, — «left over from the mustash project» ([app_list/README][ash-applist]). Причину остановки в открытых
  документах не нашёл.
- **Lacros, 2020–2024.** Браузер отдельной программой, чтобы обновлять его без обновления всей системы. Документ
  честно называл цену: расход ресурсов и договор между частями, который терпит разницу в одну-две версии
  ([lacros.md][lacros]). Закрыт с версии M128. Google объяснил это так: тех же целей добьётся переход ChromeOS на
  части Android ([9to5Google][lacros-end], цитирует объявление). Сколько в решении было технических трудностей, Google
  не сказал.

**Чем кончилось.** В октябре 2026 вышли ноутбуки Googlebook: «Built on the Android technology stack and paired with
desktop foundations from ChromeOS» ([Google][googlebook]). В SystemUI уже есть папка `desktop/` и отдельный бар для
больших экранов. Рисует ли на Googlebook именно SystemUI, прямым источником не подтвердил.

*Вывод, осторожный:* SystemUI — отдельная программа и рассчитана на варианты: производитель может убрать или заменить
её экраны ([scene.md][sui-scene]). Ash срослась с композитором и браузером, и отделить браузер не вышло дважды. Для
требования «несколько композиторов» это довод за оболочку отдельной программой. Доказательством он станет, только если
подтвердится, что на Googlebook рисует именно SystemUI.

### 8. Нам

- **Взять:** список разрешённых зависимостей с причиной у каждого запрета; одну модель на тему; «прицелься, потом
  двигайся»; безопасный запуск.
- **Не брать:** Mojo, делегаты на каждый случай, оболочку внутри композитора.
- **Передумать** про границы по процессам, если часть надо обновлять отдельно или она опасна при падении. «Чтобы
  было чище» — не причина: Google дважды не довёл до конца именно это.

---

## 4. Качество: тесты, память, плавность

### Тесты

- **Один тест — два места** («multivalent»). Те же файлы собираются и для настоящего устройства, и для обычной
  Java-машины без телефона ([Android.bp][sui-bp], в коде). У нас то же: детали проверяются в `qmltestrunner` на
  сервере и работают в Quickshell на ноутбуке.
- **Kosmos** — набор готовых подделок для теста. Просишь модель Wi-Fi — получаешь её вместе со всем, что под ней, и
  меняешь одно: «сеть есть, уровень 1» ([`Kosmos.kt`][kosmos], [пример теста][wifi-test]). Нам хватит демо-источников.
- **Анимацию сверяют числами:** файл хранит положение элемента в каждом кадре, а не картинку ([пример][golden]).
- **Снимки Ash** сравнивают до пикселя ([инструкция][ash-pixel]). Чтобы снимок не дрожал, фиксируют время, заряд и
  обои, прячут мигающий курсор. Этот список берём для наших листов снимков, а сам запрет «не совпало — нельзя» — нет.

### Память

Google публикует цифры ([доки][mem], Android 17):

- SystemUI занимает около **45 МБ на часах, 60 МБ на телефоне с 6 ГБ и 180 МБ на телефоне с 16 ГБ**;
- для SystemUI ставят **пол**, а не потолок: 90 % рабочей памяти система не забирает даже при нехватке, чтобы шторка
  не тормозила. В первом выпуске Android 17 механизм выключен;
- потолки, 30–350 МБ, ставят фоновым службам: Bluetooth, телефонии.

Механизм — cgroup v2, тот же, что у systemd на Debian: `MemoryMin=` и `MemoryHigh=`
([systemd.resource-control][systemd-rc]). Наш порог 250 МБ (`README.md`) — того же порядка, но напрямую числа не
сравнить: Android не считает SystemUI страницы, общие со всеми программами. *Нам:* сначала измерить `memory.current`
службы оболочки, потом решать. Потолок `MemoryHigh` ставить осторожно: у предела процесс начинает тормозить.

### Плавность

- Измеряют не «в среднем», а **по действиям**: «открыл шторку», «потянул плитку» — таких действий 190
  ([`Cuj.java`][cuj]). Подробная запись сохраняется, если пропущено 3 кадра или кадр длился 64 мс
  ([`InteractionJankMonitor`][jank], умолчания в коде).
- **На обращение к другому процессу в главном потоке** ругается линтер, пока предупреждением ([правило][lint-binder]). Живой пример: одно
  добавление окна отпечатка держало главный поток около 30 мс и роняло кадры ([документ][udfps]). *Нам:* в QML тот же
  закон — запуск программ и чтение файлов только асинхронно.
- **Забытая анимация съедает батарею.** Значок отпечатка крутился на 120 Гц при погашенном экране: со слов авторов, +25 % расхода (8 мВт).
  Предложение авторов — помечать анимацию дольше 1000 кадров как подозрительную ([документ][leaky]). *Нам:* проверка
  «экран погас — оболочка не рисует» в чек-лист ноутбука.

### Правила для ИИ-агентов — у Chromium они уже есть

- В [`ash/knowledge_base/`][ash-kb] семь файлов, по одному правилу в каждом: правило, почему, плохой пример, хороший
  пример, насколько строго. Одно из них — «не добавляй новые горячие клавиши без согласования».
- Файл [`DIR_METADATA`][ash-dirmeta] говорит, к каким путям какие правила относятся. Агент-ревьюер берёт только их и
  в замечании называет номер правила ([описание][ruled]). Причина простая: общих правил уже сотни, все сразу в агента
  не помещаются.
- **Самое дорогое — время ревьюера:** «The time of our experts is our project's most scarce resource»
  ([accountability.md][account]). У нас ревьюер один. Поэтому замечание, которое ты сделал дважды, должно стать
  правилом или проверкой.

---

## 5. Дизайн-система рядом с кодом

- **Android.** Цвета считаются из обоев и раздаются всей системе ([`ThemeOverlayController`][theme-ctl]). Экраны
  SystemUI оборачивает [`PlatformTheme`][platform-theme]: цвета, шрифты, движение. Сверх Material — свои роли вроде
  «плитка включена», «плитка выключена» ([`AndroidColorScheme`][android-colors]).
- **Ash.** Имя цвета → ссылка на роль → значение, всё в [`ash_color_mixer.cc`][ash-mixer]. Старые имена ещё живы, а
  комментарий просит новый код брать общие роли напрямую.
- **Обе набрали лишнего:** цвет секундной стрелки, цвет графика батареи ([`ash_color_id.h`][ash-colorid]). Цвет на
  один виджет — это уже не роль.
- **Галерея Ash** — [`style_viewer`][ash-viewer]: окно со списком деталей слева и всеми видами выбранной справа.
  Открывается отладочной клавишей в самой оболочке. Кнопки, переключатели и поля лежат в той же папке `ash/style/`.

*Нам:* роли в `base/`, детали в `ui/`, галерея открывается командой в той же оболочке. Новая роль появляется, когда
её просят **два** места.

---

## 6. Приёмы по одному: нужны ли они тебе

| Приём | Нужен? | Почему и когда передумать |
|---|---|---|
| Данные вниз, команды вверх | **да** | без этого кнопка врёт |
| Своя запись вместо системного объекта | **да** | иначе изменения теряются |
| «Не знаем — считаем закрытым» | **да** | блокировка, секреты, щит VPN |
| Поле «жду ответа» с пределом времени | **да** | команды идут секунды |
| Проверка зависимостей | **да, ошибкой** | агенты повторяют то, что видят в коде |
| Одно правило — один файл для агентов | **да** | начать с 5–7, добавлять после повторного замечания |
| Демо-режим | **да** | заменяет половину подделок в тестах |
| Безопасный запуск после падений | **да** | конфиг правишь сам — сломаешь тоже сам |
| Роли цветов и галерея | **да** | уже решено в первом заходе |
| Журнал в памяти, запись при падении | позже | начать с journald; если причин падения не видно — добавить |
| Флаги на время переезда | один на кусок | с датой удаления: у SystemUI их 368 |
| Уведомления вне оболочки | позже | условие — раздел 7 |
| Слой domain (interactor) | функция, если есть что решать | у Wi-Fi 6 полей из 9 просто проброшены; [схема Google][img-arch] сама помечает слой «optional» |
| Dagger и список `CoreStartable` | нет | хватает списка кусков в `shell.toml` |
| Интерфейс + реализация на каждую тему | нет | кроме композитора и менеджера паролей: там замена настоящая |
| Свои потоки данных (Flow, Kairos) | нет | в QML свойства уже обновляются сами |
| Scene Framework | нет | он для четырёх экранов под одним пальцем; у тебя отдельные окна |
| API плагинов | нет | нужны версии, подпись, поиск виновника; чужих авторов нет |
| Mojo, свой протокол внутри оболочки | нет | процессы делят файлы, а не разговор |
| Сравнение снимков до пикселя | нет | каждая правка вкуса будет «ошибкой»; снимки — для глаз |
| Замеры 190 действий, телеметрия | нет | три замера на ноутбуке: память, покой, открытие панели |

**Прочный фундамент без лишних слоёв** — это пять «да» с начала таблицы и две проверки, которые выполняет машина.
Настраиваемость дают список кусков и роли цветов, а не плагины.

---

## 7. Доводы против

- **«Три ступени вместо пяти — потом пожалеете».** Возможно: `StatusBar` тоже начинался просто. Но вырос он без
  единого запрета, а у нас запрет стоит с первого дня. Знак тревоги — один файл начинают править ради разных тем.
- **Уведомления оставляем в оболочке, хотя Android делает иначе.** Причина — готовый приёмник в Quickshell. Цена —
  пришедшее в секунды перезапуска теряется. Вынести в службу на Go, если верно любое: оболочка падает чаще раза в
  неделю (условие из `backend.md` §9); уведомления понадобятся при выключенной оболочке; движок интерфейса меняется.
  До тех пор — записать в историю **до** показа.
- **Правила для агентов могут стать свалкой.** У Chromium их 856 в общей папке. Поэтому: правило без повторного
  случая не заводим, а то, что ловит скрипт, правилом не дублируем.
- **Мы смотрим на телефон.** Тайлинга, нескольких композиторов и клавиатуры как главного ввода здесь почти нет. Про
  это — `tiling.md`.

---

## 8. Что не подтверждено

- **Внутренние документы Google** (`go/sysui-arch`, `go/sysui-perf-dev-guide`) закрыты. Причины решений взяты из
  открытых доков и комментариев.
- **История файлов** на обоих сайтах требует входа. Кто и зачем делал правку, не видно; размеры сняты по веткам.
- **Почему остановили Mash** и сколько в закрытии Lacros было техники, а сколько стратегии.
- **Что рисует Googlebook:** SystemUI, перенесённый Ash или третье.
- **Что включено на телефонах:** значения флагов, включая Compose-значки, по коду не видны.
- **«Что увидит человек при падении»** — вывод из кода, на устройстве не смотрел.
- **Докладов авторов** про архитектуру SystemUI и Ash не нашёл; подробного поиска по видео не делал.
- Скачки размеров файлов показывают, что код уходил из класса, но не куда именно.

Картинка из доков Android «источник → правила → модель → значок»:
`~/yt-notes/research/own-shell/img/foundation/android-chromeos/status-bar-pipeline.png`
([источник][img-pipeline]). Скачанные файлы — `~/.hermes/cache/scratch/own-shell/foundation/android-chromeos/`,
папка временная.

<!-- ссылки -->
[sui-readme]: https://android.googlesource.com/platform/frameworks/base/+/008444ab4b0b846a884dcbe6de97d8d5cd4e7451/packages/SystemUI/README.md
[sui-manifest]: https://android.googlesource.com/platform/frameworks/base/+/008444ab4b0b846a884dcbe6de97d8d5cd4e7451/packages/SystemUI/AndroidManifest.xml#465
[sui-launcher]: https://android.googlesource.com/platform/frameworks/base/+/008444ab4b0b846a884dcbe6de97d8d5cd4e7451/packages/SystemUI/src/com/android/systemui/LauncherProxyService.java
[sui-scene]: https://android.googlesource.com/platform/frameworks/base/+/008444ab4b0b846a884dcbe6de97d8d5cd4e7451/packages/SystemUI/docs/scene.md
[sui-qs]: https://android.googlesource.com/platform/frameworks/base/+/008444ab4b0b846a884dcbe6de97d8d5cd4e7451/packages/SystemUI/docs/qs-tiles.md
[sui-start]: https://android.googlesource.com/platform/frameworks/base/+/008444ab4b0b846a884dcbe6de97d8d5cd4e7451/packages/SystemUI/docs/corestartable.md
[sui-plugins]: https://android.googlesource.com/platform/frameworks/base/+/008444ab4b0b846a884dcbe6de97d8d5cd4e7451/packages/SystemUI/docs/plugins.md
[sui-clock]: https://android.googlesource.com/platform/frameworks/base/+/008444ab4b0b846a884dcbe6de97d8d5cd4e7451/packages/SystemUI/docs/clock-plugins.md
[sui-pipeline]: https://android.googlesource.com/platform/frameworks/base/+/008444ab4b0b846a884dcbe6de97d8d5cd4e7451/packages/SystemUI/docs/status-bar-data-pipeline.md
[sui-mapdirect]: https://android.googlesource.com/platform/frameworks/base/+/008444ab4b0b846a884dcbe6de97d8d5cd4e7451/packages/SystemUI/docs/map-direct-migration.md
[leaky]: https://android.googlesource.com/platform/frameworks/base/+/008444ab4b0b846a884dcbe6de97d8d5cd4e7451/packages/SystemUI/docs/no_more_leaky_animations_design.md
[udfps]: https://android.googlesource.com/platform/frameworks/base/+/008444ab4b0b846a884dcbe6de97d8d5cd4e7451/packages/SystemUI/docs/udfps-off-main-thread-design.md
[img-arch]: https://android.googlesource.com/platform/frameworks/base/+/008444ab4b0b846a884dcbe6de97d8d5cd4e7451/packages/SystemUI/docs/modern-architecture.png
[aosp-faq]: https://source.android.com/docs/setup/about/faqs
[img-pipeline]: https://android.googlesource.com/platform/frameworks/base/+/008444ab4b0b846a884dcbe6de97d8d5cd4e7451/packages/SystemUI/docs/status-bar-pipeline.png
[sui-plugin-am]: https://android.googlesource.com/platform/frameworks/base/+/008444ab4b0b846a884dcbe6de97d8d5cd4e7451/packages/SystemUI/shared/src/com/android/systemui/shared/plugins/PluginActionManager.kt#229
[sui-config]: https://android.googlesource.com/platform/frameworks/base/+/008444ab4b0b846a884dcbe6de97d8d5cd4e7451/packages/SystemUI/res/values/config.xml#570
[sui-notif]: https://android.googlesource.com/platform/frameworks/base/+/008444ab4b0b846a884dcbe6de97d8d5cd4e7451/packages/SystemUI/src/com/android/systemui/statusbar/NotificationListener.java#106
[sui-eulogy]: https://android.googlesource.com/platform/frameworks/base/+/008444ab4b0b846a884dcbe6de97d8d5cd4e7451/packages/SystemUI/src/com/android/systemui/dump/LogBufferEulogizer.kt
[sui-central]: https://android.googlesource.com/platform/frameworks/base/+/008444ab4b0b846a884dcbe6de97d8d5cd4e7451/packages/SystemUI/src/com/android/systemui/statusbar/phone/CentralSurfacesImpl.java#227
[sui-app]: https://android.googlesource.com/platform/frameworks/base/+/008444ab4b0b846a884dcbe6de97d8d5cd4e7451/packages/SystemUI/src/com/android/systemui/application/impl/SystemUIApplicationImpl.java#383
[sui-bp]: https://android.googlesource.com/platform/frameworks/base/+/008444ab4b0b846a884dcbe6de97d8d5cd4e7451/packages/SystemUI/Android.bp#855
[wifi-dir]: https://android.googlesource.com/platform/frameworks/base/+/008444ab4b0b846a884dcbe6de97d8d5cd4e7451/packages/SystemUI/src/com/android/systemui/statusbar/pipeline/wifi/
[wifi-repo]: https://android.googlesource.com/platform/frameworks/base/+/008444ab4b0b846a884dcbe6de97d8d5cd4e7451/packages/SystemUI/src/com/android/systemui/statusbar/pipeline/wifi/data/repository/prod/WifiRepositoryImpl.kt#144
[wifi-switcher]: https://android.googlesource.com/platform/frameworks/base/+/008444ab4b0b846a884dcbe6de97d8d5cd4e7451/packages/SystemUI/src/com/android/systemui/statusbar/pipeline/wifi/data/repository/WifiRepositorySwitcher.kt
[wifi-interactor]: https://android.googlesource.com/platform/frameworks/base/+/008444ab4b0b846a884dcbe6de97d8d5cd4e7451/packages/SystemUI/src/com/android/systemui/statusbar/pipeline/wifi/domain/interactor/WifiInteractor.kt#74
[wifi-click]: https://android.googlesource.com/platform/frameworks/base/+/008444ab4b0b846a884dcbe6de97d8d5cd4e7451/packages/SystemUI/src/com/android/systemui/qs/tiles/impl/wifi/domain/interactor/WifiTileUserActionInteractor.kt
[wifi-test]: https://android.googlesource.com/platform/frameworks/base/+/008444ab4b0b846a884dcbe6de97d8d5cd4e7451/packages/SystemUI/multivalentTests/src/com/android/systemui/statusbar/pipeline/wifi/ui/viewmodel/WifiViewModelTest.kt
[kosmos]: https://android.googlesource.com/platform/frameworks/base/+/008444ab4b0b846a884dcbe6de97d8d5cd4e7451/packages/SystemUI/tests/utils/kosmos/src/com/android/systemui/kosmos/Kosmos.kt
[golden]: https://android.googlesource.com/platform/frameworks/base/+/008444ab4b0b846a884dcbe6de97d8d5cd4e7451/packages/SystemUI/compose/scene/tests/goldens/changeScene_simplyCommit_commitsAndAnimatesToTargetScene.motion.json
[lint-flow]: https://android.googlesource.com/platform/frameworks/base/+/008444ab4b0b846a884dcbe6de97d8d5cd4e7451/packages/SystemUI/checks/src/com/android/internal/systemui/lint/ExposeFlowFromUiLayerDetector.kt
[lint-arch]: https://android.googlesource.com/platform/frameworks/base/+/008444ab4b0b846a884dcbe6de97d8d5cd4e7451/packages/SystemUI/checks/src/com/android/internal/systemui/lint/CleanArchitectureDependencyViolationDetector.kt
[lint-binder]: https://android.googlesource.com/platform/frameworks/base/+/008444ab4b0b846a884dcbe6de97d8d5cd4e7451/packages/SystemUI/checks/src/com/android/internal/systemui/lint/BinderCallOnMainThreadDetector.kt
[lint-base]: https://android.googlesource.com/platform/frameworks/base/+/008444ab4b0b846a884dcbe6de97d8d5cd4e7451/packages/SystemUI/lint-baseline.xml
[theme-ctl]: https://android.googlesource.com/platform/frameworks/base/+/008444ab4b0b846a884dcbe6de97d8d5cd4e7451/packages/SystemUI/src/com/android/systemui/theme/ThemeOverlayController.java#114
[platform-theme]: https://android.googlesource.com/platform/frameworks/base/+/008444ab4b0b846a884dcbe6de97d8d5cd4e7451/packages/SystemUI/compose/core/src/com/android/compose/theme/PlatformTheme.kt
[android-colors]: https://android.googlesource.com/platform/frameworks/base/+/008444ab4b0b846a884dcbe6de97d8d5cd4e7451/packages/SystemUI/compose/core/src/com/android/compose/theme/AndroidColorScheme.kt
[fw-config]: https://android.googlesource.com/platform/frameworks/base/+/008444ab4b0b846a884dcbe6de97d8d5cd4e7451/core/res/res/values/config.xml#4063
[fw-sbms]: https://android.googlesource.com/platform/frameworks/base/+/008444ab4b0b846a884dcbe6de97d8d5cd4e7451/services/core/java/com/android/server/statusbar/StatusBarManagerService.java#1499
[fw-keyguard]: https://android.googlesource.com/platform/frameworks/base/+/008444ab4b0b846a884dcbe6de97d8d5cd4e7451/services/core/java/com/android/server/policy/keyguard/KeyguardServiceDelegate.java#201
[cuj]: https://android.googlesource.com/platform/frameworks/base/+/008444ab4b0b846a884dcbe6de97d8d5cd4e7451/core/java/com/android/internal/jank/Cuj.java
[jank]: https://android.googlesource.com/platform/frameworks/base/+/008444ab4b0b846a884dcbe6de97d8d5cd4e7451/core/java/com/android/internal/jank/InteractionJankMonitor.java#98
[sf]: https://source.android.com/docs/core/graphics/surfaceflinger-windowmanager
[rescue]: https://source.android.com/docs/core/tests/debug/rescue-party
[mem]: https://source.android.com/docs/core/perf/system-memory-budgets
[systemd-rc]: https://www.freedesktop.org/software/systemd/man/257/systemd.resource-control.html
[ash-readme]: https://chromium.googlesource.com/chromium/src/+/83983b519225758a78f9ec778e3bc5d2b82992bf/ash/README.md
[ash-shelf]: https://chromium.googlesource.com/chromium/src/+/83983b519225758a78f9ec778e3bc5d2b82992bf/ash/shelf/README.md
[ash-tray]: https://chromium.googlesource.com/chromium/src/+/83983b519225758a78f9ec778e3bc5d2b82992bf/ash/system/unified/unified_system_tray.h#52
[ash-delegate]: https://chromium.googlesource.com/chromium/src/+/83983b519225758a78f9ec778e3bc5d2b82992bf/ash/shell_delegate.h
[ash-webui]: https://chromium.googlesource.com/chromium/src/+/83983b519225758a78f9ec778e3bc5d2b82992bf/ash/webui/README.md
[ash-deps]: https://chromium.googlesource.com/chromium/src/+/83983b519225758a78f9ec778e3bc5d2b82992bf/ash/DEPS
[ash-netmodel]: https://chromium.googlesource.com/chromium/src/+/83983b519225758a78f9ec778e3bc5d2b82992bf/ash/system/network/tray_network_state_model.h
[ash-nettray]: https://chromium.googlesource.com/chromium/src/+/83983b519225758a78f9ec778e3bc5d2b82992bf/ash/system/network/network_tray_view.cc
[ash-tiles]: https://chromium.googlesource.com/chromium/src/+/83983b519225758a78f9ec778e3bc5d2b82992bf/ash/system/unified/unified_system_tray_controller.cc#359
[ash-applist]: https://chromium.googlesource.com/chromium/src/+/83983b519225758a78f9ec778e3bc5d2b82992bf/ash/app_list/README.md
[ash-pixel]: https://chromium.googlesource.com/chromium/src/+/83983b519225758a78f9ec778e3bc5d2b82992bf/ash/test/pixel/README.md
[ash-kb]: https://chromium.googlesource.com/chromium/src/+/83983b519225758a78f9ec778e3bc5d2b82992bf/ash/knowledge_base/
[ash-dirmeta]: https://chromium.googlesource.com/chromium/src/+/83983b519225758a78f9ec778e3bc5d2b82992bf/ash/DIR_METADATA
[ruled]: https://chromium.googlesource.com/chromium/src/+/83983b519225758a78f9ec778e3bc5d2b82992bf/agents/skills/ruled-code-review/SKILL.md
[account]: https://chromium.googlesource.com/chromium/src/+/83983b519225758a78f9ec778e3bc5d2b82992bf/docs/accountability.md
[ash-mixer]: https://chromium.googlesource.com/chromium/src/+/83983b519225758a78f9ec778e3bc5d2b82992bf/ash/style/ash_color_mixer.cc
[ash-colorid]: https://chromium.googlesource.com/chromium/src/+/83983b519225758a78f9ec778e3bc5d2b82992bf/ash/style/ash_color_id.h
[ash-viewer]: https://chromium.googlesource.com/chromium/src/+/83983b519225758a78f9ec778e3bc5d2b82992bf/ash/style/style_viewer/system_ui_components_style_viewer_view.h
[cros-sm]: https://chromium.googlesource.com/chromiumos/platform2/+/eef4f49b7fd02561a92bf370736ad46f4342caf4/login_manager/README.md#crashes
[cros-job]: https://chromium.googlesource.com/chromiumos/platform2/+/eef4f49b7fd02561a92bf370736ad46f4342caf4/login_manager/browser_job.cc#48
[mash]: https://new.chromium.org/developers/mus-ash/
[lacros]: https://chromium.googlesource.com/chromium/src/+/refs/tags/128.0.6613.40/docs/lacros.md
[lacros-end]: https://9to5google.com/2024/07/12/chromeos-lacros-ending/
[googlebook]: https://blog.google/products-and-platforms/devices/googlebook/pre-order-googlebook/
