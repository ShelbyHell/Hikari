# Changelog

Each release has a section in English and in Russian; the release workflow puts them in
the signed manifest, and the panel shows the one in its language.

## 0.5.1.5-rc.6
### en
- **Customize Overview** with the sliders next to **New client**. Hide widgets, drag them into place or use the arrows to reorder them. The browser saves each administrator’s layout separately. You can restore the default layout at any time.
- **Notifications** under the bell show offline nodes, protocol failures, subscriptions expiring within seven days and panel or node update issues. The bell also tells you when a new Hikari version is available. Open an alert to go to the affected node or list of clients. Read status is saved in this browser.
- **Quick actions** are available in search. Press Ctrl+K or ⌘K and type `>`, or tap **Actions only** on your phone. Open a form to add a client, plan, node or protocol, or jump to expiring subscriptions.
- **Install Hikari** from the profile menu to open the admin panel in its own window. On iPhone and iPad, use **Share** → **Add to Home Screen** in Safari. Installation requires HTTPS with a trusted certificate. The app needs a connection to the server.
- **Page transitions** now animate when you switch sections. Changing a filter or tab keeps the page in place. The panel respects your system’s reduced motion setting.
- **The English and Russian READMEs** now show Overview and Clients on desktop and mobile. GitHub Actions compares both layouts against these screenshots on pull requests.
### ru
- **Настройка обзора** открывается по нажатию на значок с ползунками рядом с кнопкой «Новый клиент». Скройте лишние виджеты, перетащите остальные или поменяйте их порядок стрелками. Браузер сохраняет раскладку отдельно для каждого администратора. В любой момент можно вернуть исходный порядок и видимость виджетов.
- **Центр уведомлений** открывается по нажатию на колокольчик. Он сообщает о недоступных нодах, сбоях протоколов, новых версиях Hikari и ошибках обновления панели или нод. Здесь же видно, у скольких клиентов подписка истекает в ближайшие семь дней. Из уведомления можно перейти к нужной ноде или списку клиентов. Отметки о прочтении сохраняются в этом браузере.
- **Быстрые действия** появились в поиске. Нажмите Ctrl+K или ⌘K и введите `>`. На телефоне выберите «Только действия». Можно открыть форму добавления клиента, тарифа, ноды или протокола либо перейти к истекающим подпискам.
- **Установить Hikari** можно из меню профиля. Панель будет открываться в отдельном окне. На iPhone и iPad в Safari нажмите «Поделиться» → «На экран „Домой“». Для установки нужен HTTPS с доверенным сертификатом, для работы — подключение к серверу.
- **Переходы между разделами** стали плавными. При смене фильтра или вкладки страница остаётся на месте. Если в системе включено сокращение движения, панель отключает анимацию переходов.
- **В обеих версиях README** появились скриншоты разделов «Обзор» и «Клиенты» на компьютере и телефоне. При проверке пул-реквестов GitHub Actions сравнивает обе версии интерфейса с этими снимками.

## 0.5.1.5-rc.5
### en
- **Material 3 Expressive** brings a new look to the admin panel, from sign-in and two-factor verification to plans, payments, addons and settings. On phones, the main sections are in the bottom bar and forms open from the bottom of the screen.
- **Quick search** opens with Ctrl+K or ⌘K. Type a client name or a section title, then use the arrow keys and Enter to open a result.
- **Appearance** is available on the sign-in screen and in the top bar. Choose from 25 presets, follow the system theme or pick your own accent in light or dark mode. The browser remembers your choice.
- **Overview and monitoring** show CPU and memory gauges, network speeds and node availability over time. Use the arrow keys to explore the traffic chart. You can also filter nodes by status.
- **Client management** has updated filters and bulk actions. The Protocols page marks the selected preset with a checkmark and has redesigned controls for copying connections and changing their order in subscriptions.
- **Subscriptions and the Telegram Mini App** have new layouts for checking traffic, managing devices and choosing a plan or payment method. The public status page, website, documentation and README banners now match the panel.
### ru
- **Панель в стиле Material 3 Expressive.** Обновили экраны входа и двухфакторной проверки, тарифы, платежи, аддоны и настройки. На телефоне основные разделы доступны на нижней панели, а формы открываются снизу.
- **Быстрый поиск** открывается по Ctrl+K или ⌘K. Введите имя клиента или название раздела, выберите результат стрелками и нажмите Enter.
- **Оформление** можно изменить на экране входа и в верхней панели. Доступны 25 готовых тем, системный режим и выбор своего оттенка для светлой и тёмной темы. Браузер запоминает выбор.
- **Обзор и мониторинг** показывают загрузку процессора, использование памяти, скорость сети и историю доступности нод. Точки на графике трафика можно выбирать стрелками. В списке нод появился фильтр по состоянию.
- **В разделе «Клиенты»** обновлены фильтры и массовые действия. В разделе «Протоколы» выбранный пресет теперь отмечен галочкой. Обновили формы копирования подключений и настройки их порядка в подписке.
- **На странице подписки и в Telegram Mini App** обновлены экраны расхода трафика, управления устройствами, выбора тарифа и способа оплаты. В стиле панели также оформлены публичная страница статуса, сайт, документация и баннеры README.

## 0.5.1.5-rc.4
### en
- **GOST Relay** is now available over WebSocket or TCP with optional TLS and UDP. For WebSocket, you can set the path, Host header, extra headers and multiplexing.
- **Tailscale** can route traffic through an approved exit node in your tailnet. You can also use a Headscale control server. Replacing the auth key creates a new device registration. Revoke unused devices in the admin console.
- **Outbound settings** are available under Nodes → ⋯ → Outbound settings. Update the source node, configure GOST Relay or Tailscale, then select the outbound for each connection under Protocols. Credentials stay out of client subscriptions.
- **DNS and Fake-IP** settings for mihomo profiles now include IPv4 and IPv6 pools, TTL, filters and persistence across restarts. Client profiles and nodes can use separate resolvers for direct connections and proxy addresses, fallback servers with filters, HTTP/3 and configurable caching.
- **Hysteria2 imports** now handle bracketed IPv6 addresses and port ranges in external subscriptions. Both `hy2://` and `hysteria2://` links accept a port list in the address or in `mport`. An invalid range affects only that entry.
### ru
- **GOST Relay** поддерживает WebSocket и TCP. Можно включить TLS и UDP. Для WebSocket настраиваются путь, заголовок Host, дополнительные заголовки и мультиплексирование.
- **Tailscale** позволяет направить трафик через разрешённый выходной узел вашей сети. Можно использовать сервер управления Headscale. Замена ключа создаёт новую регистрацию устройства. Отзовите старые устройства в консоли управления, если они больше не нужны.
- **Настройки выходов** доступны в меню «Ноды → ⋯ → Настройки выходов». Обновите исходную ноду, настройте GOST Relay или Tailscale и выберите выход для каждого подключения в разделе «Протоколы». Данные авторизации не попадают в подписки клиентов.
- **DNS и Fake-IP** в профилях mihomo теперь позволяют задать диапазоны IPv4 и IPv6, TTL, фильтры и сохранение адресов между запусками. Для клиентов и нод можно настроить отдельные DNS-серверы для прямых подключений и адресов прокси, резервные серверы с фильтрами, HTTP/3 и кэш.
- **Импорт Hysteria2** из внешних подписок теперь распознаёт IPv6 в квадратных скобках и диапазоны портов. В ссылках `hy2://` и `hysteria2://` список портов можно указать в адресе или параметре `mport`. При ошибке в диапазоне панель пропустит только эту запись.

## 0.5.1.5-rc.3
### en
- **Node monitoring** shows server CPU and RAM usage over 24 hours, 7 days or 30 days. The panel starts recording samples after the upgrade and keeps them for 31 days.
- **Availability history** shows when the node answered the panel. Uptime counts successful checks as a percentage of recorded checks. Gaps are shown separately.
- **Cascade latency** shows how long the source node takes to open a TCP connection to each next hop, including DNS lookup. Update the source node to enable measurements.
- **Active users by protocol** shows unique accounts, bound devices and open TCP streams. It includes activity over the last five minutes and all open TCP streams. Shared keys provide only a stream count.
- **CPU and RAM alerts** are off by default. Set thresholds under Telegram → Alerts to me. The panel sends an alert after about 30 seconds at or above the threshold and a recovery message after two readings below it.
- **Public status page** is available at `/status` on the subscription host. Enable it under Settings → General. It shows only the public name and availability of each enabled node. Nodes without a public name stay hidden.
### ru
- **Мониторинг нод** показывает загрузку CPU и использование RAM всего сервера за 24 часа, 7 или 30 дней. Панель начинает собирать данные после обновления и хранит их 31 день.
- **История доступности** показывает, когда нода отвечала панели. Uptime рассчитывается как доля успешных проверок среди записанных. Периоды без наблюдений отмечены отдельно.
- **Задержка в каскаде** показывает, сколько времени исходная нода устанавливает TCP-соединение с каждой соседней нодой выхода, включая поиск адреса в DNS. Для замеров обновите исходную ноду.
- **Статистика по протоколам** показывает число уникальных аккаунтов, привязанных устройств и открытых TCP-потоков. В неё входят пользователи с активностью за последние пять минут или с открытыми TCP-потоками. Для общих ключей доступно только число потоков.
- **Оповещения о нагрузке CPU и RAM** по умолчанию выключены. Задайте пороги в разделе «Telegram → Оповещения мне». Если нагрузка держится на уровне порога или выше около 30 секунд, панель пришлёт предупреждение. После двух замеров ниже порога придёт сообщение о восстановлении.
- **Публичная страница статуса** доступна по пути `/status` на домене подписки. Включите её в разделе «Настройки → Основное». Для каждой включённой ноды видны только публичное имя и состояние. Ноды без публичного имени скрыты.

## 0.5.1.5-rc.2
### en
- **Copy connections between nodes** from the Protocols page. Hikari generates fresh protocol keys and passwords and can pick a free port. The copy uses the destination node’s certificate, direct routing and the main traffic pool. You can leave it disabled while you adjust the settings.
- **Subscription order** lets you mix connections from different nodes by dragging them or using the arrows. You can restore the node order at any time. External subscriptions stay at the end.
- **Sudoku v2** now has controls for TCP and UDP, HTTPMask, session count, padding rate and encoding table. Selecting UDP-only mode turns off HTTPMask.
- **Snell** lets you select versions 1–6 and enable UDP over TCP from v3 onward. The v6 form also supports the mode and optional `userkey` client ID.
- **NaiveProxy** lets you switch between HTTPS and QUIC, tune QUIC congestion control and manage the node certificate. Certificate changes apply separately to all TLS connections on that node.
- **Compatibility checks** show the node’s mihomo version and the minimum client version. The panel blocks incompatible presets on known older cores and warns when the node is offline or its version is unknown.
- **Subscription diagnostics** now distinguish invalid ports, missing NaiveProxy certificates, fingerprint mismatches, untrusted issuers and server name mismatches.
### ru
- **Копирование подключений между нодами** доступно в разделе «Протоколы». Hikari создаёт новые ключи и пароли протокола и может подобрать свободный порт. Копия использует сертификат целевой ноды, прямой выход и основной пул трафика. На время настройки её можно оставить выключенной.
- **Порядок в подписке** позволяет чередовать подключения разных нод. Перетаскивайте их или используйте стрелки. В любой момент можно вернуть порядок по нодам. Внешние подписки остаются в конце списка.
- **Sudoku v2** теперь можно настроить в форме. Выберите TCP, UDP или оба транспорта, задайте число соединений, долю padding и таблицу кодирования. Переключатель HTTPMask доступен в режимах с TCP.
- **Snell** позволяет выбрать версию от 1 до 6 и включить передачу UDP через TCP начиная с v3. Для v6 в форме также доступны режим и необязательный идентификатор клиента `userkey`.
- **NaiveProxy** позволяет переключаться между HTTPS и QUIC, настраивать управление перегрузкой QUIC и менять сертификат ноды. Смена сертификата сохраняется отдельно и затрагивает все TLS-подключения этой ноды.
- **Проверка совместимости** показывает версию mihomo на ноде и минимальную версию ядра клиента. Если ядро ноды слишком старое, панель блокирует добавление несовместимого пресета. Если нода недоступна или версия неизвестна, панель показывает предупреждение.
- **Проверка подписки** теперь различает неверный порт, отсутствие сертификата NaiveProxy, несовпадение отпечатка, недоверенный центр сертификации и несовпадение имени сервера.

## 0.5.1.5-rc.1
### en
- **mihomo 1.19.36** is now the core version on nodes and in subscription previews. Hikari includes NaiveProxy and Sudoku v2 only in subscriptions for apps reporting mihomo 1.19.36 or later.
- **NaiveProxy** has separate HTTPS (TCP) and QUIC (UDP) presets. Both carry UDP traffic over UoT v2 and support per-user credentials, traffic accounting and quotas. Subscription diagnostics use the node’s existing certificate without issuing or renewing it.
- **Sudoku v2** gives each user a separate key with individual traffic accounting and quotas. You can run it alongside v1 for older clients. By default, v2 uses the same port for TCP and UDP. Automatic port selection, node checks and UFW rules now cover both transports.
- **Sudoku v1** keeps existing templates and the shared key. Hikari converts `padding-min` and `padding-max` when generating the configuration. For example, older clients keep the 2–7% range, while mihomo 1.19.36 uses `padding-rate: 0.07` (0–7%).
- **Snell v5 and v6** are now supported. The new v6 preset requires mihomo 1.19.34+ or 1.19.35+ with the optional `userkey` client ID. Access still uses a shared key. The v3 preset remains available.
- **XHTTP** now lets you set the HTTP/2 receive window per stream in the panel or API. Clients with mihomo 1.19.35+ receive `max-receive-buffer-per-stream`. Older clients keep the connection without this setting.
### ru
- **mihomo 1.19.36** теперь используется на нодах и в предпросмотре подписок. Панель добавляет NaiveProxy и Sudoku v2 в подписку только для приложений, которые сообщают версию mihomo 1.19.36 или новее.
- **NaiveProxy** получил отдельные пресеты для HTTPS (TCP) и QUIC (UDP). Оба передают UDP-трафик через UoT v2 и поддерживают индивидуальные логины и пароли, учёт трафика и лимиты по пользователям. При проверке подписки панель использует текущий сертификат ноды без его выпуска или продления.
- **Sudoku v2** поддерживает отдельные ключи, учёт трафика и лимиты для каждого пользователя. Можно добавить v2 отдельным подключением и оставить v1 для старых клиентов. По умолчанию v2 использует один порт для TCP и UDP. Автоподбор порта, проверка ноды и правила UFW теперь учитывают оба протокола.
- **Sudoku v1** сохраняет существующие шаблоны и общий ключ. Панель преобразует `padding-min` и `padding-max` при формировании конфигурации. Например, старые клиенты сохраняют диапазон 2–7%, а mihomo 1.19.36 применяет `padding-rate: 0.07` (0–7%).
- **Snell v5 и v6** теперь доступны в Hikari. Для нового пресета v6 нужен mihomo 1.19.34+, а с идентификатором клиента `userkey` — 1.19.35+. Для доступа по-прежнему используется общий ключ. Пресет v3 сохранён.
- **XHTTP** позволяет настроить окно приёма HTTP/2 для каждого потока через панель или API. Клиенты с mihomo 1.19.35+ получают параметр `max-receive-buffer-per-stream`. У старых клиентов подключение остаётся в подписке без этого параметра.

## 0.5.1.4-rc.18
### en
- **Subscription delivery check for Happ and Clash**:
  - Added a read-only check in the user's card showing which nodes and protocols the selected app will receive.
  - Excluded connections explain the reason: unsupported protocol, mihomo version, disabled inbound, user access, exhausted pool, invalid config, and more.
  - The check does not reveal subscription links or keys, bind a device, or record a subscription fetch.
### ru
- **Проверка состава подписки для Happ и Clash**:
  - В карточке пользователя появилась проверка, показывающая, какие ноды и протоколы получит выбранное приложение.
  - Для исключённых подключений указывается причина: неподдерживаемый протокол, версия mihomo, выключенный inbound, доступ пользователя, исчерпанный пул, ошибочная конфигурация и другие.
  - Проверка не раскрывает ссылки и ключи подписки, не привязывает устройство и не записывает загрузку подписки.

## 0.5.1.4
### en
- **Shared port 443 and Multi-REALITY key routing**:
  - Nodes can share TCP port 443 across multiple inbounds using an SNI router with PROXY protocol v2 support.
  - Multiple REALITY protocols can share a single masking domain/SNI: the node inspects the ClientHello and routes the client to the inbound whose key matches its session ID, forwarding unknown traffic to the camouflage destination.
  - Added node and protocol controls in the panel («Shared port 443» and «Through shared 443»); client subscriptions automatically receive port 443.
- **Ready-made routing templates**:
  - Added a curated catalog of routing templates in `Settings → Routing → YAML`:
    - **«Blocked only (privWL)»**: routes only blocked/throttled Russian resources through VPN, passing direct traffic locally.
    - **«All RU direct (Davoyan)»**: keeps Russian websites and subnets direct, sending international traffic through VPN.
  - Interactive drawer allows viewing rules, toggling options, copying to clipboard, and applying directly into the template editor.
- **Live device inspector & connection reset**:
  - Added an active device inspector on user device pages (`GET /api/v1/users/{id}/online`) showing real-time online connections per node, source IPs, OS versions, hardware models, and client apps.
  - Added a «Reset connections» action (`POST /api/v1/users/{id}/reset-connections` and `POST /v1/slots/reset` on nodes) that gracefully terminates active TCP/UDP sessions without revoking keys, prompting client apps to reconnect instantly.
- **Telegram group topics & Discord webhook alerts**:
  - Administrative alerts now support delivery to Telegram supergroups with topic threads (`group_chat_id` and `group_thread_id`).
  - Added Discord webhook alert delivery with secret storage, markdown formatting, and test delivery checks.
- **Admin authentication & OAuth enhancements**:
  - **GitHub OAuth direct routing**: `/api/v1/auth/github/callback` and `/start` route directly on the panel domain without exposing secret admin paths, while maintaining domain isolation on `sub_domain` and `sni_domain`. Includes `redirect_uri` persistence and RFC 9207 `iss` support.
  - **Telegram & GitHub OAuth sign-in**: administrators can sign in via Telegram bot QR/deep-link confirmation or GitHub OAuth 2.0.
  - **Security login alerts**: instant alerts on every successful admin sign-in with client IP, User-Agent, timestamp, and a one-click session termination button (`tgkill`).
  - **One-click account binding**: quick binding of Telegram and GitHub accounts directly from Security Settings.
  - **Session method tracking**: active sessions display badges indicating authentication method and identity.
  - **GitHub Organizations & Teams**: `allowed_orgs` allows granting panel access to members of specific GitHub organizations.
- **Node cascade routing & editor redesign**:
  - Added per-node cascade routing rules to redirect matching traffic through exit nodes before whole-protocol exits apply.
  - Added full RULE-SET support (`RULE-SET,<name>` and `RULE-SET,<name>,no-resolve`) referencing built-in service lists, custom route lists, or direct HTTPS URLs with automatic rule provider generation.
  - Added a CodeMirror JSON editor for cascade rules with syntax highlighting, line numbers, sample insertion, and interactive chips.
  - Support for pasting plain mihomo/YAML rule lists directly into the cascade editor.
  - Atomic bulk rule replacement API (`PUT /api/v1/nodes/{id}/cascade/rules`).
- **IPv6 controls & diagnostics**:
  - Individual per-node IPv6 toggle (`hikari node set <id> -ipv6=false`) that disables AAAA resolution and blocks direct IPv6 traffic to prevent connection stalls on hosts without IPv6 routing.
  - Subscription client profile IPv6 toggle in `Settings → Routing → Fine-tuning` (disabled by default to prevent timeouts).
  - Diagnostic IPv6 check (`hikari node check`) testing connectivity via fixed targets without DNS.
- **Domains, TLS & infrastructure**:
  - **Dedicated SNI domain (`sni_domain`)**: isolate panel admin, subscriptions, and traffic across three distinct domains.
  - **Cloudflare Proxied support**: complete support for Cloudflare orange-cloud proxying on panel, subscription, SNI, and node domains with real client IP extraction via `CF-Connecting-IP`.
  - **Seamless panel domain change/removal**: interactive confirmation dialog with automatic countdown and dual-certificate serving during ACME transitions to avoid self-signed TLS errors.
  - **Core & dependencies**: updated Mihomo core to 1.19.34 and resolved Docker build compatibility with Node 25.
### ru
- **Общий порт 443 и Multi-REALITY по ключам**:
  - Ноды могут делить порт 443 между несколькими протоколами через встроенный SNI-роутер с поддержкой PROXY protocol v2.
  - Несколько протоколов REALITY могут маскироваться под один и тот же домен/SNI: нода разбирает ClientHello и направляет клиента именно в то подключение, чей ключ подошёл к Session ID, а неизвестных посетителей отправляет на сайт маскировки.
  - В панели добавлены переключатели «Общий порт 443 (SNI-роутер)» для ноды и «Через общий 443» для протоколов; клиенты в подписках автоматически получают порт 443.
- **Готовые шаблоны маршрутизации**:
  - В раздел «Настройки → Маршрутизация → YAML» добавлен каталог проверенных шаблонов:
    - **«privWL · только заблокированное»**: пускает через VPN только заблокированные и замедленные ресурсы и Telegram, остальной трафик идёт напрямую.
    - **«Davoyan · Россия напрямую»**: российские домены и подсети идут напрямую, международный трафик — через VPN.
  - Шторка каталога позволяет просматривать правила, переключать опции, копировать конфиг и загружать его прямо в редактор.
- **Инспектор устройств онлайн и сброс соединений**:
  - На страницу устройств пользователя добавлен инспектор активных сессий (`GET /api/v1/users/{id}/online`) с отображением онлайна по нодам, IP-адресам, версиям ОС, моделям и приложениям.
  - Добавлена функция сброса соединений (`POST /api/v1/users/{id}/reset-connections` и `POST /v1/slots/reset` на ноде): мягко закрывает активные сессии без отзыва ключей, заставляя клиентские приложения переподключиться.
- **Уведомления в топики Telegram-групп и Discord**:
  - Оповещения администратора теперь можно отправлять в супергруппы Telegram с темами/форумами (`group_chat_id` и `group_thread_id`).
  - Добавлена доставка алертов через Discord Webhooks с безопасным хранением URL, Markdown-форматированием и тестовой отправкой.
- **Авторизация администратора и OAuth**:
  - **Прямая маршрутизация GitHub OAuth**: запросы `/api/v1/auth/github/callback` и `/start` маршрутизируются напрямую без раскрытия секретного пути админки с сохранением изоляции доменов подписок и SNI. Точный `redirect_uri` сохраняется в OAuth-состоянии (RFC 9207 `iss`).
  - **Вход через Telegram и GitHub OAuth**: вход по QR-коду / ссылке в официальном боте или через GitHub OAuth 2.0.
  - **Уведомления о входе (Login Alerts)**: мгновенные сообщения о каждом входе с IP, User-Agent, временем и кнопкой мгновенного завершения сессии (`tgkill`).
  - **Быстрая привязка аккаунтов**: кнопки привязки Telegram и GitHub в один клик в настройках безопасности.
  - **Отображение способа входа**: бейджи метода авторизации в списке активных сессий.
  - **Организации GitHub**: настройка `allowed_orgs` для доступа всех участников выбранных организаций.
- **Каскад нод и редизайн редактора правил**:
  - Правила каскада нод позволяют направлять часть трафика через другие ноды до срабатывания основного выхода протокола.
  - Полная поддержка списков RULE-SET (`RULE-SET,<список>` и `RULE-SET,<список>,no-resolve`) со ссылками на встроенные сервисы, списки маршрутизации и HTTPS-ссылки.
  - Полноценный JSON-редактор CodeMirror с подсветкой, номерами строк, чипами и кнопкой форматирования.
  - Поддержка вставки обычных списков mihomo/YAML прямо в редактор каскада.
  - Атомарное обновление всего набора правил ноды (`PUT /api/v1/nodes/{id}/cascade/rules`).
- **Управление IPv6 и диагностика**:
  - Индивидуальный переключатель IPv6 для каждой ноды (`hikari node set <id> -ipv6=false`): отключает AAAA-запросы и блокирует прямой IPv6-трафик, исключая таймауты на серверах без IPv6.
  - Переключатель IPv6 в профилях подписок («Настройки → Маршрутизация → Тонкая настройка»).
  - Диагностика IPv6 без зависимости от DNS в проверке нод и серверов.
- **Домены, сертификаты и инфраструктура**:
  - **Отдельный домен для SNI (`sni_domain`)**: разделение панели, подписок и маскировки трафика по трём независимым доменам.
  - **Поддержка Cloudflare Proxied**: полная совместимость с проксированием Cloudflare на всех доменах с извлечением реального IP из `CF-Connecting-IP`.
  - **Бесшовная смена и удаление домена панели**: подтверждение смены, обратный отсчёт и сохранение старого сертификата во время выпуска нового в ACME.
  - **Ядро и окружение**: ядро Mihomo обновлено до 1.19.34, исправлена сборка Docker на Node 25.

## 0.5.1.4-rc.17
### en
- **Shared port 443 for REALITY and TLS protocols**:
  - Nodes can route supported TCP protocols by TLS SNI through a shared port 443.
  - Multiple REALITY protocols can share one name and be distinguished by their keys.
  - Added panel controls for the node router and per-protocol “Through shared 443” mode.
### ru
- **Общий порт 443 для REALITY и TLS-протоколов**:
  - Ноды могут направлять поддерживаемые TCP-протоколы по SNI через общий порт 443.
  - Несколько протоколов REALITY могут использовать одно имя и различаться по ключам.
  - В панель добавлены настройки роутера ноды и режима «Через общий 443» для протоколов.

## 0.5.1.4-rc.16
### en
- **GitHub OAuth Direct Callback Routing**:
  - Fixed 404 Not Found error during GitHub OAuth redirect authorization. Requests to `/api/v1/auth/github/callback` and `/api/v1/auth/github/start` are now routed directly to the admin handler on the panel domain without requiring the secret admin path prefix, allowing standard OAuth redirect URLs to work without exposing the panel's secret path.
  - Preserved domain isolation: direct GitHub OAuth routes are blocked on `sub_domain` and `sni_domain`.
  - Persisted the exact `redirect_uri` in OAuth state so the GitHub code-to-token exchange strictly matches the callback URL passed during authorization.
  - Added `Host` header fallback for automatic callback URL resolution and supported RFC 9207 `iss` parameter.
### ru
- **Прямая маршрутизация колбэка GitHub OAuth**:
  - Исправлена ошибка 404 Not Found при возврате после авторизации в GitHub. Запросы к `/api/v1/auth/github/callback` и `/api/v1/auth/github/start` теперь маршрутизируются напрямую к панели без необходимости указывать секретный префикс пути админки, что позволяет настраивать стандартный Redirect URL в приложении GitHub без раскрытия секретного адреса панели.
  - Сохранена изоляция доменов: прямые маршруты GitHub OAuth заблокированы на `sub_domain` и `sni_domain`.
  - Точный `redirect_uri` сохраняется в OAuth-состоянии для гарантированного совпадения callback URL при обмене авторизационного кода на токен в GitHub API.
  - Добавлен fallback на заголовок `Host` при автоматическом определении callback URL и поддержка параметра `iss` по стандарту RFC 9207.

## 0.5.1.4-rc.15
### en
- **Security Login Alerts**:
  - The Telegram bot sends instant notifications to infrastructure and admin chats upon every successful sign-in (Password+2FA, Telegram, GitHub) with the authentication method, identity, client IP, device User-Agent, and timestamp.
  - Alerts include an interactive inline button «🚨 Terminate this session» (`tgkill:<session_id_hash>`) allowing instant one-click revocation of compromised sessions directly from Telegram.
- **One-click Account Binding (One-click Bind)**:
  - Added a «Link my Telegram» modal in Security Settings with a QR code and deep-link bot launcher that automatically binds the admin's Telegram account and adds it to the allowed list upon opening the bot.
  - Added a «Connect my GitHub» action in Security Settings that launches an OAuth flow and automatically registers the authenticated GitHub account in the allowed users list.
- **Session Method & Identity Tracking**:
  - The Active Sessions card in `Settings → Security` now displays badges and icons indicating how each session was authenticated (Password, Telegram `@username`, or GitHub `@login`).
  - Added database migration storing authentication method and identity for each session.
- **GitHub Organizations & Teams Support**:
  - Added `allowed_orgs` setting allowing members of specified GitHub organizations or teams to authenticate to the panel without having to manually list every individual GitHub username.
### ru
- **Уведомления о входе в панель в Telegram (Security Login Alerts)**:
  - При каждом успешном входе администратора в панель (по паролю, через Telegram или GitHub) бот отправляет мгновенное уведомление в чат администратора инфраструктуры и администраторам панели с указанием метода входа, логина, IP-адреса, устройства (User-Agent) и времени.
  - Сообщение содержит интерактивную inline-кнопку «🚨 Завершить эту сессию», позволяющую в один клик сбросить скомпрометированную сессию прямо из Telegram.
- **Быстрая привязка аккаунтов в настройках (One-click Bind)**:
  - Добавлена кнопка «Привязать мой Telegram» в настройках безопасности: открывает диалог с QR-кодом и ссылкой на бота, при переходе по которой Telegram-аккаунт администратора автоматически связывается с панелью и добавляется в список разрешённых.
  - Добавлена кнопка «Подключить мой GitHub»: запускает OAuth-авторизацию и автоматически добавляет GitHub-аккаунт администратора в список разрешённых.
- **Отображение способа входа в списке активных сессий**:
  - В карточке «Активные сессии» («Настройки → Безопасность») теперь отображаются иконка и бейдж способа авторизации каждой сессии (Пароль, Telegram с юзернеймом/ID, GitHub с логином).
  - Добавлена миграция базы данных для сохранения метода и идентификатора авторизации для каждой сессии.
- **Поддержка организаций GitHub (GitHub Organizations / Teams)**:
  - Добавлена настройка `allowed_orgs`: позволяет указать организации GitHub через запятую. Все участники указанных организаций получают доступ к панели без необходимости вручную прописывать логин каждого администратора.

## 0.5.1.4-rc.14
### en
- **Telegram & GitHub OAuth panel sign-in**: The admin panel now supports signing in using Telegram and GitHub OAuth alongside passwords and TOTP.
  - **Telegram**: Supports interactive confirmation via the official panel Telegram bot (scanning a QR code or opening the bot link with `/start auth_<token>`, with inline approval buttons displaying the requesting IP, device, and timestamp), as well as Telegram Login Widget verification.
  - **GitHub OAuth**: Supports standard OAuth 2.0 redirect flow with CSRF state protection, code-to-token exchange, and validation against a list of allowed usernames.
  - **Security Settings**: Added configuration cards for Telegram and GitHub sign-in to `Settings → Security`, allowing administrators to toggle each method, set allowed Telegram IDs / usernames, configure GitHub OAuth credentials, and copy the required authorization callback URL.
### ru
- **Вход в панель через Telegram и GitHub OAuth**: В панели управления добавлена поддержка авторизации администратора через Telegram и GitHub OAuth наряду со стандартным паролем и 2FA.
  - **Telegram**: Поддерживается подтверждение входа через официального Telegram-бота панели (сканирование QR-кода или переход по ссылке `/start auth_<token>` с интерактивными кнопками подтверждения и отображением IP, устройства и времени запроса), а также проверка данных Telegram Login Widget.
  - **GitHub OAuth**: Реализована авторизация через GitHub OAuth 2.0 с защитой CSRF-состояния, обменом кода на токен и проверкой логина пользователя по списку разрешённых аккаунтов.
  - **Настройки безопасности**: В раздел «Настройки → Безопасность» добавлены карточки управления входом через Telegram и GitHub для включения каждого способа, настройки разрешённых ID и юзернеймов, параметров OAuth-приложения GitHub и быстрого копирования callback URL.

## 0.5.1.4-rc.13
### en
- **IPv6 in client subscription profiles**: Added an IPv6 toggle to subscription routing settings (`Settings → Routing → Fine-tuning`). By default, client profiles keep IPv6 disabled to avoid connection stalls and timeouts on networks or VPS lacking working IPv6 routes. When enabled, Clash and sing-box client configurations receive IPv6 routing and DNS resolution (`ipv6: true`, sing-box `strategy: "prefer_ipv4"` and ULA IPv6 address `fd00::1/126` for TUN inbounds).
- **Security vulnerabilities resolved**: Resolved security vulnerabilities in frontend dependencies reported by `pnpm audit` (patched `seroval` transitive dependency).
### ru
- **IPv6 в профилях клиентских подписок**: В настройки маршрутизации подписок («Настройки → Маршрутизация → Тонкая настройка») добавлен переключатель IPv6. По умолчанию в профилях клиентов IPv6 отключён для исключения задержек и таймаутов на хостах или у провайдеров без рабочего IPv6. При включении опции конфигурации Clash и sing-box получают поддержку маршрутизации и разрешения DNS по IPv6 (`ipv6: true`, в sing-box `strategy: "prefer_ipv4"` и IPv6 ULA-адрес `fd00::1/126` в интерфейсе TUN).
- **Устранение уязвимостей зависимостей**: Обновлены зависимости фронтенда для устранения уязвимостей безопасности из отчёта `pnpm audit` (пропатчена транзитивная уязвимость `seroval`).

## 0.5.1.4-rc.12
### en
- **IPv6 diagnostics and recommendations**: The node diagnostics and server check (`hikari node check` and Diagnostics drawer) now test IPv6 connectivity using fixed targets without DNS. If a node has IPv6 enabled but the server host lacks working IPv6 connectivity or routes, the check displays a warning and provides a direct quick-action button to open node settings and disable IPv6, preventing client timeout issues. When IPv6 is disabled for a node, the check line is cleanly marked as skipped (`Disabled in node settings`).
### ru
- **Диагностика IPv6 и рекомендации**: В диагностику нод и проверку сервера («Проверить ноду», «Проверить сервер») добавлена проверка связности по IPv6 с прямым опросом адресов без необходимости DNS. Если для ноды включён IPv6, но на хосте нет рабочей связности или маршрутов, проверка выводит предупреждение и кнопку быстрого перехода в настройки ноды для отключения IPv6, предотвращая таймауты у клиентов. Если IPv6 отключён в настройках ноды, пункт проверки отображается как пропущенный («Отключён в настройках ноды»).

## 0.5.1.4-rc.11
### en
- **IPv6 toggle per node**: Nodes can now have IPv6 connectivity and resolution toggled on or off individually from the admin panel (Edit Node drawer) or CLI (`hikari node set <id> -ipv6=false`). When IPv6 is disabled on a node, Mihomo stops resolving AAAA records (`resolver.DisableIPv6 = true`, DNS config `ipv6: false`) and blocks all direct outbound IPv6 traffic (`IP-CIDR6,::/0,REJECT,no-resolve`), preventing connection timeouts and stalls on VPS hosts with broken or missing IPv6 routes. Nodes with IPv6 disabled show an indicator badge in the node list.
### ru
- **Переключатель IPv6 для нод**: Для каждой ноды теперь можно включить или выключить поддержку IPv6 индивидуально в панели управления (шторка редактирования ноды) или через CLI (`hikari node set <id> -ipv6=false`). При отключении IPv6 на ноде движок Mihomo отключает AAAA-запросы (`resolver.DisableIPv6 = true`, DNS-конфиг `ipv6: false`) и блокирует весь прямой исходящий трафик по IPv6 (`IP-CIDR6,::/0,REJECT,no-resolve`), предотвращая таймауты и зависания соединений на серверах без рабочей маршрутизации IPv6. В карточке ноды с выключенным IPv6 отображается соответствующая плашка.

## 0.5.1.4-rc.10
### en
- **RULE-SET support in cascade rules**: Cascade rules now fully support RULE-SET matches (`RULE-SET,<name>` and `RULE-SET,<name>,no-resolve`), referencing built-in service lists (such as `mikan-ai`, `mikan-blocked`, etc.), custom route lists, or direct HTTPS URLs, with automated rule provider generation on nodes and quick-reference chips in the editor.
- **CodeMirror JSON editor and redesign for node cascade rules**: Settings → Routing → Node cascade now features a full-featured CodeMirror JSON editor with syntax highlighting, line numbers, automatic formatting, sample insertion, rule count indicators, and interactive clickable chips for exit node, inbound, and rule set IDs.
- **Fixed navigation after visiting cascade settings**: Resolved a React hook order violation in the routing view switcher that broke page transitions and tab navigation after opening the cascade routing panel.
- **Direct cascade rules link**: The node cascade drawer now includes a direct button leading into Settings → Routing → Node cascade.
### ru
- **Поддержка списков RULE-SET в правилах каскада**: В правилах каскада нод теперь полностью поддерживаются правила RULE-SET (`RULE-SET,<список>` и `RULE-SET,<список>,no-resolve`) со ссылками на встроенные сервисы (например, `mikan-ai`, `mikan-blocked` и др.), собственные списки маршрутизации и прямые HTTPS-ссылки, с автогенерацией провайдеров правил на нодах и быстрыми чипами в редакторе.
- **JSON-редактор CodeMirror и редизайн правил каскада нод**: В «Настройки → Маршрутизация → Каскад нод» добавлен полноценный редактор CodeMirror с подсветкой синтаксиса JSON, номерами строк, кнопкой форматирования, вставкой примера, счётчиком правил и интерактивными кликабельными чипами с ID нод выхода, протоколов и списков правил.
- **Исправлен переход между страницами после открытия настроек каскада**: Устранено нарушение порядка вызова React-хуков в переключателе видов маршрутизации, из-за которого ломалась навигация и переходы между вкладками после захода в каскад.
- **Прямой переход к правилам каскада**: В шторку каскада ноды добавлена кнопка быстрого перехода в «Настройки → Маршрутизация → Каскад нод».

## 0.5.1.4-rc.9
### en
- **Paste a mihomo rule list into the cascade editor**: Settings → Routing → Node cascade now also accepts a plain mihomo/YAML list (`- DOMAIN-SUFFIX,youtube.com`, `DOMAIN-KEYWORD,…`, `IP-CIDR,…`, `IP-CIDR6,…`, `payload:` and #comments are handled) next to the JSON array. Every line becomes a rule with the exit picked in "Exit for rule lists". The bulk replace endpoint accepts up to 1000 rules now.
### ru
- **Вставка списка mihomo в редактор каскада**: «Настройки → Маршрутизация → Каскад нод» принимает теперь не только JSON-массив, но и обычный список mihomo/YAML (`- DOMAIN-SUFFIX,youtube.com`, `DOMAIN-KEYWORD,…`, `IP-CIDR,…`, `IP-CIDR6,…`; `payload:` и #комментарии обрабатываются). Каждая строка становится правилом с нодой из «Выход для правил списком». Эндпоинт замены списка принимает до 1000 правил.

## 0.5.1.4-rc.8
### en
- **mihomo core 1.19.34**: The nodes' core is updated from 1.19.32 to 1.19.34 (with its bumped sing, sing-tun, utls, wireguard and other companions).
- **Docker build on Node 25**: Node 25 no longer bundles corepack, so `RUN corepack enable` failed with exit 127; the web stage now installs pnpm 11.20.0 (the web package's `packageManager`) directly.
### ru
- **Ядро mihomo 1.19.34**: Ядро нод обновлено с 1.19.32 до 1.19.34 (вместе с подтянутыми sing, sing-tun, utls, wireguard и прочими зависимостями).
- **Сборка Docker на Node 25**: В Node 25 больше нет встроенного corepack, поэтому `RUN corepack enable` падал с exit 127; web-стадия теперь ставит pnpm 11.20.0 (версия из `packageManager` веб-пакета) напрямую.

## 0.5.1.4-rc.7
### en
- **Cascade rules as JSON**: Settings → Routing → Node cascade is now a JSON editor: the whole rule set of a node is one array (`match`, optional `inbound_id`, `exit_node_id`), its order is the rule order. Saving is atomic — one invalid rule rejects the whole list and keeps the previous rules. New API: `PUT /api/v1/nodes/{id}/cascade/rules` replaces the node's rules in one transaction. The single-rule POST/PATCH/DELETE and the order endpoint remain.
### ru
- **Правила каскада в JSON**: «Настройки → Маршрутизация → Каскад нод» теперь — JSON-редактор: весь набор правил ноды — один массив (`match`, необязательный `inbound_id`, `exit_node_id`), его порядок — порядок правил. Сохранение атомарно: одно невалидное правило отклоняет весь список, прежние правила остаются. Новое API: `PUT /api/v1/nodes/{id}/cascade/rules` заменяет правила ноды одной транзакцией. Поштучные POST/PATCH/DELETE и эндпоинт порядка сохранены.

## 0.5.1.4-rc.6
### en
- **Cascade rules moved to Routing**: The per-node cascade rules panel (added in rc.5) is now the third view of Settings → Routing — "Node cascade" (`/settings?tab=routing&part=cascade`) — with a node picker, instead of a block in the node's Cascade drawer. The drawer keeps the exits and relay overview and links to the new place.
### ru
- **Правила каскада переехали в «Маршрутизацию»**: Панель правил каскада на ноде (добавленная в rc.5) стала третьим видом раздела «Настройки → Маршрутизация» — «Каскад нод» (`/settings?tab=routing&part=cascade`) с выбором ноды, вместо блока в drawer'е «Каскад» ноды. В drawer'е остались обзор выходов и ретрансляции со ссылкой на новое место.

## 0.5.1.4-rc.5
### en
- **Cascade rules per node**: In Settings → Routing → Node cascade, rules now route part of a node's traffic to another node — `DOMAIN-SUFFIX,youtube.com → Node 1` — before the whole-protocol exit applies. The first matching rule wins; rules can be scoped to one protocol or apply to any listener. On the node they become mihomo rules (`AND,((IN-NAME,…),(…)),NODE-<id>`) ahead of the catch-all `IN-NAME` exits. New API: `GET/POST /api/v1/nodes/{id}/cascade/rules`, `PATCH/DELETE …/rules/{rule_id}`, `PUT …/rules/order`.
### ru
- **Правила каскада на ноде**: В «Настройки → Маршрутизация → Каскад нод» теперь можно задать правила ноды, по которым часть трафика уходит через другую ноду — например `DOMAIN-SUFFIX,youtube.com → Нода 1` — раньше, чем сработает выход целого протокола. Выигрывает первое подходящее правило; правило можно ограничить одним протоколом или распространить на любой слушатель. На ноде правила становятся правилами mihomo (`AND,((IN-NAME,…),(…)),NODE-<id>`) перед catch-all `IN-NAME`. Новое API: `GET/POST /api/v1/nodes/{id}/cascade/rules`, `PATCH/DELETE …/rules/{rule_id}`, `PUT …/rules/order`.

## 0.5.1.4-rc.4
### en
- **Fixes for SNI domain & CLI `hikari sni`**: Fixed admin panel 404 lockout when SNI domain matches the panel domain, preserved direct node connection address in client configs so Cloudflare Proxied SNI domains don't break VPN protocols, added `hikari sni [DOMAIN] [--clear] [-f/--force]` to CLI, and cleanly omitted redundant `:443` in HTTPS subscription links.
### ru
- **Исправления домена SNI и команда `hikari sni`**: Устранена блокировка 404 веб-панели при совпадении домена SNI с доменом панели, адрес ноды для подключений клиентов сохраняется прямым (домены SNI за Cloudflare больше не обрывают VPN-протоколы), добавлена консольная команда `hikari sni [DOMAIN] [--clear] [-f/--force]` для управления и сброса домена SNI, и убран лишний `:443` в стандартных HTTPS-ссылках подписки.

## 0.5.1.4-rc.3
### en
- **Full support for changing the panel domain**: Seamless domain changes and domain removal (switching back to IP) from both the web panel and the command line (`hikari domain [DOMAIN] [--clear]` / `admin domain`). When changing the domain in Settings, an interactive confirmation dialog prevents accidental lockouts, the new admin URL is displayed with a copy action, and an automatic countdown redirects the browser. In ACME management, previous valid certificates remain actively served during the transition until the new certificate is obtained, preventing abrupt self-signed TLS errors.
### ru
- **Полноценная поддержка смены домена панели**: Бесшовная смена и удаление домена (возврат на работу по IP) как через веб-панель управления, так и через консоль сервера (`hikari domain [DOMAIN] [--clear]` / `admin domain`). При смене домена в настройках панель запрашивает подтверждение для защиты от случайной блокировки, показывает новую ссылку на админку с кнопкой копирования и таймером автоматического перехода. В ACME старый валидный сертификат продолжает отдаваться во время выпуска нового, устраняя обрыв соединений и предупреждения о самоподписанном сертификате.

## 0.5.1.4-rc.2
### en
- **Cloudflare Proxied support for all domains**: Added full support for Cloudflare Proxied (orange cloud) across panel domain, subscription domain, SNI domain, and node domains. DNS checks accept Cloudflare Anycast networks, requests coming from Cloudflare automatically trust and extract the real client IP from `CF-Connecting-IP`, Cloudflare Origin CA certificates are natively recognized as trusted, and cert checks display clean verification status without demanding grey cloud mode.
### ru
- **Поддержка Cloudflare Proxied для всех доменов**: Включена полная поддержка проксирования Cloudflare (оранжевое облако) для домена панели, домена подписки, SNI-домена и доменов нод. DNS-проверки теперь принимают Anycast-сети Cloudflare, входящие запросы через Cloudflare автоматически извлекают реальный IP клиента из `CF-Connecting-IP`, сертификаты Cloudflare Origin CA нативно признаются доверенными, а диагностика сертификатов подтверждает корректную работу без требования отключать прокси.

## 0.5.1.4-rc.1
### en
- **Dedicated domain and certificate management for SNI (`sni_domain`)**: Ability to separate panel, subscriptions, and traffic across three distinct domains (panel, subscription, and SNI). The SNI domain is used for REALITY camouflage and node TLS protocols while completely isolating admin access and subscriptions.
### ru
- **Отдельный домен и сертификат для SNI (`sni_domain`)**: Возможность разместить проект на трех независимых доменах: панель управления, подписка и SNI (маскировка REALITY, TLS-протоколы и подключения клиентов). Домен SNI изолирован от панели управления и подписок.

## 0.5.1.3
### en
- **Full Docker secrets & `config.json` transition**: Sensitive data (PostgreSQL database password, node join token) is fully decoupled from environment variables. Secrets are kept in `/opt/mikan/secrets/` with strict permissions (`0700` directory, `0600` files) and mounted into containers via native Docker Compose `secrets`. Non-sensitive configuration is stored in `/opt/mikan/config.json`. Existing installations with `.env` are automatically migrated on startup.
- **DNS at the exit on nodes (Exit DNS)**: Nodes sniff visited website domains directly from TLS/HTTP/QUIC handshakes instead of relying on client-resolved IPs, solving geo-detection issues for Xray-based clients (Happ, v2RayTun, v2rayNG). Outbound resolver presets (node's host resolver, Cloudflare, Google, Quad9, or custom list) are dynamically applied on Apply. Configured in panel under Settings → Routing → DNS at the exit (`exit_dns`), enabled by default.
- **Reachability check from Russia via Globalping**: Direct reachability probes from home/mobile providers and data centers across Russia with European control probes and clear verdicts. Replaces check-host.net in panel.
- **Extra device purchase**: Subscription owners can buy additional device slots directly in the Telegram bot and Mini App.
- **Dedicated certificate management for subscription domain**: Dedicated certificate lifecycle and custom certificate drawer for `sub_domain`.
- **Telegram Admin bot**: Direct management of clients, plans, and nodes via `/admin`.
### ru
- **Безопасное хранение секретов и отказ от `.env`**: Пароль базы данных и токен подключения ноды полностью отвязаны от переменных окружения и файла `.env`. Секреты сохраняются в `/opt/mikan/secrets/` со строгими правами (`0700` для директории, `0600` для файлов) и монтируются в контейнеры через нативные секреты Docker Compose (`secrets:`). Несекретные настройки перенесены в `/opt/mikan/config.json`. Существующие серверы с `.env` автоматически мигрируются при первом запуске.
- **DNS на выходе на нодах (Exit DNS)**: Ноды определяют домен посещаемого сайта непосредственно из рукопожатий соединений (TLS, HTTP, QUIC на портах 443, 8443, 80, 8080–8880) вместо подключения по IP, отрезолвленному клиентом, что решает проблему ложного гео-определения в приложениях на Xray (Happ, v2RayTun, v2rayNG). Поддерживаются DoH-пресеты (DNS ноды, Cloudflare, Google, Quad9 или свой список DNS). Настройка в панели: «Настройки → Маршрутизация → DNS на выходе» (`exit_dns`), включена по умолчанию.
- **Проверка доступности из России через Globalping**: Проверка доступности портов ноды из мобильных и домашних сетей РФ и дата-центров с контролем из Европы.
- **Докупка устройств в боте и Mini App**: Покупка дополнительных слотов устройств без продления тарифа в Telegram-боте и Mini App.
- **Управление сертификатом для домена подписки**: Отдельный изолированный жизненный цикл сертификата для `sub_domain`.
- **Админ-бот в Telegram**: Управление клиентами, тарифами и мониторинг нод через команду `/admin`.

## 0.5.1.2-rc.11
### en
- **Full Docker secrets & `config.json` transition polish**:
  - Automatically migrate legacy `.env` to `config.json` and `secrets/` whenever `Install::load()` is called by any command.
  - Enforce atomic order: write secrets (`0700` dir, `0600` files) and `config.json` to disk *before* writing or updating `compose.yaml`.
  - Pass all configuration and secret variables directly into `docker compose` process environment, cleanly eliminating unset variable warnings on old templates.
  - Pass `MIKAN_DATABASE_URL` explicitly into `docker compose run panel database` and `admin` to ensure pre-update backups on older container images succeed.
  - Updated all diagnostic messages, ACME guide texts, and error messages to reference `/opt/mikan/config.json`.
### ru
- **Полная доработка перехода с `.env` на Docker secrets и `config.json`**:
  - Автоматическая миграция со старого `.env` на `config.json` и `secrets/` при вызове любых команд `hikari` (`Install::load`).
  - Строгий порядок создания: секреты (директория `0700`, файлы `0600`) и `config.json` гарантированно записываются на диск *до* создания или обновления `compose.yaml`.
  - Переменные конфигурации и секретов передаются напрямую в процесс `docker compose`, устраняя предупреждения о незаданных переменных в старых `compose.yaml`.
  - `MIKAN_DATABASE_URL` явно передаётся в `docker compose run panel database` и `admin`, гарантируя успешное создание бэкапа базы данных перед обновлением на контейнерах со старым образом.
  - Все диагностические сообщения, подсказки ACME и ошибки приведены в соответствие с `/opt/mikan/config.json`.

## 0.5.1.2-rc.10
### en
- **DNS at the exit on nodes (Exit DNS)**: Nodes can now sniff the visited website domain name directly from connection handshakes (TLS, HTTP, QUIC on ports 443, 8443, 80, 8080–8880) instead of relying on the IP address resolved by the client device. This resolves issues where clients using Xray-based cores (Happ, v2RayTun, v2rayNG) resolve DNS locally and sites incorrectly detect the user's origin country. Includes configurable outbound resolver presets (node's host resolver, Cloudflare, Google, Quad9, or custom list) dynamically applied at runtime on Apply. Configured in panel under Settings → Routing → DNS at the exit (`exit_dns`), enabled by default.
- **Reachability check from Russia via Globalping**: Replaced check-host.net with Globalping TCP ping from home/mobile networks and data centres in Russia with European control probes and clear verdicts (ok, partial, blocked, down). "Check from Russia" on node cards now uses Globalping. Added `POST /api/v1/system/reach` endpoint for checking reachability of any server before purchase or setup.
- **Release key fingerprint**: Added `release.KeyFingerprint()` to reliably identify the trusted release signing key build (`97461f519cdfc3a5` for Hikari).
- **Auto-migration of compose.yaml to Docker secrets**: When running any Hikari CLI command, `compose.yaml` is automatically updated to the new secrets schema, preventing Docker Compose unset variable warnings.
### ru
- **DNS на выходе на нодах (Exit DNS)**: Ноды теперь могут определять домен посещаемого сайта непосредственно из соединения (TLS, HTTP, QUIC на портах 443, 8443, 80, 8080–8880) вместо подключения по IP, который клиентское приложение отрезолвило локально на устройстве. Это решает проблему, когда приложения на базе ядра Xray (Happ, v2RayTun, v2rayNG) резолвят сайт локально, и сайт ошибочно определяет страну пользователя. Поддерживается настраиваемый резолвер (DNS ноды, DoH-пресеты Cloudflare, Google, Quad9 или свой список DNS). Настройка в панели: «Настройки → Маршрутизация → DNS на выходе» (`exit_dns`), включена по умолчанию для всех нод.
- **Проверка доступности из России через Globalping**: Сервис проверки портов ноды из России переведён с check-host.net на Globalping: TCP-пинг из домашних и мобильных сетей РФ и дата-центров с контролем из Европы и наглядным вердиктом (доступен, частичная блокировка, заблокирован, не отвечает). Доступность ноды из России («Проверить из России») теперь работает на Globalping. Добавлен эндпоинт `POST /api/v1/system/reach` для проверки портов любого сервера.
- **Отпечаток ключа релизов**: Добавлен отпечаток доверенного ключа подписи релизов `release.KeyFingerprint()` на основе SHA-256 (`97461f519cdfc3a5` для Hikari).
- **Автоматическая синхронизация compose.yaml**: При вызове любых команд `hikari` конфигурация `compose.yaml` на сервере автоматически обновляется до актуальной схемы с Docker secrets (устраняя предупреждения Docker Compose о незаданных переменных из `.env`).

## 0.5.1.2-rc.9
### en
- **Secure secrets handling & `.env` removal**. Host-level and container-level secrets (database password, node join token) are now fully decoupled from environment variables. Sensitive data is stored in `/opt/mikan/secrets/` with strict permissions (`0700` directory, `0600` files) and mounted into containers via native Docker Compose `secrets`, preventing secrets from leaking via `docker inspect` or `/proc/<pid>/environ`. Non-sensitive configuration is stored in `/opt/mikan/config.json`. Existing installations with `.env` are automatically migrated on startup.
- **Improved extra device purchase**: In Telegram bot, subscribers can now select their preferred payment provider (Stars or any configured card/crypto adapter) via payment selection menu instead of hardcoding the first provider, with accurate post-purchase and refund notifications. In Mini App, purchasing extra devices now correctly initiates payment, supports all active payment adapters, and displays even when no traffic packages or tariffs are sold. The admin panel (Payments → Sales rules) now provides input fields for setting the device price in Stars and rubles.
### ru
- **Безопасное хранение секретов и отказ от `.env`**. Пароль базы данных и токен подключения ноды полностью отвязаны от переменных окружения как на хосте, так и внутри контейнеров. Конфиденциальные данные хранятся в `/opt/mikan/secrets/` со строгими правами (`0700` для директории, `0600` для файлов) и монтируются в контейнеры через стандартные секреты Docker Compose (`secrets:`), предотвращая утечку через `docker inspect` и окружение процессов `/proc/<pid>/environ`. Несекретные настройки перенесены в `/opt/mikan/config.json`. Существующие серверы с `.env` автоматически мигрируются при первом запуске.
- **Доработка докупки устройств**: В Telegram-боте подписчики теперь могут выбирать способ оплаты (Stars или любой настроенный адаптер карт/криптовалюты) через меню выбора провайдера, а также получать корректные уведомления об успешной оплате и возврате. В Mini App покупка устройства теперь корректно инициирует оплату, поддерживает все активные адаптеры и отображается даже при отсутствии в продаже пакетов трафика и тарифов. В панели управления («Оплата → Правила продажи») добавлены поля ввода цены устройства в Stars и рублях.

## 0.5.1.2-rc.8
### en
- **Buy extra device place in bot and Mini App**. A subscription owner can now purchase one additional device slot (+1 device) without renewing the plan. The admin sets the price in Telegram Stars and/or rubles (Payments → Sales rules → Device price). The button appears in the bot's "Devices" screen and in the Mini App's shop when the user has a device limit. Payment applies atomically: `device_limit` increases by 1, term and traffic stay unchanged.
### ru
- **Докупка устройства в боте и Mini App**. Владелец подписки может купить одно дополнительное устройство (+1 устройство) без продления тарифа. Админ задаёт цену в Telegram Stars и/или рублях («Оплата → Правила продажи → Цена устройства»). Кнопка появляется в разделе бота «Устройства» и в магазине Mini App, когда у пользователя есть лимит устройств. Оплата применяется атомарно: `device_limit` увеличивается на 1, срок и трафик не меняются.

## 0.5.1.2-rc.7
### en
- **Auto choice group in Happ, v2RayTun and Xray apps**. Subscriptions for Xray-family applications (`Happ`, `v2RayTun`, `INCY`, `v2rayNG`, `v2rayN`, etc.) now include an auto choice group with its own name (`sub_group_auto`, default "Авто" / "Auto"), matching Clash and Sing-box behavior: the client automatically tests latency and keeps the fastest working server.
### ru
- **Автовыбор в Happ, v2RayTun и приложениях на Xray**. В подписки для приложений семейства Xray (`Happ`, `v2RayTun`, `INCY`, `v2rayNG`, `v2rayN` и др.) теперь добавляется группа автовыбора со своим названием (`sub_group_auto`, по умолчанию «Авто» / «Auto»), аналогично Clash- и Sing-box-приложениям: приложение само держит самый быстрый рабочий сервер по минимальному пингу.

## 0.5.1.2-rc.6
### en
- **Dedicated certificate management for subscription domain** (Settings → Subscription → Subscription certificate). Isolated certificate lifecycle solely for the subscription domain (`sub_domain`), separate from the panel domain. Supports on-demand ACME issuance and retry ("Get now" / "Retry"), SNI-based certificate serving, custom certificate upload and replacement (`fullchain.pem` / `privkey.pem`) via drawer, and seamless reset to automatic certificate.
### ru
- **Единоличное управление сертификатом для домена подписки** («Настройки → Подписка → Сертификат для подписки»). Полностью изолированный жизненный цикл сертификата исключительно для домена ссылок подписки (`sub_domain`), отдельно от домена панели. Поддерживается ручной выпуск и повтор заказа ACME («Получить сейчас» / «Повторить»), выдача нужного сертификата по SNI, загрузка и замена своего сертификата (`fullchain.pem` / `privkey.pem`) через шторку и сброс обратно на автоматический.

## 0.5.1.2-rc.5
### en
- **Telegram Admin Bot** (`/admin`). Full administrative control directly from Telegram without logging into the web panel: dashboard overview (clients stats, online users in 24h, nodes online/offline status), clients management with search and pagination, quick client creation, user details, term extension (+30/+7 days), traffic reset, account enable/disable toggle, bound devices management with unbind action, subscription link delivery, and live node status monitoring (CPU, RAM, network speed, active connections, and versions).
### ru
- **Админ-бот в Telegram** (команда `/admin`). Управление панелью прямо из Telegram без необходимости входа в веб-интерфейс: дашборд статистики (клиенты, онлайн за 24ч, статус нод), список клиентов с пагинацией и поиском по имени/ID/токену, быстрое создание клиентов, детальная карточка клиента, продление срока (+30/+7 дней), сброс трафика, переключение активности (вкл/выкл), управление привязанными устройствами с возможностью отвязки, отправка ссылки на подписку в чат и мониторинг нод (CPU, память, скорость сети Rx/Tx, активные соединения, версия и ошибки).

## 0.5.1.2-rc.4
### en
- **Dedicated subscription domain** (Settings → Subscription → Subscription domain). A separate domain or subdomain (e.g. `sub.example.com`) specifically for subscription links and the subscription page. Subscription links stay intact if the admin panel moves to another domain or server. The secret admin panel is completely isolated and inaccessible on this domain (returns 404). ACME automatically obtains and renews a multi-domain certificate covering both the panel domain and the subscription domain.
### ru
- **Свой домен для подписки** («Настройки → Подписка → Домен подписки»). Отдельный домен или поддомен (например, `sub.example.com`) для ссылок подписки и страницы подключения. Ссылки клиентов больше не меняются при смене домена или переезде панели управления. Секретный путь панели на домене подписки полностью скрыт и недоступен (возвращается 404). Сертификат ACME автоматически заказывается и продлевается сразу на оба домена (основной и подписки).

## 0.5.1.2-rc.3
### en
- **Addon image validation updated**: official addons now validated against `ghcr.io/shelbyhell/` instead of `ghcr.io/getmikan/`.
### ru
- **Обновлена валидация образов аддонов**: официальные аддоны теперь проверяются на соответствие префиксу `ghcr.io/shelbyhell/` вместо `ghcr.io/getmikan/`.

## 0.5.1.2-rc.2
### en
- **Marketplace catalog URL changed**: Addons system now fetches the signed catalog from `ShelbyHell/hikari-marketplace` instead of `getmikan/marketplace`. Both the panel API and the host (`hikari addon`) use the new URL.
### ru
- **URL каталога маркетплейса изменен**: Система аддонов теперь загружает подписанный каталог из `ShelbyHell/hikari-marketplace` вместо `getmikan/marketplace`. И панель API, и хост (`hikari addon`) используют новый URL.

## 0.5.1.2-rc.1
### en
- **REALITY servers of an external subscription connect in mihomo clients.** A mihomo client dials REALITY through uTLS and breaks the connection without a fingerprint it knows, while Xray apps fall back to chrome on their own — so the feed's servers without `fp` (or with one mihomo cannot dial REALITY with, like `fp=none`) get the panel's default fingerprint, and a `short-id` the feed wrote as a number goes to clients as text, which older cores require.
### ru
- **Серверы REALITY из внешней подписки подключаются в mihomo-клиентах.** mihomo-клиент набирает REALITY через uTLS и без Known ему отпечатка рвёт соединение, а приложения на Xray сами отступают к chrome — поэтому серверам подписки без `fp` (или с таким, с которым mihomo REALITY не набирает, например `fp=none`) достаётся отпечаток по умолчанию панели, а `short-id`, записанный подпиской числом, уходит клиентам текстом, как требуют старые ядра.

## 0.5.1.1
### en
**The fork is now called Hikari.** The name, the image and the server command change; the panel, the data and the subscription links do not.
- The image is **`ghcr.io/shelbyhell/hikari`** and the releases live in [ShelbyHell/Hikari](https://github.com/ShelbyHell/Hikari). Servers set up with earlier versions keep updating: GitHub redirects the old addresses, and the panel's own update channel moves with the image.
- The server command is **`hikari`** (`hikari update`, `hikari status`, …). A server installed before the rename keeps working: the compose files, host scripts and the old command name still find their binaries inside the image through symlinks.
- **An unofficial fork, said plainly.** The notice sits at the top of the README, in the panel (Settings → System → About) and in every release description: Hikari is not affiliated with or supported by the mikan project — its author supports it, and the original mikan stays at [Miroshka000/mikan](https://github.com/Miroshka000/mikan).
- **mikan's art is gone**: the fork's own placeholder banner and mark stand in for the mandarin until the new design arrives; the screenshots go with it.
- What intentionally keeps the old name because live servers depend on it: the `/opt/mikan` directory, the `MIKAN_*` environment variables, the compose project and its Docker volumes, the `mikan:` keys and `mikan.client` fields of listener templates, the `mikan-addon.json` manifest and the `mikan_*` metrics.
- **The admin login can be changed** (Settings → Security → Change admin username). The current password confirms it, so a hijacked session cannot rename the admin and lock the owner out. The new login follows the same rule as at install (3–32 of a-z, 0-9, dots, dashes and underscores), a taken one is refused, and the change goes to the journal.
- **External subscriptions, per tariff** (Settings → System → External subscriptions). A feed someone else's panel serves (a mihomo profile or share links) is fetched by the panel and re-served under its own name: the feed's servers ride along in the subscriptions of the one tariff the admin attached them to, after the panel's own nodes, each feed in the group of its name. The panel refreshes every feed on its own (hourly by default, the minimum is 5 minutes), a feed that fails keeps its old servers, and the servers a feed held yesterday stay out the moment it drops them.
### ru
**Теперь форк называется Hikari.** Меняются название, образ и команда на сервере; панель, данные и ссылки подписок — нет.
- Образ — **`ghcr.io/shelbyhell/hikari`**, релизы — в [ShelbyHell/Hikari](https://github.com/ShelbyHell/Hikari). Серверы, поставленные ранними версиями, продолжают обновляться: GitHub перенаправляет старые адреса, а канал обновлений панели переезжает вместе с образом.
- Команда на сервере — **`hikari`** (`hikari update`, `hikari status`, …). Сервер, установленный до переименования, продолжает работать: compose-файлы, host-скрипты и старое имя команды по-прежнему находят свои бинарники внутри образа.
- **Неофициальный форк — сказано прямо.** Пометка стоит в начале README, в самой панели («Настройки → Система → О программе») и в описании каждого релиза: Hikari не связан с проектом mikan и не поддерживается им — поддержка у автора форка, а сам mikan остаётся в [Miroshka000/mikan](https://github.com/Miroshka000/mikan).
- **Графика mikan убрана**: до нового дизайна её место занимают собственные баннер и знак форка, скриншоты удалены вместе с ней.
- Что намеренно осталось под старым именем, потому что от него зависят живые серверы: каталог `/opt/mikan`, переменные окружения `MIKAN_*`, compose-проект и его тома Docker, ключи `mikan:` и поля `mikan.client` в шаблонах листенеров, манифест `mikan-addon.json` и метрики `mikan_*`.
- **Логин админа можно сменить** («Настройки → Безопасность → Сменить логин админа»). Смена подтверждается текущим паролем, так что угнанная сессия не переименует админа и не запрёт владельца. Новый логин — по тому же правилу, что при установке (3–32 символа из a-z, 0-9, точек, дефисов и подчёркиваний), занятый отклоняется, а смена попадает в журнал.
- **Внешние подписки — по тарифам** («Настройки → Система → Внешние подписки»). Чужую подписку (профиль mihomo или список share-ссылок) панель забирает сама и раздаёт под своим именем: серверы подписки едут в подписках одного тарифа, к которому их привязал админ, после собственных нод панели, каждая подписка — группой со своим именем. Панель обновляет подписки сама (по умолчанию раз в час, минимум раз в 5 минут), несработавшая подписка оставляет старые серверы, а серверы, которые подписка вчера отдавала, исчезают сразу, как только она их убрала.

## 0.5.1.0
### en
- **Addons beyond payments, on one page**: Addons now has two tabs, Installed (the bot, payment methods, pages and the built-in tools in rows) and Catalog (search and filters), and its catalog offers bots and pages as well as payment methods; payment methods are installed there too. Before an addon is installed the admin sees what it may do (its permissions) and approves exactly that; an update that asks for more waits for a new approval. Third-party addons install from **sources** (Addons → Sources): the link to an author's file or catalog, or github.com/owner/repo (its latest release). Their addons are marked unofficial, nobody at mikan has reviewed them, and they install with the same approval, the image pinned by its digest. A source signed by its author pins the key (shown as a fingerprint): a changed key or a dropped signature is refused until the admin accepts the new fingerprint. Developer mode (a process of one's own on the server) stays for authors; the form for typing an image by hand is gone. An addon with its own pages opens them inside the panel, in an isolated frame.
- **Addon storage** (Addons → Installed → Built-in): each addon keeps up to 256 MB of its own data in the panel; the admin can set another amount or no limit at all, with a warning about the disk and the backups.
- **The Telegram bot is an addon now**: the official bot (the same menu, shop, devices and notices) runs as the "Telegram bot" addon and installs itself from the marketplace when the bot is on. The panel keeps the token, the Telegram Stars payments, the broadcasts, the alerts and the bot's texts and menu in Telegram's settings. The bot can be handed to an addon of one's own instead: any Telegram library works through the panel's Bot API proxy. Until the addon runs the bot does not answer, and messages wait for it.
- A removed bot addon stays removed: the panel puts the official bot back only when the bot is turned off and on again or the bot is installed from the catalog. While the bot is on and no addon answers, Addons says so, with **Install the official bot** and **Turn the bot off**.
- **{devices} in the title and the announcement**: how many devices are bound, "2/3" with a limit. The announcement on the subscription page and in the Mini App keeps the indents of its lines, and INCY gets up to 5 of its lines; Happ and v2RayTun still show it in one line.
- **"New link" is a block of the page** (Settings → Subscription page → Blocks): it can be moved and hidden like the others, and stands right after the subscription link.
- Paying with CryptoBot and other non-Stars methods from the Mini App: the Mini App closed and the payment did not open. After the invoice is made it now shows **Go to payment**, which opens it.
- **More for addons** (the approval dialog names each permission): an addon may see every subscriber (users:all) and give days and traffic to anyone (users:grant), each grant written to the journal under the addon's name and given once per key; new events tell about new subscriptions, trials, bound and unbound devices and nodes going down and up; an addon that serves HTTP can have events sent to it instead of asking for them.
- For addon authors: PROTOCOL-v2.md in getmikan/marketplace.
- **A price for the trial** (Payments → Sales rules → Trial price, in Stars and rubles). Empty is free, as before. With a price the bot's welcome offers "Try it for 1 ₽" and the Mini App shows the trial first to an account without a subscription; it is bought once per Telegram account, on the free trial's terms, and after it only the regular plans. It sells through the payment methods that take its price, while the trial's plan need not be on sale and "Sell to new people" may stay off. The history marks these payments "trial"; a Stars refund turns the subscription off. A trial that was paid for but can no longer be given (the account took its trial, bought a subscription, or paid two invoices at once) is refunded on its own; a refund that does not go through leaves the payment paid with the reason on it. Through a payment method without refunds the buyer is told in the bot that the money comes back, and the admin closes the payment with **Refunded by hand** in the history once it is refunded in the provider's dashboard.
- Platega payments stayed "awaiting payment" although the buyer had paid: once the buyer picks a method, Platega adds its fee on top (5% for SBP), and the panel refused a paid amount that differed from the invoice. A payment that covers the invoice now counts; less, or another currency, is still refused. Update the Platega addon to 1.0.5 as well: the one before could not read the amount Platega sends, so it failed every check and Platega reported its notifications as failed. Payments that expired while awaiting have to be given by hand.
- When the panel's own check of an open invoice fails (the provider is down, the keys stopped working), it now says so in its log.
- "Telegram through a node" could not be saved without a bot token: the check followed Telegram's redirect to core.telegram.org, which a node does not open a way to, and reported "Telegram does not answer this way". Any answer of the Bot API now passes. When a way to Telegram does fail, the panel's log says why (`telegram: route check failed`).
- **A public certificate on every node.** The panel gets a certificate for each remote node itself: for its domain, or a six-day one for its IP, renewed on its own. Hysteria2, TUIC, AnyTLS, TrustTunnel and VLESS TLS then need no pin. They show up in sing-box apps (SFA, SFI, SFM, SFT) too, and TUIC checks the certificate. The certificate authority checks the node on its port 80, held only for the seconds of the check: the installer opens 80/tcp on nodes, and `mikan update` does it on nodes installed earlier. The node card shows the certificate, why there is no public one yet, and a "Get now" button. Nodes older than the panel keep the pinned self-signed certificate until they are updated. Apps that have not refreshed the subscription lose these protocols on a node until they refresh it (they do it every hour).
- The panel's own node now serves the panel's IP certificate too, not only a domain's.
- **Certificate authority** (Settings → Security): Let's Encrypt, ZeroSSL (just an e-mail) or Google Trust Services (EAB key), for the panel and all nodes. Old Android (7.0 and older) and TV boxes do not trust Let's Encrypt; ZeroSSL fixes that. IP addresses stay with Let's Encrypt.
- **Check the certificate**: what the panel's and nodes' ports serve from outside, whether the domain leads here or through Cloudflare's proxy, whether port 80 reaches the panel, and how the orders went. Every problem comes with a button or a command to copy.
- "Request now" became "Get now": it waits for the result and says in plain words what went wrong and what to do. Port 80 busy (and by what), closed by a firewall, another web server on it, Cloudflare proxy, DNS pointing elsewhere, CAA, rate limit with the time to retry, EAB problems.
- **Why a node does not connect, in plain words**: the node card now names the reason (the API port times out, nothing listens on it, no route to the IP, the name does not resolve, the key does not match, another program answers) with the fix: a button where the panel can do it (Reissue key, Update node, Change address), a command to copy where only the server can. It also says when the node was last seen; the raw error is under "Details".
- **Check node** (the card's menu): the link, the version and the last update in words, the clock, each protocol and its port, the TCP ports as the panel sees them, DNS, the internet, GitHub and GHCR, disk and memory on the node's server, and where a cascade breaks. "Copy a report for the chat" hides IPs, domains, the API port and keys. **Check from Russia** asks check-host.net to open the node's ports from Russian cities: it sees IP and port blocks, not DPI or mobile whitelists.
- **Adding a node shows live steps**: waiting for the install, the panel reached the port, the key fits, protocols running, the internet works. A step that fails says why and what to do.
- **The answer right in the terminal**: a new node says hello to its panel, the panel connects back at once, and the installer prints whether it worked and, if not, why ("timed out: open port 31234 in the hoster's firewall"). The panel shows the same on the node card, and warns when the node goes out to the internet from another IP than the one set in the panel. Keys of older panels keep working without it.
- The panel warns when a node's clock is 30 s or more off: REALITY and TLS break because of it.
- **mikan doctor** on a panel or node server: Docker, containers, ports, ufw rules, the clock, DNS, access to GitHub and GHCR, disk and memory, each line with its fix. **Check server** in Settings → System does the same for the panel's own server.
- **Rename clients**: the pencil next to the name in the client's card, or More actions → Rename. The subscription link, keys and devices stay; the journal keeps the old name. Names are now checked the same way when created, renamed or imported: one line of 1–100 characters without control characters.
- **Device names**: a bound device can get a name of its own, from the admin in the client's card or from the subscriber on the subscription page and in the Mini App. Empty brings back the name the app reports. The bot lists devices by these names.
- **Ban a device**: in the client's card a device with an ID can be banned. It is disconnected at once, its keys burn, and it can no longer bind to this client by its ID, not even with the same link or after a reissue; the app shows "⛔ This device is blocked" instead of servers. The card lists banned devices with when and by whom, and unbans them. Bans are per client, devices without an ID and IP addresses cannot be banned, and both bans and unbans go to the journal.
- **Markdown in the bot's texts**: the welcome, the menu header, renewal, notices, button pages and broadcasts take bold, italic, underline, strikethrough, spoiler, code, quotes and links. The panel converts them to Telegram's HTML, and the editor shows the syntax and a preview of the message. Plain texts of before read the same, a subscriber's name in `{name}` stays text, and a message Telegram still refuses goes as plain text instead of failing.
- **Themes, redone**: every theme is now a whole palette, not just the colour of the buttons. The page, its glowing backdrop, the cards, the text and the status colours all change, so a theme is recognisable on any page. Seven dark themes instead of one: Midnight, Graphite (near-black, no hue, for OLED), Abyss (the deep sea with a cyan light), Ember (coffee and gold), Plum (sakura at night), Moss (the forest at night) and Terminal (black, phosphor green, mono headings). Ocean, Sakura and Forest got their own backdrops and tinted cards. "As the system" picks Mikan by day and Midnight at night with the device. The picker shows a small live panel in each theme, keeps to WCAG AA contrast in all of them (checked at every build), and a dark theme no longer flashes light while the panel loads. The YAML editor and the charts follow the theme too.
- **Speed limits**: a plan can cap the speed in Mbit/s, each way, for all of the user's devices together; a user's own cap is set in the card (10, 25, 50, 100, other or none). The bot, the Mini App and the subscription page show it. **Share the channel evenly** on a node (Edit node, with the channel width, one click from its speed check) splits the node's channel every second between those downloading now: a light user gets what they need, the rest goes to the heavy ones, one user alone gets it all, and a plan's cap stays the ceiling. Clients on the node reconnect once when a cap or the sharing comes in.
- **Traffic by device**: with device binding, the client's card shows what each device downloaded and uploaded since it was bound (the shared place of apps without an ID too); the subscription page, the Mini App and the bot show it as well. Counted from this version on.
- **VLESS · TLS · WebSocket**: a new preset for the operators where only WebSocket gets through. It also goes through a CDN (Cloudflare, Yandex): set the CDN's address, port 443 and SNI in the connection's "behind a proxy" block; the docs walk through it.
- TrustTunnel's description no longer calls it a regular website: to a request without a key it answers 407 like a proxy, which an active scanner can tell. This is mihomo's own behaviour.
- **The panel's themes on the subscription page and in the Mini App**: Settings → Subscription page → Look offers every panel theme, each with a small live preview. Mikan, Ocean, Sakura and Forest still follow the light, dark or the visitor's mode; the others are light or dark by themselves and bring their own backdrop. The brand's colour still overrides the accent.
- Telegram bot: the "Promo codes" button in the main menu can be hidden (Telegram → Options). It stays on by default, and codes can still be entered on the subscription page in the Mini App and at checkout.
- A read-only API key no longer sees the Mini App's address in the Telegram settings: it carried the subscription path. Thanks to amnesiaof (#130).
- Promo codes moved into Payments, as a tab next to the history, the methods and the rules: one menu item fewer. Old links lead there.
- The Mini App in Telegram's full screen keeps its header clear of Telegram's own buttons (Close, the menu): the page now takes the room Telegram reports for them.
- A node whose port 80 nginx or Caddy holds gets its public certificate with one command on its server: `mikan cert proxy <the node's domain>` adds a rule for Let's Encrypt's checks only (backed up, tested, reloaded) and has the node answer behind it. The node's card shows that command with the node's address and names the web server: a node now tells it by the server's answer when it cannot see the process. The node installer prints the command too, and `mikan doctor` checks port 80.
- The certificate cards of the panel and of every node keep a log of the latest attempts: when, at which CA, how each ended and the CA's own words.
- The node's hello checks the panel's certificate like any client, and the certificate check reads an untrusted chain without turning verification off.
- The admin sets how subscribers unbind devices themselves (Settings → Subscription → Devices): so many a day, a week, a month or an own number of days, no limit, or not at all (only the admin unbinds). Until now it was one a day, fixed.
- A device its subscriber unbound stays out for a while (a day by default, set next to the limit, up to "never": until the admin lets it; the admin may let it back earlier among the bans): an app left open on it fetched the subscription again and took the place back at once, so the unbind seemed to do nothing. Its app shows "This device was unbound" with the hours left. The bot, the subscription page and the Mini App say to close the app first, show what is left of the limit, and hide the unbind buttons while none is left, with the moment the next one comes; the bot no longer swallows a failed unbind, and every unbind goes to the panel's log.
- A node updated from an old version no longer shows "the node is too old" for its certificate for minutes after the update: the panel asks it again within a minute, and Retry is there once the node is up to date.
- The bot's route through a node could not be switched back on when the saved route still named a node deleted since: the form showed another node but sent the old one, and the panel answered "pick a remote node". The form offers only the panel's nodes, the panel no longer hands the gone node back, and deleting a node takes it out of the bot's route. The route also tells a node that is gone from one on the panel's own server, and logs a node it could not read.
- A tariff's pool limits reach the subscriptions given out before they were set with one button on the tariff ("Apply the pool limits to subscriptions given out"): as on a renewal, their own pool limits are replaced and what they used stays. Until then such subscriptions had no pool limit, so the bot offered them none of the pool's traffic packages.
- The bot's notices of 90% and of all the traffic used carry "📦 Buy more traffic" when there are packages for that subscription; the button opens that subscription's packages, whichever one the menu shows.
- **Servers on 0.4 (SQLite) update through 0.5.0.4.** This release no longer moves a database from SQLite: the Update button and `mikan update` take such a server to 0.5.0.4 first, which moves it to PostgreSQL, and then here. A backup of 0.4 is restored on 0.5.0.4. Servers already on 0.5 are not affected.
- A Stars payment is no longer lost when the database is busy at the moment Telegram reports it: the bot asks again until it is saved. A second payment of the same invoice (a double tap, two devices) is returned to the buyer at once, and a payment that could not be applied can be refunded from the Payments page.
- Changing the password and turning off 2FA count wrong passwords like other sensitive actions. Device binding settings can be changed only from the panel, not with an API key.
- The first second of traffic of every user on a node with a fair share of the channel went out a byte at a time; now it does not. A node no longer looks down to the panel while it applies a large configuration or checks WARP.
- Lighter on a big panel: metrics, period resets and the alerts' checks of WARP and exits no longer read every user or wait for one slow node after another; adapters that do not answer no longer hold the other invoices' checks.
- The installer reads the node's files safely, retries failed downloads, keeps the old web server config backup private, and does not take an older signed release list than one it has seen. The update runs up to two hours before systemd stops it.
- Fields with a unit ("Mbit/s", "GB", "₽") no longer cover the number you type.
- A second protocol of the same kind can be added without picking a port: when the preset's port is taken (by another protocol or a program on the server), the panel takes the first free spare port (2053, 2083…) and says which. A port you type is still refused when it is taken. Thanks to Roman.
- **Any free port** (Settings → System → Automatic fixes, off by default): when every spare port is taken, the panel picks a free one in 20000-32767 for a new protocol without a port and for automatic moves. It asks first: the installer does not open those ports in the firewall.
- The release notes on the Updates card are folded to a few lines with "Show all changes": a long list no longer pushes the update button off the screen.
- A panel with its own site (an `index.html` in `data/www`) is no longer marked unhealthy: its health check wanted a 404 at the root, so Docker showed the panel down and updates stopped as failed although the panel worked.
- **Search wider for camouflage sites** (Settings → System → Automatic fixes, off by default): the REALITY site search goes past the node's /24 to the other /24s of its /16, the nearest first, and stops at 20 sites found or after 2 minutes. It asks first: thousands of connections may look like a network scan to the hoster. Nodes update to this release to search wider. Thanks to Roman.
- When another program or server polls the bot's token (an old panel, a second bot), the Telegram page says so in plain words instead of Telegram's "Conflict", and after two minutes the admin's chat gets a notice with what to do (stop it, or a new token from @BotFather).
- The server's CPU on the node card no longer counts the time the hosting gives to its other machines (steal): on a busy host it showed load the server did not have.
- **A description for buyers on every plan** (Plans → the plan → "Description for buyers"): up to 300 characters and 5 lines of plain text, for what the limits do not show, such as "with white lists" and "without". The bot shows it under the plan in the list, in the term picker and before paying, and the Mini App under the plan card. Empty looks as before.
- **A new link by the subscriber themselves**: in the bot (Subscription → "🔄 New link") and in the Mini App (a "Change the link" button), with a confirmation that says the old link and every bound device stop working and the apps need the new link. After it the bot shows the new link and the Mini App reopens with it. The journal gets a `user.reissue` entry by "subscriber". The admin sets the limit (Settings → Subscription → Devices → New link by the client): off, or so many a day, a week, a month or an own number of days, one a day by default; the count is kept in the database and survives a restart. At the limit the button is gone and a line tells when it comes back. The admin reissues from the client's card without limits.
- **How the device limit counts, per plan and per client**. "Bound devices" works as before: each device with an ID takes a place. "Online at once" does not cap how many devices are bound and counts only the ones connected at the same time: the node turns the extra ones away, by address, as it always did. A client takes the plan's mode with its other limits when created, paid for or moved to another plan; the client's card can change it separately. In the "online" mode the bot, the Mini App and the subscription page say "up to N at once" instead of "M of N". Nodes of older versions notice nothing.
- **Mandatory channel subscription** (Telegram → Menu and texts → Channel subscription, off by default): the bot shows a screen with the channel and a "Check" button instead of the menu to those who have not joined. Paying, renewing and invoices already opened are never stopped. The bot must be the channel's administrator; until it is, nobody is stopped and the Telegram page says why.
- **Free plan** (Payments → Sales rules): a plan with a term the bot and the Mini App give for free, again once the account's previous free subscription has ended, optionally only to the channel's subscribers. Its users are marked "Free plan" in the list, and the card counts them.
- **More XHTTP masking** (Protocols → a protocol → Masking → Session and order): where the session id, the request number and the upload data travel (path, query, header, cookie), the characters and length of the session id the apps draw, how often the server sends padding in stream-up, how many uploads it queues, and no event-stream header. Values the cores would refuse are refused with the setting named. Only recent apps get the new placements. GET stays out of the upload methods: the node does not take it.

### ru
- **Аддоны не только для оплаты, на одной странице**: в «Аддонах» теперь две вкладки, «Установленные» (бот, способы оплаты, страницы и встроенные инструменты строками) и «Каталог» (с поиском и фильтрами), и в каталоге кроме способов оплаты есть боты и страницы; способы оплаты тоже ставятся оттуда. Перед установкой админ видит, что аддону разрешено (его права), и одобряет ровно это; обновление, которое просит больше, ждёт нового одобрения. Сторонние аддоны ставятся из **источников** («Аддоны» → «Источники»): ссылка на файл или каталог автора либо github.com/владелец/репозиторий (последний релиз). Такие аддоны помечены «неофициальный», в mikan их никто не проверял; ставятся с тем же одобрением, образ закреплён по digest. Источник, подписанный автором, закрепляет ключ (виден отпечаток): другой ключ или пропавшая подпись не принимаются, пока админ не примет новый отпечаток. Режим разработчика (свой процесс на сервере) остался для авторов; форма ручного ввода образа убрана. Аддон со своими страницами открывает их прямо в панели, в изолированной рамке.
- **Хранилище аддонов** (Аддоны → Установленные → Встроенные): каждый аддон хранит в панели до 256 МБ своих данных; админ может задать другой объём или снять ограничение, с предупреждением про диск и резервные копии.
- **Telegram-бот стал аддоном**: официальный бот (то же меню, покупка, устройства и уведомления) работает как аддон «Telegram-бот» и сам ставится из маркетплейса, когда бот включён. В панели остаются токен, оплата через Telegram Stars, рассылки, алерты и тексты и меню бота в настройках Telegram. Бота можно отдать и своему аддону: подойдёт любая библиотека для Telegram через Bot API-прокси панели. Пока аддон не запущен, бот не отвечает, а сообщения ждут его.
- Удалённый аддон бота больше не возвращается сам: панель ставит официального бота снова, только если бота выключить и включить или поставить его из каталога. Пока бот включён, а ни один аддон не отвечает, «Аддоны» об этом пишут, с кнопками **«Поставить официального бота»** и **«Выключить бота»**.
- **{devices} в названии и объявлении**: сколько устройств привязано, «2/3» с лимитом. Объявление на странице подписки и в Mini App сохраняет отступы строк, а INCY получает до 5 его строк; в Happ и v2RayTun оно по-прежнему в одну строку.
- **«Новая ссылка» стала блоком страницы** («Настройки → Страница подписки → Блоки»): её можно двигать и прятать, как остальные, по умолчанию она сразу под ссылкой подписки.
- Оплата через CryptoBot и другие способы, кроме Stars, из Mini App: Mini App закрывался, а оплата не открывалась. Теперь после создания счёта появляется кнопка **«Перейти к оплате»**, она открывает оплату.
- **Больше возможностей для аддонов** (каждое право названо в окне подтверждения): аддон может видеть всех подписчиков (users:all) и выдавать дни и трафик кому угодно (users:grant), каждая выдача пишется в журнал от имени аддона и проходит один раз на ключ; новые события сообщают о новых подписках, пробных периодах, привязке и отвязке устройств, падении и подъёме нод; аддону с HTTP-сервером события можно присылать самой панелью, а не ждать, пока он спросит.
- Авторам аддонов: PROTOCOL-v2.md в getmikan/marketplace.
- **Цена пробного периода** (Платежи → Правила продажи → Цена пробного периода, в Stars и рублях). Пусто — бесплатно, как раньше. С ценой бот в приветствии предлагает «Попробовать за 1 ₽», а Mini App показывает пробный период первым у аккаунта без подписки; купить его можно один раз на аккаунт Telegram, на условиях бесплатного, а потом только обычные тарифы. Продаётся через способы оплаты, которые принимают его цену, а сам тариф пробного периода может не продаваться, и «Продавать новым» может быть выключено. В истории такие платежи помечены «пробный период»; возврат Stars выключает подписку. Если пробный период оплачен, а выдать его уже нельзя (аккаунт успел взять пробный, купить подписку или оплатить два счёта сразу), панель сама возвращает деньги; если возврат не прошёл, платёж остаётся оплаченным с причиной. Через способ оплаты без возвратов покупателю приходит сообщение в бот, что деньги вернут, а админ закрывает платёж кнопкой **«Возвращено вручную»** в истории, когда вернёт деньги в кабинете платёжной системы.
- Платежи через Platega висели в «Ждёт оплаты», хотя покупатель заплатил: после выбора способа Platega добавляет свою комиссию сверху (5% для СБП), а панель не принимала сумму, отличную от счёта. Теперь оплата, покрывающая счёт, засчитывается; меньше или в другой валюте по-прежнему отклоняется. Обновите и дополнение Platega до 1.0.5: прежнее не читало сумму в том виде, в каком её присылает Platega, поэтому каждая проверка падала, а Platega показывала уведомления неуспешными. Платежи, которые уже истекли в ожидании, нужно выдать вручную.
- Если собственная проверка открытого счёта не удалась (провайдер недоступен, ключи перестали работать), панель теперь пишет это в лог.
- «Связь с Telegram через ноду» не сохранялась без токена бота: проверка шла за редиректом Telegram на core.telegram.org, куда нода путь не открывает, и сообщала «Этим путём Telegram не отвечает». Теперь достаточно любого ответа Bot API. Если путь к Telegram и правда не работает, причина есть в логе панели (`telegram: route check failed`).
- **Публичный сертификат на каждой ноде.** Панель сама получает сертификат для каждой удалённой ноды: на её домен или на IP (на 6 дней, продлевается сам). Hysteria2, TUIC, AnyTLS, TrustTunnel и VLESS TLS больше не требуют закрепления. Они появляются и в sing-box приложениях (SFA, SFI, SFM, SFT), а TUIC проверяет сертификат. Центр сертификации проверяет ноду на порту 80, который занимается только на секунды проверки: установщик открывает 80/tcp на нодах, `mikan update` открывает его на нодах, поставленных раньше. На карточке ноды видно сертификат, причину, если публичного ещё нет, и кнопку «Получить сейчас». Ноды старее панели остаются на самоподписанном до обновления. Приложения, которые ещё не обновили подписку, теряют эти протоколы на ноде до обновления (оно раз в час).
- Своя нода панели теперь получает и IP-сертификат панели, не только доменный.
- **Центр сертификации** («Настройки → Безопасность»): Let's Encrypt, ZeroSSL (нужен только e-mail) или Google Trust Services (ключ EAB), для панели и всех нод. Старые Android (7.0 и ниже) и ТВ-приставки не доверяют Let's Encrypt, с ZeroSSL это решается. IP-адреса остаются на Let's Encrypt.
- **«Проверить сертификат»**: что видно снаружи на портах панели и нод, ведёт ли домен на сервер или через прокси Cloudflare, доходит ли порт 80 до панели, как прошли заказы. У каждой проблемы кнопка или команда для копирования.
- «Запросить сейчас» стала «Получить сейчас»: ждёт результата и говорит простыми словами, что не так и что делать. Порт 80 занят (и кем), закрыт в файрволе, на нём чужой веб-сервер, прокси Cloudflare, домен смотрит не туда, CAA, лимит со временем повтора, проблемы с EAB.
- **Почему нода не подключается, простыми словами**: карточка ноды называет причину (порт API не отвечает, на нём никто не слушает, нет маршрута до IP, имя не находится, ключ не подошёл, отвечает другая программа) и что делать: кнопку, если это может сделать панель («Перевыпустить ключ», «Обновить ноду», «Изменить адрес»), или команду для копирования, если помочь может только сервер. Видно, когда нода была на связи; исходная ошибка в «Подробнее».
- **«Проверить ноду»** (меню карточки): связь, версия и последнее обновление словами, часы, каждый протокол и его порт, TCP-порты глазами панели, DNS, интернет, GitHub и GHCR, диск и память на сервере ноды и где рвётся каскад. «Скопировать отчёт для чата» скрывает IP, домены, порт API и ключи. **«Проверить из России»** просит check-host.net открыть порты ноды из городов России: видна блокировка IP и порта, но не DPI и не белые списки мобильных операторов.
- **При добавлении ноды видны живые шаги**: ждём установку, панель достучалась до порта, ключ подошёл, протоколы запущены, интернет есть. Шаг, который не прошёл, говорит почему и что делать.
- **Ответ прямо в терминале**: новая нода при запуске сообщает о себе панели, панель сразу подключается в ответ, а установщик печатает, получилось ли, и если нет, почему («нет ответа: откройте порт 31234 в файрволе хостера»). То же видно на карточке ноды в панели, и панель предупредит, если нода выходит в интернет с другого IP, чем указан в панели. Ключи старых панелей работают и без этого.
- Панель предупреждает, если часы ноды расходятся на 30 с и больше: из-за этого рвутся REALITY и TLS.
- **mikan doctor** на сервере панели или ноды: Docker, контейнеры, порты, правила ufw, часы, DNS, доступ к GitHub и GHCR, диск и память, у каждой строки подсказка. **«Проверить сервер»** в «Настройки → Система» делает то же для сервера панели.
- **Переименование клиентов**: карандаш рядом с именем в карточке или «Ещё действия → Переименовать». Ссылка на подписку, ключи и устройства не меняются, в журнале остаётся прежнее имя. Имя теперь проверяется одинаково при создании, переименовании и импорте: одна строка от 1 до 100 символов без служебных символов.
- **Имена устройств**: привязанному устройству можно дать своё имя. Админ задаёт его в карточке клиента, подписчик на странице подписки и в Mini App. Пустое имя возвращает название от приложения. Бот показывает устройства под этими именами.
- **Блокировка устройства**: в карточке клиента устройство с ID можно заблокировать. Оно сразу отключается, его ключи сгорают, и привязаться к этому клиенту по своему ID оно больше не сможет, даже по той же ссылке и после перевыпуска. Вместо серверов приложение покажет «⛔ Устройство заблокировано». В карточке есть список заблокированных: когда и кто заблокировал, кнопка «Разблокировать». Блокировка действует на одного клиента. Устройства без ID и IP-адреса не блокируются. Блокировки и снятия пишутся в журнал.
- **Markdown в текстах бота**: в приветствии, шапке меню, «Продлить», уведомлениях, страницах кнопок и рассылках работают жирный, курсив, подчёркивание, зачёркивание, спойлер, код, цитаты и ссылки. Панель переводит их в HTML Telegram, а под полями видно подсказку по синтаксису и превью сообщения. Старые тексты без разметки выглядят как раньше, имя подписчика в `{name}` остаётся текстом, а сообщение, которое Telegram всё же не примет, уйдёт без оформления.
- **Темы переделаны**: каждая тема теперь целая палитра, а не только цвет кнопок. Меняются фон и его свечение, карточки, текст и цвета статусов, тему видно на любой странице. Тёмных семь вместо одной: Midnight, Graphite (почти чёрная, без оттенка, для OLED), Abyss (глубокое море с бирюзовым светом), Ember (кофе и золото), Plum (сакура ночью), Moss (ночной лес) и Terminal (чёрный, зелёный люминофор, моноширинные заголовки). У Ocean, Sakura и Forest своё свечение и оттенок карточек. «Как в системе» берёт Mikan днём и Midnight ночью, как на устройстве. В выборе темы у каждой маленькая живая панель в её цветах; контраст текста во всех темах по WCAG AA (проверяется при каждой сборке), а тёмная тема больше не мигает светлой при загрузке. Редактор YAML и графики тоже следуют теме.
- **Ограничение скорости**: тариф может ограничить скорость в Мбит/с, в каждую сторону, на все устройства пользователя вместе; свою скорость пользователю задают в карточке (10, 25, 50, 100, своя или без ограничения). Её видно в боте, Mini App и на странице подписки. **Делить канал поровну** на ноде («Изменить ноду», с шириной канала, её можно взять из замера одной кнопкой) каждую секунду делит канал ноды между теми, кто сейчас качает: кто качает мало, получает своё, остаток достаётся остальным, один пользователь получает весь канал, а скорость тарифа остаётся потолком. Когда появляется ограничение или деление, клиенты ноды один раз переподключаются.
- **Трафик по устройствам**: с привязкой к устройствам карточка клиента показывает, сколько каждое устройство скачало и отдало с момента привязки (и общее место приложений без ID). То же видно на странице подписки, в Mini App и в боте. Считается с этой версии.
- **VLESS · TLS · WebSocket**: новый пресет для операторов, у которых проходит только WebSocket. Работает и через CDN (Cloudflare, Яндекс): в блоке «За прокси» подключения укажите адрес CDN, порт 443 и SNI, в документации есть пошагово.
- Описание TrustTunnel больше не называет его обычным сайтом: на запрос без ключа он отвечает 407, как прокси, и активный сканер это видит. Так ведёт себя сам mihomo.
- **Темы панели на странице подписки и в Mini App**: «Настройки → Страница подписки → Оформление» предлагает все темы панели, у каждой живое превью. Mikan, Ocean, Sakura и Forest по-прежнему следуют режиму (светлый, тёмный или как у посетителя), остальные светлые или тёмные сами и приносят свой фон. Цвет бренда по-прежнему заменяет акцент.
- Telegram-бот: кнопку «Промокоды» в главном меню можно скрыть (Telegram → Поведение и уведомления). По умолчанию она включена, а ввести код можно на странице подписки в Mini App и при оплате.
- API-ключ только на чтение больше не видит адрес Mini App в настройках Telegram: в нём был путь подписок. Спасибо amnesiaof (#130).
- Промокоды переехали в «Платежи», вкладкой рядом с историей, способами и правилами: в меню на пункт меньше. Старые ссылки ведут туда.
- Mini App в полноэкранном режиме Telegram больше не прячет шапку под кнопками Telegram («Закрыть», меню): страница отступает на столько, сколько они занимают.
- Нода, у которой порт 80 держит nginx или Caddy, получает публичный сертификат одной командой на её сервере: `mikan cert proxy <домен ноды>` добавляет правило только для проверок Let's Encrypt (с бэкапом, проверкой конфига и перезагрузкой), и нода отвечает за ним. Карточка ноды показывает эту команду с адресом ноды и называет веб-сервер: нода теперь узнаёт его по ответу, даже когда не видит процесс. Установщик ноды тоже подсказывает команду, а `mikan doctor` проверяет порт 80.
- Карточки сертификата панели и каждой ноды хранят журнал последних попыток: когда, у какого центра, чем закончилась и что ответил центр.
- Hello ноды проверяет сертификат панели как обычный клиент, а проверка сертификата читает недоверенную цепочку, не отключая проверку.
- Админ задаёт, сколько устройств подписчик отвязывает сам (Настройки → Подписка → Устройства): за сутки, неделю, месяц или своё число дней, без ограничений или «нельзя» (отвязывает только админ). Раньше было жёстко одно в сутки.
- Устройство, которое подписчик отвязал, какое-то время не может вернуться (по умолчанию сутки, задаётся рядом с лимитом, вплоть до «никогда»: пока не разрешит админ; админ может пустить его раньше в списке заблокированных): открытое на нём приложение тут же скачивало подписку снова и занимало место обратно, и казалось, что отвязка не работает. Приложение на нём показывает «Устройство отвязано» и сколько часов осталось. Бот, страница подписки и Mini App просят сначала закрыть приложение, показывают остаток лимита, а когда он исчерпан, прячут кнопки отвязки и пишут, когда можно снова; бот больше не проглатывает неудачную отвязку, а каждая отвязка пишется в лог панели.
- Нода, обновлённая со старой версии, больше не показывает «нода старее панели» в сертификате ещё минуты после обновления: панель переспрашивает её через минуту, а кнопка «Повторить» есть, как только нода обновлена.
- Маршрут бота через ноду не включался снова, если в сохранённом маршруте осталась нода, которую с тех пор удалили: форма показывала другую ноду, а отправляла старую, и панель отвечала «выберите удалённую ноду». Теперь форма предлагает только ноды панели, панель не отдаёт удалённую ноду обратно, а удаление ноды убирает её из маршрута бота. Ещё маршрут отличает ноду, которой больше нет, от своей ноды панели и пишет в лог ноду, которую не удалось прочитать.
- Лимиты пулов тарифа доходят до уже выданных подписок одной кнопкой у тарифа («Применить лимиты пулов к выданным подпискам»): как при продлении, свои лимиты пулов у клиентов заменяются, израсходованное остаётся. Раньше у таких подписок не было лимита пула, и бот не предлагал им пакеты трафика этого пула.
- Уведомления бота о 90% и о конце трафика приходят с кнопкой «📦 Докупить трафик», если для этой подписки есть пакеты; кнопка открывает пакеты именно этой подписки, какая бы ни была выбрана в меню.
- **Серверы на 0.4 (SQLite) обновляются через 0.5.0.4.** Этот релиз больше не переносит базу из SQLite: кнопка «Обновить» и `mikan update` сначала ведут такой сервер на 0.5.0.4, который переносит базу в PostgreSQL, а затем сюда. Бэкап 0.4 восстанавливается на 0.5.0.4. Серверов, уже работающих на 0.5, это не касается.
- Оплата Stars больше не теряется, если в момент сообщения Telegram база занята: бот повторяет, пока платёж не сохранится. Повторная оплата того же счёта (двойное нажатие, два устройства) сразу возвращается покупателю, а оплату, которую не удалось применить, можно вернуть со страницы «Платежи».
- Смена пароля и отключение 2FA считают неверные пароли, как и другие чувствительные действия. Настройки привязки устройств меняются только из панели, не API-ключом.
- Первая секунда трафика каждого пользователя на ноде с разделением канала уходила по байту; больше нет. Нода больше не выглядит упавшей для панели, пока применяет большую конфигурацию или проверяет WARP.
- Легче на большой панели: метрики, сброс периодов и проверки WARP и выходов в алертах больше не читают всех пользователей и не ждут медленные ноды по очереди; неотвечающие дополнения не задерживают проверку остальных счетов.
- Установщик безопасно читает файлы ноды, повторяет неудачные загрузки, не делает резервную копию конфига веб-сервера доступной всем и не принимает список релизов старше уже виденного. Обновление идёт до двух часов, прежде чем systemd его остановит.
- Поля с единицей измерения («Мбит/с», «ГБ», «₽») больше не перекрывают вводимое число.
- Второй протокол того же вида добавляется без выбора порта: если порт пресета занят (другим протоколом или программой на сервере), панель берёт первый свободный запасной порт (2053, 2083…) и пишет, какой. Указанный вручную занятый порт по-прежнему отклоняется. Спасибо Роману.
- **Любой свободный порт** («Настройки → Система → Автоподбор», по умолчанию выключено): когда все запасные порты заняты, панель берёт свободный из 20000-32767 для нового протокола без порта и при автопереносе. Перед включением предупреждает: эти порты установщик в файрволе не открывает.
- Список изменений в карточке «Обновления» свёрнут до нескольких строк с кнопкой «Показать все изменения»: длинный список больше не уводит кнопку обновления вниз.
- Панель со своим сайтом (`index.html` в `data/www`) больше не считается неработающей: проверка здоровья ждала на главной странице 404, поэтому Docker показывал панель упавшей, а обновление останавливалось как неудачное, хотя панель работала.
- **Искать сайты маскировки шире** («Настройки → Система → Автоподбор», по умолчанию выключено): подбор сайта для REALITY проверяет не только /24 ноды, но и остальные /24 её /16, ближние первыми, и останавливается на 20 найденных сайтах или через 2 минуты. Перед включением предупреждает: тысячи подключений хостер может принять за сканирование сети. Искать шире умеют ноды этого релиза. Спасибо Роману.
- Если токен бота опрашивает ещё одна программа или сервер (старая панель, второй бот), страница Telegram пишет об этом понятными словами вместо «Conflict» от Telegram, а через две минуты в чат админа приходит уведомление, что делать (остановить её или выпустить новый токен в @BotFather).
- Процессор сервера на карточке ноды больше не считает время, которое хостинг отдаёт соседним машинам (steal): на загруженном хосте он показывал нагрузку, которой у сервера не было.
- **Описание для покупателей у каждого тарифа** (Тарифы → тариф → «Описание для покупателей»): до 300 символов и до 5 строк простым текстом, для того, что не видно по лимитам, например «с белыми списками» и «без». Бот показывает его под тарифом в списке, при выборе срока и перед оплатой, Mini App под карточкой тарифа. Пустое описание выглядит как раньше.
- **Новая ссылка от самого клиента**: в боте («Подписка» → «🔄 Новая ссылка») и в Mini App (кнопка «Сменить ссылку») с подтверждением, которое говорит, что старая ссылка и все привязанные устройства перестанут работать, а приложения придётся подписать заново. После выпуска бот показывает новую ссылку, а Mini App открывается уже с ней. В журнале запись `user.reissue` от «subscriber». Лимит задаёт админ («Настройки → Подписка → Устройства → Новая ссылка от клиента»): выключено, либо столько раз за сутки, неделю, месяц или своё число дней, по умолчанию раз в сутки; счётчик хранится в базе и переживает перезапуск. Когда лимит исчерпан, кнопки нет, а подпись говорит, через сколько она вернётся. Админ в карточке клиента перевыпускает ссылку без ограничений.
- **Как считать лимит устройств: у тарифа и у клиента**. «Привязанные устройства» работает как раньше: каждое устройство с ID занимает место. «Одновременно онлайн» не ограничивает число привязанных устройств, а считает только подключённые в один момент: лишние не пускает сервер, как и раньше по адресам. Клиент берёт режим тарифа вместе с остальными лимитами при создании, оплате и смене тарифа; в карточке клиента его можно поменять отдельно. В режиме «онлайн» бот, Mini App и страница подписки пишут «до N одновременно», а не «M из N». Ноды старых версий ничего не замечают.
- **Обязательная подписка на канал** (Telegram → Меню и тексты → Подписка на канал, по умолчанию выключена): тем, кто не подписан, бот вместо меню показывает экран с каналом и кнопкой «Проверить». Оплату, продление и уже открытые счета это не останавливает. Бот должен быть администратором канала; пока это не так, никого не останавливает, а страница Telegram объясняет почему.
- **Бесплатный тариф** (Платежи → Правила продажи): тариф со сроком, который бот и Mini App выдают бесплатно, снова, когда прошлая бесплатная подписка аккаунта закончилась, по желанию только подписчикам канала. Такие клиенты в списке помечены «Бесплатный тариф», карточка показывает, сколько их выдано.
- **Больше маскировки XHTTP** («Протоколы → протокол → Маскировка → Сессия и порядок запросов»): где едут номер сессии, номер запроса и данные отправки (path, query, header, cookie), символы и длина номера сессии, который рисует приложение, как часто сервер шлёт паддинг в stream-up, сколько отправок держит в очереди и заголовок event-stream. Значения, которые ядра не примут, не принимаются с названием настройки. Новые места получат только свежие приложения. GET среди методов отправки нет: нода его не принимает.

## 0.5.0.4
### en
- With a domain, Hysteria2, TUIC, AnyTLS and TrustTunnel on the panel's own node failed their handshakes after the update to 0.5.0.3: the links no longer pinned a certificate, while the node could keep serving the self-signed one. The node now starts with the panel's public certificate and gets a new one as soon as it is issued, renewed or uploaded.
- **Lighter on the server**: PostgreSQL is asked far less often while nobody touches the panel. Traffic is stored every 10 seconds instead of every 2 (nothing is lost: the node holds what is not stored yet), "online" and the devices' last seen every 2 minutes, and the torrent blocker no longer rereads every user and slot every 5 seconds. The infrastructure alerts and the settings reload read through a short cache.
- **Lighter in the browser**: an open overview asks the server about twice as rarely, the menu no longer polls the overview's figures on every page, the "Needs attention" card is one request instead of three, and the backdrop stops drifting when the window is not in focus or nobody has touched it for a minute.
- Autotune has three more ports to move a blocked protocol to: 10443, 11443 and 12443. With almost every protocol on one node, the twelve before could all be taken, and a blocked protocol stayed where it was. `mikan update` opens the ports of the list in ufw on servers where ufw is on.
- On Android (with reduced animations or the battery saver on) confirmation windows, such as "Update mikan", slid off to the right edge of the screen; so did the bar of the actions on selected clients. Both now stay in the middle.
- In the dark theme of the subscription page and the Mini App, a plan you touched turned white with unreadable text. It is now a darker shade, and the highlight under the finger no longer sticks on phones.
- The node card's CPU is the whole server's (on the panel's own server the panel and its database count too): it is now called "Server CPU", with the node's own share under it.

### ru
- С доменом Hysteria2, TUIC, AnyTLS и TrustTunnel на своей ноде панели после обновления до 0.5.0.3 обрывали рукопожатие: ссылки больше не закрепляли сертификат, а нода могла остаться на самоподписанном. Теперь нода сразу получает публичный сертификат панели, а новый получает, как только он выдан, продлён или загружен.
- **Меньше нагрузки на сервер**: пока в панели никто ничего не делает, PostgreSQL почти не дёргается. Трафик сохраняется раз в 10 секунд вместо 2 (ничего не теряется: нода держит то, что ещё не сохранено), «в сети» и последнее появление устройств раз в 2 минуты, а блокировка торрентов больше не перечитывает всех пользователей и слоты каждые 5 секунд. Уведомления об инфраструктуре и перечитка настроек идут через короткий кэш.
- **Меньше нагрузки в браузере**: открытый обзор спрашивает сервер примерно вдвое реже, меню больше не опрашивает цифры обзора на каждой странице, карточка «Требует внимания» делает один запрос вместо трёх, а фон перестаёт двигаться, когда окно не в фокусе или его минуту не трогали.
- У автонастройки три новых порта, куда она переносит заблокированный протокол: 10443, 11443 и 12443. Когда на одной ноде включены почти все протоколы, прежние двенадцать могли быть заняты, и заблокированный протокол оставался на месте. `mikan update` открывает порты этого списка в ufw на серверах, где ufw включён.
- На Android (с отключёнными анимациями или в режиме энергосбережения) окна подтверждения, например «Обновить mikan», уезжали к правому краю экрана, как и панель действий с выбранными клиентами. Теперь они по центру.
- В тёмной теме страницы подписки и Mini App тариф, которого коснулись, становился белым с нечитаемым текстом. Теперь он выделяется тёмным оттенком, и подсветка под пальцем на телефоне больше не залипает.
- Процессор на карточке ноды — это весь сервер (на сервере панели туда входят сама панель и её база): теперь он так и называется, «Процессор сервера», а под ним доля самой ноды.

## 0.5.0.3
### en
- **Routing for Clash apps** (Settings → Routing): send services (YouTube, Telegram, Discord, AI, games and more) through the VPN, direct, blocked or through one chosen server; Russian banks, state services and marketplaces past the tunnel; your own DNS; a "blocked only" mode where only what is blocked goes through the VPN. Or write your own Clash profile in YAML: the panel fills in the servers. Profiles are YAML now.
- **Happ** (Settings → Subscription → Happ): a routing profile Happ adds with the subscription, hidden server settings (with your happ-proxy.com Provider ID), and an encrypted link (happ://crypt5) for the Happ button and the user's card, so the subscription address stays hidden.
- **Subscription page builder** (Settings → Subscription page): the page in your brand: palette, light, dark or the visitor's, your colour, background, font and corners; a logo or an emoji; the blocks in your order, turned on or off, with your headings, your text and your buttons; which apps to offer on each platform; your own CSS. With a live preview for phones and desktops, the browser and the Mini App.
- **Instructions** on the subscription page and in the Mini App: pages you write in Markdown, like "How to connect an iPhone".
- **Masking for XHTTP** (Protocols → a protocol → Masking): padding and its obfuscation, the upload method and sizes, and how apps reuse connections, with ready sets. The strong options need recent apps.
- **Users**: folders, the source of each user (created in the panel, bought in the bot, trial, import) and hidden users, all as filters on the Users page. **Traffic per node** on the node cards, in a chart and on the overview.
- With a domain, the panel's own node serves the public certificate on Hysteria2, TUIC, AnyTLS and TrustTunnel, without a pin. Apps that have not refreshed the subscription lose these protocols on that node until they refresh it (they do so every hour).
- A new domain gets its certificate at once. A site of your own: files in /opt/mikan/data/panel/www are served on the paths the panel does not use.
- Blocking detection needs devices from two networks before it moves a port.
- With XHTTP chosen in a Clash app, UDP (calls, QUIC) no longer leaves past the tunnel. XHTTP padding and session settings now reach the apps; REALITY over WebSocket is refused.
- **sing-box apps** (SFA, SFI, SFM, SFT) get a whole sing-box config with the panel's routing and DNS. **Happ and INCY** can take a routing profile the panel builds from the Clash routing ("auto" in the Happ settings). Hiddify 4 gets AnyTLS.
- The nodes run mihomo 1.19.32.
- **Project goals**: the features money is being collected for, with their progress, on the updates card (Settings → System, can be hidden) and on the documentation site.
- **A tidier panel**: Settings and Telegram in sections listed beside the content (a list on phones), cards packed two in a row on wide screens, the page header and the save bar stay in view, the most used things first (the link and QR on top of the client card, a node's rare actions in "⋯", a "Filters" menu for clients). Payments in tabs, with the sales switch in the header. Plainer texts: "Clients" and "Protocols" everywhere.
- **Routing on one page**: rule lists of your own by link (privWL and other community lists), each sent through the VPN, direct, blocked or through a chosen server; how apps pick a server (the fastest or the first that works, how often to check, a group per country or none); fine tuning (block QUIC, read the site name from the connection, real addresses instead of fake-ip). Your Clash rules are on the same page. The menu on the left folds to its icons.
- **Addons** in the menu, in place of Telegram: the Telegram bot and the torrent blocker as tools, with their state, beside the payment methods from the marketplace. The bot keeps working as it did; old links to its page lead to the new one.
- **Traffic filters** (Addons → Traffic filters): the nodes refuse users' traffic to chosen ports, networks and domains, with a preset that closes the mail ports (465, 587, 2525; 25 is closed already), and connections from chosen networks, or let in only those. Nodes older than the panel skip them.
- **VLESS TLS** (Protocols → Add): two new protocols on plain TLS with the real certificate of the panel's domain, like any website, next to REALITY. VLESS · TLS · XHTTP answers strangers as a web server and keeps few connections; VLESS · TLS · Vision works in almost every app, sing-box ones too. A node with a certificate of its own uses that one; other nodes get a self-signed one pinned in the links.
- **A neater panel**: no holes on the overview (the server card is as tall as the chart column, its protocols scroll in it), addons in large cards with what each is set to, the left menu folds smoothly and fits short screens (its sections scroll, the server card no longer slides out of it), and the dark theme is mended: readable avatars, a calmer background, selected tabs and sections that stand out, grey disabled buttons.
- Promo code dates: Chrome no longer turns the year and the hours typed in a row into the year 202600, and a date the panel cannot read is no longer saved silently as none. The same cap on a client's exact end date.

### ru
- **Маршрутизация для Clash-приложений** («Настройки → Маршрутизация»): сервисы (YouTube, Telegram, Discord, нейросети, игры и другие) через VPN, напрямую, в блок или через выбранный сервер; российские банки, госуслуги и маркетплейсы мимо туннеля; свои DNS; режим «только заблокированное», где через VPN идёт только то, что заблокировано. Или свой профиль Clash в YAML: серверы панель подставит сама. Профили теперь в YAML.
- **Happ** («Настройки → Подписка → Happ»): профиль маршрутизации, который Happ добавит вместе с подпиской, скрытые настройки серверов (с вашим Provider ID с happ-proxy.com) и шифрованная ссылка (happ://crypt5) для кнопки Happ и карточки пользователя: адрес подписки не виден.
- **Конструктор страницы подписки** («Настройки → Страница подписки»): страница в вашем стиле: палитра, светлая, тёмная или как у посетителя, ваш цвет, фон, шрифт и скругления; логотип или эмодзи; блоки в вашем порядке, включённые или выключенные, с вашими заголовками, своим текстом и кнопками; какие приложения предлагать на каждой платформе; свой CSS. С живым предпросмотром для телефона и компьютера, браузера и Mini App.
- **Инструкции** на странице подписки и в Mini App: страницы, которые вы пишете в Markdown, например «Как подключить iPhone».
- **Маскировка для XHTTP** («Подключения → подключение → Маскировка»): паддинг и его обфускация, метод и размеры отправки, переиспользование соединений в приложениях, готовые наборы. Сильные настройки требуют свежих приложений.
- **Пользователи**: папки, источник каждого пользователя (создан в панели, куплен в боте, пробный, импорт) и скрытые пользователи, всё фильтрами на странице «Пользователи». **Трафик по нодам** на карточках нод, на графике и в обзоре.
- С доменом своя нода панели отдаёт публичный сертификат на Hysteria2, TUIC, AnyTLS и TrustTunnel, без закрепления. Приложения, которые ещё не обновили подписку, теряют эти протоколы на этой ноде до обновления (оно идёт раз в час).
- Новый домен получает сертификат сразу. Свой сайт: файлы из /opt/mikan/data/panel/www отдаются на путях, которые не заняты панелью.
- Обнаружение блокировок переносит порт, только когда не доходят устройства хотя бы из двух сетей.
- С выбранным XHTTP в Clash-приложении UDP (звонки, QUIC) больше не уходит мимо туннеля. Настройки паддинга и сессий XHTTP теперь доходят до приложений; REALITY поверх WebSocket не принимается.
- **Приложения sing-box** (SFA, SFI, SFM, SFT) получают целый конфиг sing-box с маршрутизацией и DNS панели. **Happ и INCY** могут брать профиль маршрутизации, который панель собирает из маршрутизации Clash («auto» в настройках Happ). Hiddify 4 получает AnyTLS.
- Ноды работают на mihomo 1.19.32.
- **Цели проекта**: на какие функции идёт сбор денег и сколько собрано. Видно в карточке обновлений («Настройки → Система», можно скрыть) и на сайте документации.
- **Панель удобнее**: Настройки и Telegram разбиты на разделы со списком сбоку (на телефоне выпадающий список), на широком экране карточки стоят по две в ряд, шапка страницы и кнопка сохранения всегда на виду, самое нужное наверху (ссылка и QR первыми в карточке клиента, редкие действия ноды в «⋯», меню «Фильтры» у клиентов). Платежи во вкладках, тумблер продажи в шапке. Тексты проще: «Клиенты» и «Протоколы» везде.
- **Маршрутизация на одной странице**: свои списки правил по ссылке (privWL и другие списки сообщества), каждый через VPN, напрямую, в блок или через выбранный сервер; как приложения выбирают сервер (самый быстрый или первый рабочий, как часто проверять, группа на страну или без неё); тонкая настройка (блок QUIC, определение сайта по соединению, настоящие адреса вместо fake-ip). Ваши правила Clash на той же странице. Меню слева сворачивается до значков.
- **Аддоны** в меню вместо Telegram: Telegram-бот и блокировка торрентов как инструменты, с их состоянием, рядом со способами оплаты из маркетплейса. Бот работает как работал; старые ссылки на его страницу ведут на новую.
- **Фильтры трафика** («Аддоны → Фильтры трафика»): ноды не пропускают трафик пользователей на выбранные порты, сети и домены, с пресетом, закрывающим почтовые порты (465, 587, 2525; 25 закрыт и так), и не пускают подключения из выбранных сетей или пускают только из них. Ноды старше панели их пропускают.
- **VLESS TLS** («Протоколы → Добавить»): два новых протокола на обычном TLS с настоящим сертификатом домена панели, как у любого сайта, рядом с REALITY. VLESS · TLS · XHTTP на чужие запросы отвечает как веб-сервер и держит мало соединений; VLESS · TLS · Vision работает почти во всех приложениях, и в sing-box тоже. Нода со своим сертификатом использует его, остальные ноды получают самоподписанный с пином в ссылках.
- **Панель аккуратнее**: на обзоре нет пустот (карточка сервера по высоте колонки с графиком, протоколы прокручиваются внутри), аддоны в больших карточках с тем, как каждый настроен, меню слева сворачивается плавно и помещается на невысоком экране (разделы прокручиваются, карточка сервера больше не съезжает за край), тёмная тема поправлена: видны инициалы на аватарах, фон спокойнее, выбранные вкладки и разделы заметны, неактивные кнопки серые.
- Даты промокода: Chrome больше не склеивает год и часы, набранные подряд, в год 202600, а дата, которую панель не может прочитать, больше не сохраняется молча как пустая. То же ограничение у точной даты окончания клиента.

## 0.5.0.2
### en
- **Nodes update from the panel.** The Nodes page shows each node's version and marks the ones behind the panel, with **Update** and **Update all**. By default nodes follow the panel by themselves: after the panel updates, they are brought to its version one at a time, the next one starting when the previous one works. A node that fails goes back to its version, you get a notice, and the rollout stops. The switch is in Settings → General → Updates.
- A node installs only signed releases and never goes back to an older one. Its nightly timer no longer moves it ahead of the panel.
- Nodes on 0.5.0.1 and older need `mikan update` on their server once; the panel shows the command. After that they update from the panel.
- With device binding, the places taken are the bound devices: a phone moving from Wi-Fi to mobile data no longer looks like two devices. Connection addresses are shown separately and take no places.
- "What changed" in Settings → Updates shows bold text, code and links properly.
- **Torrent blocker** (Settings → Clash rules): nodes recognise BitTorrent and drop it; a caught user can be banned on every node for a chosen time. The ban is per user, not per IP. A plain tracker request alone bans nobody: it takes three within ten minutes, since a web page can make a browser send one. Users can be exempted, and bans lifted in their card.
- **Speed test of a node** (Nodes → a node): latency, loss, download and upload, with the history. One test uses up to 250 MB down and 100 MB up; a node can be tested once in 5 minutes.
- **Subscription name in apps** (Settings → Subscription): the profile name Happ, v2RayTun and Hiddify show, with variables like `{name}`, `{days}` and `{left}`; the announcement takes them too.
- **Close a traffic pool on a plan**: the plan's users lose that pool at once, and its packages are not sold to them. Opening it again puts the plan's limit back on them.
- **Remove a subscription from the bot**: the subscription screen in the bot has "Remove from the bot". Only the Telegram link goes: the subscription keeps working in the apps and comes back when its link is sent to the bot.
- **Server order** (Nodes, arrows up and down): the order of the nodes is the order of the servers in subscriptions, in every app.
- Promo codes: the bot's **Promo codes** button opens the Mini App signed in, one **Apply** takes both bonus and discount codes (a discount applies at checkout), and discounts are shown in rubles. In the promo code form sums of a RUB code are entered in rubles; a minimum order or a maximum discount needs the code's currency.
- A Telegram Stars refund takes back what the payment gave: a new subscription is turned off, a renewal loses its term (and gets its previous plan back when nothing changed since), a traffic package is removed, and the promo code can be used again. Refunds Telegram makes itself do the same. The buyer gets a message in the bot.
- The bot takes the old subscription links of users imported from Marzban, PasarGuard or Remnawave, and the user's card shows the old link (Remnawave) or that it still works.
- Cascade: the relay on the exit node no longer takes a port another program holds, and a relay whose port is taken moves to a free one by itself. The cascade window shows the relay's state, and an alert comes when it is down. Works with nodes on 0.5.0.2.
- WARP: the WARP window shows why the check fails (no UDP answer from the endpoint, DNS, TLS and so on), the node writes it to its log, and **Check** really checks again. The WARP alert in Telegram gives the reason too.
- Behind a proxy (a protocol with its own listen address) the masking site no longer changes by itself, like the port: a proxy that routes by the site's name would lose the clients. The update turns it off where it was on.
- Clash apps (Koala Clash, Clash Verge, FlClash) name the profile with the subscription name from Settings → Subscription instead of the brand.

### ru
- **Ноды обновляются из панели.** На странице «Ноды» видна версия каждой ноды и отмечены отстающие от панели, есть кнопки **Обновить** и **Обновить все**. По умолчанию ноды сами следуют за панелью: после её обновления они подтягиваются до её версии по одной, следующая начинает, когда предыдущая заработала. Нода, которая не обновилась, возвращается на свою версию, приходит уведомление, и обновление останавливается. Переключатель в «Настройки → Основное → Обновления».
- Нода ставит только подписанные релизы и никогда не откатывается на старую версию. Её ночной таймер больше не обгоняет панель.
- Нодам на 0.5.0.1 и раньше один раз нужен `mikan update` на их сервере, панель показывает команду. Дальше они обновляются из панели.
- С привязкой устройств места считаются по привязанным устройствам: телефон, перешедший с Wi-Fi на мобильную сеть, больше не выглядит как два устройства. Адреса подключений показаны отдельно и мест не занимают.
- «Что изменилось» в «Настройки → Обновления» показывает жирный текст, код и ссылки как надо.
- **Блокировка торрентов** («Настройки → Правила Clash»): ноды узнают BitTorrent и не пропускают его, пойманного пользователя можно забанить на всех нодах на выбранное время. Бан вешается на пользователя, а не на IP. Один простой запрос к трекеру никого не банит: нужно три за десять минут, ведь такой запрос может отправить и обычная веб-страница. Пользователей можно исключить, а бан снять в их карточке.
- **Проверка скорости ноды** («Ноды → нода»): задержка, потери, загрузка и отдача, с историей. Один тест расходует до 250 МБ на загрузку и 100 МБ на отдачу, ноду можно проверять раз в 5 минут.
- **Название подписки в приложениях** («Настройки → Подписка»): имя профиля, которое показывают Happ, v2RayTun и Hiddify, с переменными вроде `{name}`, `{days}` и `{left}`, объявление тоже их понимает.
- **Закрыть пул трафика на тарифе**: пользователи тарифа сразу теряют этот пул, пакеты для него им не продаются. При открытии им снова ставится лимит тарифа.
- **Убрать подписку из бота**: на экране подписки в боте есть кнопка «Убрать из бота». Снимается только привязка к Telegram: подписка продолжает работать в приложениях и возвращается в бот, если прислать ему её ссылку.
- **Порядок серверов** («Ноды», стрелки вверх и вниз): в каком порядке стоят ноды, в таком порядке серверы идут в подписке, во всех приложениях.
- Промокоды: кнопка **Промокоды** в боте открывает Mini App со входом, одна кнопка **Применить** принимает и бонусные, и скидочные коды (скидка применяется при оплате), скидки показываются в рублях. В форме промокода суммы для кода в RUB вводятся в рублях, а минимальная сумма или максимальная скидка требуют выбрать валюту кода.
- Возврат Telegram Stars забирает то, что дал платёж: новая подписка выключается, продление теряет свой срок (и получает прежний тариф, если с тех пор ничего не менялось), пакет трафика снимается, промокод снова можно использовать. Возвраты, которые Telegram делает сам, работают так же. Покупатель получает сообщение в боте.
- Бот принимает старые ссылки подписок пользователей, перенесённых из Marzban, PasarGuard или Remnawave, а в карточке пользователя видна старая ссылка (Remnawave) или отметка, что она работает.
- Каскад: служебный вход на ноде выхода больше не занимает порт, который держит другая программа, а если порт заняли, сам переезжает на свободный. В окне каскада видно его состояние, при сбое приходит уведомление. Работает с нодами на 0.5.0.2.
- WARP: окно WARP показывает, почему проверка не проходит (нет ответа от endpoint по UDP, DNS, TLS и так далее), нода пишет причину в свой лог, а кнопка **Проверить** действительно проверяет заново. Уведомление о WARP в Telegram тоже называет причину.
- За прокси (у протокола свой адрес для прослушивания) сайт маскировки больше не меняется сам, как и порт: прокси, который выбирает подключение по имени сайта, потерял бы клиентов. Обновление выключает это там, где было включено.
- Clash-приложения (Koala Clash, Clash Verge, FlClash) называют профиль названием подписки из «Настройки → Подписка», а не брендом.

## 0.5.0.1
### en
- The installer no longer stops when nginx or Caddy holds ports 80 or 443. The protocols whose port is taken get other free ports. With a domain, it offers to add the Let's Encrypt rule to nginx or Caddy: it backs up the config, checks it and rolls back on an error. Without your consent it only shows the lines to add.
- A protocol whose port is held by another program moves to a free port by itself, on the panel's server and on nodes. You get a notice in Telegram, and subscriptions get the new port.
- Installer screen: long links wrap instead of being cut, and output from other programs no longer stays on the screen. After you finish, the full link and login are printed to copy. The password is shown on the last screen only; get a new one with `mikan reset-password`.
- Updates no longer depend on GitHub's "latest" release: servers read a signed list of releases. When a version cannot be reached directly, they go through the one in between by themselves. Settings → General has a switch for beta versions.
- **Several terms in one plan**: a plan can be sold for 7, 30 or 90 days, each with its own price in Stars and rubles (Plans → a plan → More terms). The buyer picks the term in the bot and the Mini App; limits are not multiplied, traffic resets by the plan's strategy. An invoice keeps the term and price it was made for.
- **Free trial in the bot**: pick a plan in Payments → settings, and the bot's welcome offers it once per Telegram account to people without a subscription or payments. It needs a plan with a term.
- Confirmation dialogs are no longer cut off on phones.

### ru
- Установщик больше не останавливается, если порты 80 или 443 заняты nginx или Caddy. Протоколы с занятым портом получают другие свободные порты. С доменом он предлагает сам добавить правило для Let's Encrypt в nginx или Caddy: делает копию конфига, проверяет его и откатывает при ошибке. Без вашего согласия только показывает, какие строки добавить.
- Протокол, чей порт заняла другая программа, сам переезжает на свободный порт, и на сервере панели, и на нодах. Приходит уведомление в Telegram, подписки получают новый порт.
- Экран установщика: длинные ссылки переносятся, а не обрезаются, вывод других программ больше не остаётся на экране. После завершения полная ссылка и логин печатаются для копирования. Пароль показывается только на последнем экране, новый можно получить командой `mikan reset-password`.
- Обновления больше не зависят от релиза «latest» на GitHub: серверы читают подписанный список релизов. Если до версии нельзя дойти напрямую, они сами проходят через промежуточную. В «Настройки → Основное» появился переключатель бета-версий.
- **Несколько сроков в одном тарифе**: тариф можно продавать на 7, 30 или 90 дней, у каждого срока своя цена в Stars и рублях («Тарифы → тариф → Другие сроки»). Покупатель выбирает срок в боте и Mini App, лимиты не умножаются, трафик сбрасывается по стратегии тарифа. Счёт сохраняет срок и цену, с которыми выставлен.
- **Пробный период в боте**: выберите тариф в «Платежи → настройки», и приветствие бота предложит его один раз на Telegram-аккаунт тем, у кого нет подписки и оплат. Нужен тариф со сроком.
- Диалоги подтверждения больше не обрезаются на телефонах.

## 0.5.0.0
### en
- The panel now uses PostgreSQL. The update moves all data over: subscription links, VPN keys, user IDs, counters, payments and settings stay the same. A backup is made first, and the old SQLite database stays on disk. New backups are PostgreSQL archives; old SQLite backups can still be restored.
- How to get it: on 0.4.4 or older, update to 0.4.5 first with the **Update** button (or `mikan update`). After that 0.5.0.0 arrives the usual way, by the **Update** button or the nightly auto-update.
- If the move to PostgreSQL fails, the panel stays stopped and keeps both databases; run the update again.
- Versions now have four numbers: major.minor.patch.revision.
- From 0.5 on, an update that does not come up goes back to the previous version by itself when it did not change the database schema; otherwise the panel stays stopped with its data for another try. Restoring a backup replaces the whole database.
- **Promo codes**, a new page: bonus days, extra traffic into the main limit or a traffic pool, and percent or fixed discounts on plans and traffic packages. Limits by dates, total uses, uses per person, new users or first purchase only, and chosen plans. Buyers enter a code in the Mini App; every activation is kept in the history.
- **Import from another panel**: Settings → Import moves users from Marzban, PasarGuard or Remnawave onto a chosen plan, with their traffic used, term, device limit and note. A check shows what will happen first; the import runs in the background. The old subscription links keep working once the old domain points to this panel.
- **Server alerts in Telegram** (Telegram → Infrastructure): private notices to the admin about nodes, WARP, cascade exits, protocols, autotune, the TLS certificate and updates, and a public server status in a channel. A node's public name is set in its settings; without one the node is not shown.
- **Daily database backups to the admin's Telegram chat**, encrypted with your password, at the hour you choose (Telegram → Infrastructure).
- **Five themes**: Mikan, Midnight, Ocean, Sakura and Forest, in Settings → General. The choice is kept in the browser.
- **Subscription page and apps**: a Linux tab (SlothClash, Clash Verge Rev, Hiddify), ClashFest and SlothClash among the apps, an announcement shown inside Happ, v2RayTun and ClashFest, and your brand in ClashFest and SlothClash (Settings → Subscription).
- **Prometheus metrics** at `/api/v1/metrics` with a read key; the API page (Settings → Security) shows a ready scrape job.
- A new logo: the painted mandarin in the panel, the browser tab and on the subscription page.

### ru
- Панель переходит на PostgreSQL. Обновление переносит все данные: ссылки подписок, VPN-ключи, ID пользователей, счётчики, платежи и настройки не меняются. Перед переносом делается бэкап, старая база SQLite остаётся на диске. Новые бэкапы — архивы PostgreSQL, старые SQLite-бэкапы по-прежнему можно восстановить.
- Как обновиться: на 0.4.4 и более ранних версиях сначала обновитесь до 0.4.5 кнопкой **Обновить** (или `mikan update`). После этого 0.5.0.0 придёт как обычно — кнопкой **Обновить** или ночным автообновлением.
- Если перенос на PostgreSQL не удался, панель остаётся остановленной и сохраняет обе базы; запустите обновление ещё раз.
- Версии теперь из четырёх чисел: major.minor.patch.revision.
- Начиная с 0.5 обновление, которое не поднялось, само откатывается на прежнюю версию, если не меняло схему базы; иначе панель остаётся остановленной с данными для повторной попытки. Восстановление бэкапа заменяет базу целиком.
- **Промокоды**, новая страница: бонусные дни, дополнительный трафик в основной лимит или в пул трафика, скидки в процентах или фиксированной суммой на тарифы и пакеты трафика. Ограничения по датам, общему числу активаций, активациям на человека, только для новых или для первой покупки и по тарифам. Покупатель вводит код в Mini App, все активации видны в истории.
- **Импорт из другой панели**: «Настройки → Импорт» переносит пользователей из Marzban, PasarGuard или Remnawave на выбранный тариф вместе с израсходованным трафиком, сроком, лимитом устройств и заметкой. Сначала проверка показывает, что будет, импорт идёт в фоне. Старые ссылки подписок продолжают работать, когда старый домен направлен на эту панель.
- **Уведомления о серверах в Telegram** («Telegram → Инфраструктура»): личные сообщения админу о нодах, WARP, выходах каскадов, протоколах, autotune, TLS-сертификате и обновлениях, и публичный статус серверов в канале. Публичное имя ноды задаётся в её настройках, без него нода в статусе не показывается.
- **Ежедневные бэкапы базы в Telegram-чат админа**, зашифрованные вашим паролем, в выбранный час («Telegram → Инфраструктура»).
- **Пять тем оформления**: Mikan, Midnight, Ocean, Sakura и Forest, в «Настройки → Основное». Выбор сохраняется в браузере.
- **Страница подписки и приложения**: вкладка Linux (SlothClash, Clash Verge Rev, Hiddify), ClashFest и SlothClash в списке приложений, объявление внутри Happ, v2RayTun и ClashFest и ваш бренд в ClashFest и SlothClash («Настройки → Подписка»).
- **Метрики Prometheus** на `/api/v1/metrics` по ключу на чтение; на странице API («Настройки → Безопасность») есть готовый job для сбора.
- Новый логотип: нарисованный мандарин в панели, на вкладке браузера и на странице подписки.

## 0.4.5
### en
- Prepares the move to 0.5: the panel and the mikan command understand versions with four numbers (0.5.0.0), and the command updates itself before the panel when a release needs a newer one. Nothing else changes; the database stays as it is.
- After this update, 0.5.0.0 arrives the usual way: the Update button in Settings → Updates, or the nightly automatic update. It moves the panel to PostgreSQL with a backup first.

### ru
- Подготовка к переходу на 0.5: панель и команда mikan понимают версии из четырёх чисел (0.5.0.0), а команда сама обновляется раньше панели, если релизу нужна новая. Больше ничего не меняется, база остаётся прежней.
- После этого обновления 0.5.0.0 придёт обычным путём: кнопкой «Обновить» в «Настройки → Обновления» или ночным автообновлением. Оно переведёт панель на PostgreSQL, сначала сделав бэкап.

## 0.4.4
### en
- YooKassa and CryptoBot now come from the marketplace like every other payment method. On the update the panel moves their keys into the adapters, asks the server to install the adapter that took payments (Payments shows a notice until it runs), and keeps everything working: invoices opened before the update are paid through the adapter, the notification URLs set in the YooKassa and CryptoBot dashboards stay valid, and pay buttons in old bot messages still work. Payments → Accepting payments keeps Telegram Stars and the selling switches.
- Server security: the mikan command no longer trusts any file the panel can write and never follows links in the panel's folders, so a compromised panel container cannot reach root on the host. The panel and the node each see only their own data folder, /opt/mikan/data belongs to root, and the panel's memory and both containers' processes are capped. On the first run after the update the server rewrites compose.yaml (the old one is kept as compose.yaml.old) and restarts the containers once.
- install.sh checks the signature of the release and the installer's hash before it installs anything; releases are built only from main, and every CI action is pinned to a commit.
- Updates and backups: one lock for every server operation, an update that fails rolls back the settings and, when the old version cannot start, the database too; backups are private (0700/0600), restore checks the archive and takes a snapshot first, automatic backups are rotated.
- API keys: creating one or turning on 2FA asks for the password, changing the password revokes the admin's keys (a checkbox), a full key can no longer change addresses, keys, payments or the bot, a read key does not see subscription links. Logins are counted atomically and per IPv6 /64.
- A subscription linked in the bot moves to another Telegram account only when its owner agrees; the Mini App's sign-in lasts an hour. HSTS is sent while the panel's certificate is trusted. Names that lead to internal addresses are refused as REALITY targets and as the bot's proxy.
- Node sync: a node that is down is retried with a growing pause instead of every few seconds, one bad inbound no longer stops the whole state, counters a node cannot have carried are ignored, a node starts even with broken state files, and the panel stops its workers before closing the database.
- Bot: notices and Stars payments survive a restart or a Telegram outage, the update position is kept, calls have timeouts, broadcasts are queued in batches.
- Paid payments that could not be applied are retried until they apply instead of being dropped after a week; the payments history loads in one query.
- Faster: lighter admin and subscription pages (the Mini App loads less than half the code), indexes for traffic, devices and the audit log, the subscription config is kept for a few seconds, policies go to nodes only when they change. Old traffic and audit rows are cleaned up; idle devices are forgotten after 90 days, users without a device limit get at most 50.
- Interface: forms keep what you typed when data refreshes, a failed refresh keeps the data on screen with a notice, error and 404 pages, bulk actions touch only the visible rows, contrast up to AA. New GET /api/v1/audit.

### ru
- ЮKassa и CryptoBot теперь ставятся из маркетплейса, как и остальные способы оплаты. При обновлении панель сама переносит их ключи в адаптеры, просит сервер установить адаптер того, что принимало оплату (на «Платежах» висит уведомление, пока он не запустится), и ничего не ломает: счета, открытые до обновления, оплачиваются через адаптер, адреса уведомлений в кабинетах ЮKassa и CryptoBot остаются прежними, кнопки оплаты в старых сообщениях бота работают. В «Приёме оплаты» остаются Telegram Stars и переключатели продаж.
- Безопасность сервера: команда mikan больше не доверяет файлам, которые может записать панель, и не ходит по ссылкам в её каталогах, так что взломанный контейнер панели не доберётся до root на хосте. Панель и нода видят только свои каталоги данных, /opt/mikan/data принадлежит root, у панели ограничена память, у обоих контейнеров число процессов. При первом запуске после обновления сервер перепишет compose.yaml (старый останется как compose.yaml.old) и один раз перезапустит контейнеры.
- install.sh проверяет подпись релиза и хеш установщика до установки; релизы собираются только из main, все действия CI закреплены по коммиту.
- Обновления и бэкапы: одна блокировка на все операции сервера, неудачное обновление откатывает настройки, а если старая версия не стартует, то и базу; бэкапы закрыты (0700/0600), восстановление проверяет архив и сначала делает снимок, автоматические бэкапы ротируются.
- Ключи API: создание ключа и включение 2FA спрашивают пароль, смена пароля отзывает ключи админа (есть галочка), полный ключ больше не меняет адреса, ключи, платежи и бота, ключ на чтение не видит ссылки подписок. Попытки входа считаются атомарно и по IPv6 /64.
- Подписка, привязанная в боте, переходит на другой аккаунт Telegram только с согласия владельца; вход в Mini App действует час. HSTS отдаётся, пока сертификат панели доверенный. Имена, ведущие на внутренние адреса, не принимаются как цели REALITY и прокси бота.
- Синхронизация нод: недоступную ноду панель повторяет с растущей паузой, а не каждые несколько секунд, один сломанный inbound больше не стопорит всё состояние, невозможные счётчики трафика отбрасываются, нода стартует даже с битыми файлами состояния, панель останавливает фоновые задачи до закрытия базы.
- Бот: уведомления и оплаты Stars переживают перезапуск и сбой Telegram, позиция в потоке обновлений сохраняется, у вызовов есть таймауты, рассылка идёт пачками.
- Оплаченные, но не применённые платежи повторяются, пока не применятся, а не бросаются через неделю; история платежей грузится одним запросом.
- Быстрее: админка и страница подписки легче (Mini App грузит меньше половины прежнего кода), индексы для трафика, устройств и журнала, конфиг подписки держится несколько секунд, политики уходят на ноды только при изменениях. Старые записи трафика и журнала чистятся; устройства без активности забываются через 90 дней, пользователю без лимита устройств доступно не больше 50.
- Интерфейс: формы не теряют введённое при обновлении данных, при неудачном обновлении данные остаются с пометкой, есть страницы ошибки и 404, массовые действия касаются только видимых строк, контраст до AA. Новый GET /api/v1/audit.

## 0.4.3
### en
- Protocols behind a TCP proxy (#11): a protocol's settings have "Behind a proxy (nginx, HAProxy)". "Where the node listens" picks all addresses (as before), localhost only or an IP of your own, so nginx stream or HAProxy can hold port 443 and route by SNI to protocols on 127.0.0.1:444, :445… "Address for clients", "Port for clients" and "SNI for clients" give subscriptions the proxy's endpoint instead of the node's (empty keeps them as now; with REALITY the camouflage site's domain stays the SNI). Such a protocol's port never moves on its own: automatic port moves are off and cannot be turned on, and the panel warns that an automatic camouflage site change may break SNI routing.
- The installer replaces a Docker without compose v2 (the docker.io of Ubuntu 22.04 and Debian) with Docker from get.docker.com, after asking: the interactive installer has a page for it, a plain install needs --replace-docker. Images, volumes and containers stay.
- A panel without a domain gets its Let's Encrypt IP certificate again: the request no longer puts the IP into the Common Name, which Let's Encrypt refused (badCSR).
- Payment settings that cannot be read (a busy database) are no longer replaced by the defaults and saved over yours: selling pauses until they read again. Changes on the Telegram page are saved whole or not at all.
- Traffic packages (#12): Plans → Traffic packages sells extra traffic for the main limit or a traffic pool (Stars, YooKassa, CryptoBot), valid until used up, until the period ends or for N days. The bot has "Buy more traffic" in the subscription screen, the Mini App shows packages for the subscription on screen, and a user's card lists them with "Add traffic" for a bonus or a compensation. The plan's traffic is spent first, then the packages, the one that expires sooner first; what is left carries over the traffic reset. A user or a pool that ran out works again right after a purchase, without a new link.
- Payment methods from the marketplace: Payments → "Payment methods from the marketplace" → Add lists the signed catalog of getmikan/marketplace (YooKassa and CryptoBot to start with) and installs an adapter on the server as a container of its own; its settings form, the notification URL for the provider's dashboard and the switch are on the same card. The bot and the Mini App get a pay button for it, for plans and traffic packages. The panel never trusts a provider's notification alone: it asks the adapter for the invoice and compares the amount and the currency with the payment it made. On the server: mikan addon list, install, remove. The built-in YooKassa and CryptoBot keep working as before.
- Easier to find things: Settings are split into General, Subscription, Clash rules and Security; the Telegram page into Connection, Menu and texts, Notifications and Broadcast (unsaved changes follow you between them); Plans into Plans, Traffic pools and Traffic packages. A plan's card shows its pool limits, a pool shows its protocols and its limit in each plan. Selling can be switched on right from the Payments page.
- A domain is taken only when it leads to this server: the panel's domain in Settings and a node's domain are checked with public DNS when they or the server's address change, and saving says where the domain points instead. The installer now also stops on a domain with an extra A record or an AAAA record elsewhere.
- Safer edits: a protocol's change that is refused (a busy port, a bad config) no longer leaves part of it saved. "Port is taken" is one rule everywhere (the panel, mikan inbound, the automatic moves): it now sees Hysteria2 port ranges, a cascade's relay, the panel's port and a node's command port. A node that a cascade or the bot's route to Telegram goes through is no longer deleted silently: the panel lists what uses it. Every error the panel can show has a text, and server addresses are checked by one rule in the panel and the installer.

### ru
- Подключения за TCP-прокси (#11): в настройках подключения — блок «За прокси (nginx, HAProxy)». «Где нода слушает» — все адреса (как раньше), только localhost или свой IP: так nginx stream или HAProxy держит порт 443 и раздаёт по SNI подключениям на 127.0.0.1:444, :445… «Адрес», «Порт» и «SNI для клиентов» отдают в подписке адрес прокси вместо адреса ноды (пусто — как сейчас; у REALITY SNI остаётся доменом сайта маскировки). Порт такого подключения сам не меняется: автоперенос порта выключен и не включается, а про автосмену сайта маскировки панель предупреждает — она может сбить маршрут по SNI.
- Установщик заменяет Docker без compose v2 (docker.io из Ubuntu 22.04 и Debian) на Docker с get.docker.com, но сначала спрашивает: в интерактивном установщике для этого отдельный экран, без него нужен флаг --replace-docker. Образы, тома и контейнеры остаются.
- Панель без домена снова получает сертификат Let's Encrypt на IP: в запросе больше нет IP в поле Common Name, из-за которого Let's Encrypt отказывал (badCSR).
- Настройки оплаты, которые не удалось прочитать (занятая база), больше не подменяются значениями по умолчанию и не записываются поверх ваших: продажи ставятся на паузу, пока чтение не наладится. Изменения на странице Telegram сохраняются целиком или не сохраняются вовсе.
- Пакеты трафика (#12): «Тарифы → Пакеты трафика» продают дополнительный трафик для основного лимита или пула (Stars, ЮKassa, CryptoBot) — пока не израсходован, до конца периода или на N дней. В боте в экране подписки есть «Докупить трафик», в Mini App — пакеты для открытой подписки, а в карточке пользователя — список пакетов и «Начислить трафик» для бонуса или компенсации. Сначала тратится трафик тарифа, потом пакеты, первым — тот, что раньше истекает; остаток переходит через сброс трафика. Пользователь или пул, у которых кончился трафик, снова работают сразу после покупки, без новой ссылки.
- Способы оплаты из маркетплейса: «Платежи → Способы оплаты из маркетплейса → Добавить» показывает подписанный каталог getmikan/marketplace (для начала ЮKassa и CryptoBot) и ставит адаптер на сервер отдельным контейнером; там же форма его настроек, адрес для уведомлений в кабинете платёжной системы и переключатель. В боте и Mini App у него своя кнопка оплаты — для тарифов и пакетов трафика. Уведомлению платёжной системы панель сама по себе не верит: она спрашивает адаптер о счёте и сверяет сумму и валюту со своим платежом. На сервере: mikan addon list, install, remove. Встроенные ЮKassa и CryptoBot работают как раньше.
- Проще найти нужное: «Настройки» разделены на «Основное», «Подписку», «Правила Clash» и «Безопасность»; «Telegram» — на «Подключение», «Меню и тексты», «Уведомления» и «Рассылку» (несохранённые правки не теряются при переходе); «Тарифы» — на тарифы, пулы и пакеты трафика. В карточке тарифа видны лимиты пулов, у пула — его подключения и лимит в каждом тарифе. Продажу можно включить прямо на странице «Платежи».
- Домен принимается, только если он ведёт на этот сервер: домен панели в «Настройках» и домен ноды проверяются через публичный DNS при смене домена или адреса сервера, а при ошибке видно, куда домен указывает на самом деле. Установщик тоже останавливается, если у домена есть лишняя A-запись или AAAA-запись на другой сервер.
- Надёжнее правки: отклонённое изменение подключения (занятый порт, ошибка в конфиге) больше не оставляет половину сохранённой. «Порт занят» — одно правило везде (панель, mikan inbound, автоисправления): теперь оно видит диапазоны портов Hysteria2, relay каскада, порт панели и порт команд ноды. Ноду, через которую идёт каскад или путь бота в Telegram, больше нельзя удалить молча — панель показывает, что от неё зависит. У каждой ошибки панели есть понятный текст, а адреса серверов проверяются одним правилом в панели и установщике.

## 0.4.2
### en
- ARM servers (Raspberry Pi 4 and other arm64 machines) install again: the arm64 image carried x86-64 binaries and stopped with "exec format error". The image build now fails if a binary does not match its architecture. A Raspberry Pi needs a 64-bit OS.
- API moved from the sidebar to Settings → API (old /api-docs links lead there). The page has "Download OpenAPI": openapi.json with this panel's address already in it, ready for Postman, Insomnia, Swagger UI and client generators.
- Payments warns when the bot has nothing to sell: no plan is on sale with a price for a method that takes payments, so people would only be told to message support. A button leads to Plans.
- Selling subscriptions has its own switch in Settings. Off, the bot and the Mini App sell nothing, Payments leaves the menu and plans hide their prices; invoices opened before are still applied. New panels start with it off; panels that already set up payments keep selling.
- The bot can reach Telegram through a node or a proxy, for a server where Telegram is blocked: Telegram → Way to Telegram picks Direct, Via a node (a remote node of the panel; it passes only requests to Telegram, nodes need 0.4.2) or Via a proxy (SOCKS5 or HTTP(S), the password is not shown again). The route is checked before it is saved. Connecting a bot from such a server now says Telegram is unreachable instead of "server error".
- Subscription port: Settings → Subscription port moves subscription links and the subscription page to a port of their own, such as 443 or 2053, at once and without a restart. The admin panel does not open there and its port stops showing in links; links on the panel's port keep working, so clients change nothing. The ports opened at install are one click away, those taken by a protocol are marked, and a protocol of the panel's own node can no longer take the subscription port (by hand or by the automatic port moves).
- Hysteria2 with Gecko obfuscation: the new "Hysteria2 · Gecko" protocol, or Obfuscation → Gecko in a Hysteria2 protocol's settings. Gecko cuts the QUIC handshake into padded pieces of random size, against DPI that tells QUIC by packet sizes. Only mihomo apps that name a core of 1.19.26 or later get it (an older core would fail the whole profile on it); the rest go on with plain Hysteria2, so keep one next to it. Port hopping works with it as with any Hysteria2: a port range such as 20000-30000.
- Clash rules of your own: Settings → Clash rules takes one rule per line (DOMAIN-SUFFIX, GEOSITE, IP-CIDR, PROCESS-NAME and more, to DIRECT, REJECT, PROXY or a subscription group). They go before the routing mode in every Clash profile; the panel's and the nodes' addresses still go direct. Each line is checked on save and a mistake names its line, so a typo never breaks clients' profiles; the rule types an older mihomo core lacks reach only apps that name a core with them. Example rules are one click away.
- Own TLS certificates (#9): Settings → Panel certificate → Own certificate takes a chain and its key (files or pasted) instead of Let's Encrypt, so port 80 is no longer needed: a DNS wildcard from certbot, a Cloudflare Origin certificate or your own CA's. Nodes → Certificate does the same for a node's Hysteria2, TUIC, AnyTLS and TrustTunnel; a publicly trusted one goes to clients without a pin, so renewing it breaks nothing. On the server, `mikan cert set --cert fullchain.pem --key privkey.pem [--node N]` fits a certbot or acme.sh renewal hook, and a renewed file is served without a restart (at once, or within half a minute). The key never comes back from the panel; an expired certificate falls back to the automatic one and says so.

### ru
- Установка на ARM-серверах (Raspberry Pi 4 и другие arm64) снова работает: в arm64-образе лежали бинарники для x86-64, и установка падала с «exec format error». Теперь сборка образа падает, если бинарник не под его архитектуру. Raspberry Pi нужна 64-битная ОС.
- Раздел API переехал из бокового меню в «Настройки → API» (старые ссылки /api-docs ведут туда). На странице есть «Скачать OpenAPI»: openapi.json с уже прописанным адресом этой панели — для Postman, Insomnia, Swagger UI и генераторов клиентов.
- «Платежи» предупреждают, когда боту нечего продавать: нет тарифа «В продаже» с ценой для способа, который принимает оплату, — люди увидят только «напишите в поддержку». Кнопка ведёт в «Тарифы».
- У продажи подписок свой переключатель в «Настройках». Выключено — бот и Mini App ничего не продают, «Платежи» пропадают из меню, а тарифы прячут цены; счета, открытые раньше, всё равно засчитываются. На новых панелях продажи выключены; панели, где оплату уже настроили, продолжают продавать.
- Бот может ходить в Telegram через ноду или прокси — для сервера, где Telegram заблокирован: «Telegram → Связь с Telegram» — «Напрямую», «Через ноду» (удалённая нода панели; пропускает только запросы к Telegram, нужна нода 0.4.2) или «Через прокси» (SOCKS5 или HTTP(S), пароль больше не показывается). Путь проверяется перед сохранением. Подключение бота с такого сервера теперь пишет, что нет связи с Telegram, а не «Ошибка сервера».
- Порт подписки: «Настройки → Порт подписки» переносит ссылки подписок и страницу подписки на отдельный порт, например 443 или 2053, — сразу и без перезапуска. Админка на нём не открывается, а её порт больше не виден в ссылках; старые ссылки на порту панели продолжают работать, клиентам ничего менять не нужно. Порты, открытые при установке, выбираются в один клик, занятые подключениями помечены, а подключения своей ноды больше не могут занять порт подписки — ни вручную, ни автоподбором.
- Hysteria2 с обфускацией Gecko: новый протокол «Hysteria2 · Gecko» или «Обфускация → Gecko» в настройках Hysteria2. Gecko режет рукопожатие QUIC на куски случайного размера с добивкой — против DPI, который узнаёт QUIC по размерам пакетов. Его получают только приложения на ядре mihomo 1.19.26+, которые сообщают версию ядра (старое ядро не загрузило бы весь профиль); остальным приходит обычный Hysteria2, поэтому держите его рядом. Порт-хоппинг работает как у любого Hysteria2: диапазон портов вроде 20000-30000.
- Свои правила Clash: «Настройки → Правила Clash» — по правилу в строке (DOMAIN-SUFFIX, GEOSITE, IP-CIDR, PROCESS-NAME и другие; куда — DIRECT, REJECT, PROXY или группа подписки). Они встают перед режимом маршрутизации в каждом Clash-профиле; адреса панели и нод по-прежнему идут напрямую. Каждая строка проверяется при сохранении, ошибка называет номер строки — опечатка не сломает профиль у клиентов; типы правил, которых нет в старом ядре mihomo, получают только приложения, сообщающие версию ядра. Готовые примеры добавляются в один клик.
- Свои TLS-сертификаты (#9): «Настройки → Сертификат панели → Свой сертификат» принимает цепочку и ключ (файлами или текстом) вместо Let's Encrypt — порт 80 больше не нужен: wildcard от certbot по DNS, Cloudflare Origin или сертификат вашего центра. «Ноды → Сертификат» делает то же для Hysteria2, TUIC, AnyTLS и TrustTunnel ноды; публично доверенный уходит клиентам без пина, и его продление ничего не ломает. На сервере `mikan cert set --cert fullchain.pem --key privkey.pem [--node N]` подходит для хука продления certbot или acme.sh, а обновлённый файл подхватывается без перезапуска (сразу или в течение полуминуты). Ключ из панели никогда не отдаётся; истёкший сертификат сменяется автоматическим, и панель об этом пишет.

## 0.4.1
### en
- Traffic pools (#6): chosen protocols can count to a pool with its own limit, apart from the main traffic — a WL node at 100 GB a month while Germany and Estonia stay unlimited, in one subscription. Make pools on the Plans page, put a protocol into one in its settings, give the pool a limit in the plan or per user. When a pool runs out only its protocols stop (and leave the subscription until the reset); everything else keeps working, and the other way round. Pools reset with the main traffic; the user card, the subscription page and the bot show each pool.
- Server cascades: a protocol can send its traffic out through another node of the panel — client → node A → node B → internet, so sites see B's address while clients connect to A. Pick "Way out: Via a node" in a protocol's settings; the panel opens a hidden relay on the exit node by itself, with a key per source node. Chains of three or more servers work too (Nodes → Cascade sets where a node sends other nodes' traffic next: direct, its WARP or one more node), loops are refused, and WARP is not needed. Traffic is counted once, on the first node; when the exit node is down the traffic does not fall back to the first node's address. Nodes → Cascade shows the address sites see through each chain.
- TLS fingerprints: besides the list, "Own…" takes any uTLS profile name (lowercase letters, digits, _), such as chrome120 or randomizednoalpn, in Settings and in a protocol's settings.
- The installer no longer stops at "Package manager: busy" on Debian 12: without the psmisc package it took the always-running unattended-upgrades helper for an apt run and gave up after 10 minutes. It now waits only while apt or dpkg really holds its locks, and names the process it waits for.

### ru
- Пулы трафика (#6): часть подключений может считаться в пул со своим лимитом, отдельно от основного трафика — WL-нода на 100 ГБ в месяц, а Германия и Эстония без лимита, в одной подписке. Пулы создаются на странице «Тарифы», подключение добавляется в пул в своих настройках, лимит пула задаётся в тарифе или у пользователя. Когда пул кончился, перестают работать только его подключения (и до сброса пропадают из подписки), остальное работает — и наоборот. Пулы сбрасываются вместе с основным трафиком; карточка пользователя, страница подписки и бот показывают каждый пул.
- Каскад серверов: подключение может выпускать трафик через другую ноду панели — клиент → нода A → нода B → интернет, сайты видят адрес B, а клиенты подключаются к A. В настройках подключения выберите «Выход в интернет: Через ноду»; служебный вход на ноде выхода панель откроет сама, с отдельным ключом для каждой ноды. Работают и цепочки из трёх и более серверов («Ноды → Каскад»: куда нода выпускает трафик других нод — напрямую, через свой WARP или дальше через ещё одну ноду), петли панель не даст сохранить, WARP не обязателен. Трафик считается один раз, на первой ноде; если нода выхода недоступна, трафик не уходит с адреса первой ноды. «Ноды → Каскад» показывает, какой адрес видят сайты через каждую цепочку.
- TLS-отпечатки: кроме списка есть «Своё…» — любое имя профиля uTLS (латиница в нижнем регистре, цифры, _), например chrome120 или randomizednoalpn, в «Настройках» и в настройках подключения.
- Установщик больше не останавливается на «Package manager: busy» на Debian 12: без пакета psmisc он принимал постоянно запущенный фоновый процесс unattended-upgrades за работу apt и сдавался через 10 минут. Теперь он ждёт, только пока apt или dpkg действительно держат свои блокировки, и пишет, какой процесс ждёт.

## 0.4.0
### en
- Pick the TLS fingerprint clients send: Settings → Subscription sets the default for all protocols, and a protocol's settings can choose its own (Chrome, Firefox, Safari, iOS, Android, Edge, 360, QQ or a random one). Links (`fp=`) and Clash profiles (`client-fingerprint`) follow the choice; Hysteria2 and TUIC have no such fingerprint.
- API keys and an API reference: the new API page makes keys for scripts and integrations (`Authorization: Bearer`, read-only or full access, an optional expiry, revocable) and lists every method with its parameters, responses, curl examples and a "Try it" button for GET requests.
- Selling subscriptions: mark a plan "On sale" with a price in Telegram Stars and/or rubles, turn payment methods on in the new Payments section (Telegram Stars needs only the bot; YooKassa for cards and SBP; CryptoBot for crypto), and people buy or renew in the bot and the Mini App. The panel creates or renews the subscription as soon as the provider confirms the payment and the bot sends the link. A renewal adds the plan's term after the current one and, unless switched off in Payments, starts a new traffic period. Payments has the history and Stars refunds.
- Cloudflare WARP as a way out for chosen protocols (#4): Nodes → WARP registers a free account in one click (a WARP+ key is optional) or takes your own WireGuard config. A protocol's settings pick "Way out: WARP", and a list of domains and networks goes through WARP for every protocol of the node; the rest goes direct. When WARP is down its traffic does not fall back to the server's own address. The node shows the address sites see through WARP.

### ru
- Выбор TLS-отпечатка клиентов: в «Настройки → Подписка» — общий для всех протоколов, в настройках протокола — свой (Chrome, Firefox, Safari, iOS, Android, Edge, 360, QQ или случайный). Ссылки (`fp=`) и Clash-профили (`client-fingerprint`) берут выбранный; у Hysteria2 и TUIC такого отпечатка нет.
- Ключи API и справочник: в новом разделе «API» создаются ключи для скриптов и интеграций (`Authorization: Bearer`, только чтение или полный доступ, срок по желанию, отзыв), а все методы описаны с параметрами, ответами, примерами curl и кнопкой «Выполнить» для GET-запросов.
- Продажа подписок: отметьте тариф «В продаже» с ценой в Telegram Stars и/или рублях, включите способы оплаты в новом разделе «Платежи» (Telegram Stars — нужен только бот; ЮKassa — карты и СБП; CryptoBot — криптовалюта), и люди покупают и продлевают подписку в боте и Mini App. Панель создаёт или продлевает подписку, как только провайдер подтвердил оплату, а бот присылает ссылку. Продление добавляет срок тарифа после текущего и, если не выключено в «Платежах», начинает новый период трафика. В «Платежах» — история и возврат Stars.
- Cloudflare WARP как выход для выбранных подключений (#4): «Ноды → WARP» регистрирует бесплатный аккаунт в один клик (ключ WARP+ — по желанию) или принимает свой WireGuard-конфиг. В настройках подключения выбирается «Выход в интернет: WARP», а список доменов и сетей идёт через WARP у всех подключений ноды; остальное — напрямую. Если WARP недоступен, его трафик не уходит с адреса сервера. Нода показывает адрес, который видят сайты через WARP.

## 0.3.9
### en
- The panel has a default language, picked at install: the admin panel and the subscription page open in it until a visitor picks their own, and default names (tariffs, the auto-select group, the bot's menu) are in it. Settings → Default language changes it; "Browser language" keeps the old behaviour.
- The server's command line (`mikan admin …`) is in English.
- A node joins with one command that installs everything from the latest release; the Nodes page shows it with the join key.
- A new installer and server menu in the terminal. First the panel's language, then checks of the server and of the domain's DNS, REALITY sites next to the server, and the admin's login with a QR code. Later runs of `mikan` open a menu: status, updates, logs, access, REALITY sites, nodes, backups.
- Releases come from GitHub: the image from GitHub Packages, trusted through a signed manifest. Updates back up first and go back when the new version does not start.
- The panel looks for a new release once a day and shows what changed. Settings → Updates installs it with a button or turns on automatic updates at night; a badge in the sidebar tells when one is out.

### ru
- У панели есть язык по умолчанию, его выбирают при установке: админка и страница подписки открываются на нём, пока человек не выбрал свой, и на нём же названия по умолчанию (тарифы, группа автовыбора, меню бота). Меняется в «Настройки → Язык по умолчанию»; «Как в браузере» — прежнее поведение.
- Серверные команды (`mikan admin …`) — на английском.
- Нода подключается одной командой, которая ставит всё из последнего релиза; страница «Ноды» показывает её вместе с ключом.
- Новый установщик и меню сервера в терминале. Сначала язык панели, потом проверки сервера и DNS домена, сайты REALITY рядом с сервером и вход администратора с QR-кодом. Повторный запуск `mikan` открывает меню: состояние, обновления, логи, доступ, сайты REALITY, ноды, бэкапы.
- Релизы приходят с GitHub: образ из GitHub Packages, доверие через подписанный манифест. Обновление сначала делает бэкап и откатывается, если новая версия не запустилась.
- Панель раз в сутки проверяет новые релизы и показывает, что изменилось. «Настройки → Обновления» ставят релиз по кнопке или включают автообновление ночью; значок в боковой панели подскажет, когда вышла новая версия.

## 0.3.8
### en
- The Telegram tab of the admin panel animates like the others: cards rise in turn, the unsaved-changes bar slides in and out, menu buttons slide to their new place.

### ru
- Вкладка Telegram в админке анимирована как остальные: карточки выезжают по очереди, плашка несохранённых изменений выезжает и уезжает, кнопки меню плавно переставляются.

## 0.3.7
### en
- The Telegram bot sends through a queue within Telegram's limits: replies first, then notices, then broadcasts; fast taps show the last screen; flood waits are waited out.
- Notices at night (22:00–9:00 Moscow time) arrive silently; broadcasts show their progress.
- New "dawn" background in the panel.
- The Mini App button next to the chat's input field is one word, so the field is not pushed out on phones.
- A REALITY target given by IP shows and checks its site name (SNI).

### ru
- Telegram-бот отправляет сообщения через очередь в рамках лимитов Telegram: сначала ответы, потом уведомления, потом рассылки; при быстрых нажатиях виден последний экран; флуд-ожидания выдерживаются.
- Уведомления ночью (22:00–9:00 МСК) приходят без звука; у рассылки виден прогресс.
- Новый фон панели «Рассвет».
- Кнопка Mini App у поля ввода — одно слово, поле больше не пропадает на телефонах.
- У цели REALITY по IP видно и проверяется имя сайта (SNI).

## 0.3.6
### en
- Telegram bot for subscribers with a menu builder in the panel, notifications and broadcasts.
- The subscription page opens as a Telegram Mini App.

### ru
- Telegram-бот для подписчиков с конструктором меню в панели, уведомлениями и рассылками.
- Страница подписки открывается как Mini App в Telegram.

## 0.3.5
### en
- New protocols: TrustTunnel, ShadowQUIC, Mieru; shared-key Shadowsocks-2022, Sudoku, Snell.
- Subscriptions give every app only the protocols it can run.

### ru
- Новые протоколы: TrustTunnel, ShadowQUIC, Mieru; с общим ключом — Shadowsocks-2022, Sudoku, Snell.
- Подписка отдаёт каждому приложению только те протоколы, которые оно умеет.

## 0.3.4
### en
- Automatic moves judge a port by the devices that reached it before; no more false "devices cannot connect".

### ru
- Автоподбор судит о порте по устройствам, которые до него раньше доходили; ложное «не доходят устройства» ушло.

## 0.3.3
### en
- Billing days and device binding against key sharing.
- VLESS with post-quantum encryption (VLESS PQ).

### ru
- День оплаты и привязка к устройствам против перепродажи ключа.
- VLESS с постквантовым шифрованием (VLESS PQ).
