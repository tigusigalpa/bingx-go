# BingX API audit — Q4 2026 (v2.7.0)

Проверено 2027-01-01. Период: 2026-10-01–2026-12-31. В доступном snapshot — **87 записей**, последняя от 2026-12-30; записей от 31 декабря не обнаружено. Это аудит опубликованного changelog и текущих контрактов, не обещание обнаружить неопубликованные серверные изменения.

Исходный SDK: `351100af4032a20d142eb900b4782316f4937f23`, совпадал с remote main. Коммит `context7` менял только context7.json; предшествующий API-код — v2.6.1. Изменения ниже вошли в v2.7.0; аудит и тестирование проводились без обращений к реальным аккаунтам или торговым endpoint.

## Источники и пределы проверки

- [Официальный changelog](https://developers.bingx.com/api-docs/?id=changelog&view=docs).
- Endpoint-specific контракты из [официального документационного bundle](https://developers.bingx.com/assets/index-CSWLGaTJ.js), SHA-256 `43744775cb2f379629c111e2bbe0d5191e4923ccff37482086bf1147fb957d82`.
- [OpenAPI 3.0](https://developers.bingx.com/openapi.json), SHA-256 `34412874cf6df4401d3d3c3da7a6ec39c3704b0ccdbb19337d0ebe0807cf5ee1`. Сверялись метод, расположение параметров, auth, обязательность и пример ответа. При конфликте описание параметра не заменяет явное ограничение в endpoint body.
- Старое [GitHub Pages зеркало](https://bingx-api.github.io/docs/) сейчас перенаправляет на новый сайт. `/llms.txt` вернул Cloudflare block; обход не предпринимался.
- [Documentation fixture](../services/testdata/contracts/q4-2026.documentation.json) фиксирует проверенные факты и digest. [Synthetic fixture](../services/testdata/contracts/q4-2026.synthetic.json) и frames в тестах придуманы по форме документации, **не live captures**. Скачанный JavaScript не исполнялся.

Основная проверка — httptest и изолированные transports. Реальные write/account API, ордера, отмены и реальные ключи не использовались. Тесты не доказывают серверную доступность, права конкретного аккаунта, полноту исторического источника или исполнение ордера.

## Изменения SDK и миграция

| Ключ | Контракт / до → после | Проверка |
| --- | --- | --- |
| AUTH | Все запросы подписывались → точный allowlist проверенных public GET не посылает API key, source key или signature и не генерирует лишний timestamp. Неизвестные routes сохраняют signed policy; chart API не объявлен публичным по префиксу. | `TestQ4PublicPolicyAllRoutes`, `TestQ4ContractsThroughClient` |
| CHART | Методов не было → `Market().GetChartSymbols`, `GetLiquidationHeatmap`, `GetLiquidationLevels`, `GetOpenInterestHistoryChart`, `GetLiquidationStatistics`, `GetLongShortRatioHistory`. Это **signed read-only** API. | root contract table + HMAC |
| OI | Не были описаны разные единицы → realtime Swap OI — quote notional; Coin-M — base asset; chart history `openInterest` — base quantity, `openInterestValue` — quote notional. SDK ничего не домножает и сохраняет строки. Старый `GetOpenInterestHistory` не перенаправляется: v1 принимает `interval`, не legacy limit/startTime/endTime. | root `oi-history`; `GetOpenInterestHistoryChartRaw` |
| SCHEDULE | Метода не было → public `GetTradingSchedule(*symbol)`, без auth. Это 7 полных календарных дней от полуночи UTC+8, не 168 часов от запроса. Custom range отсутствует; sessions `[startTime,endTime)`, REGULAR не гарантирует доступность торгов. | root `schedule` |
| REPORT | Не было Activity/Agent/Signal сервисов → новые root accessors. Activity сохраняет `data.activityCenterInfoVos`, Agent — `list/total/currentAgentUid`, включая total при пустой странице. Signal `signalType` и `orderType` независимы; POST использует query по OpenAPI, не переписывая legacy write-body policy. | root `activity/public-activity/agent/signal`, exact numeric-ID raw replay |
| CURRENCY | Валюту нельзя было задать → `GetBalanceWithCurrency`, `GetPositionsWithCurrency`, `GetOpenOrdersWithCurrency`; nil оставляет фильтр отсутствующим. Новый openOrders helper не отправляет недокументированный limit. Старые сигнатуры сохранены. | root currency cases |
| FILL | Отдельного current fillHistory helper не было → `FillHistoryQuery` и map/raw методы: `pageIndex/pageSize`, `startTs/endTs`, optional currency/orderId, без lastFillId. Нет автоматического обхода страниц. | root `fill-history`, cancellation/validation |
| OCO | Не было helper → `SpotTrade().GetOpenOCOOrders(pageIndex,pageSize)`, сохраняющий `data` как direct array либо empty object, без фиктивной page wrapper. | root `oco-list/oco-empty` |
| CANDLE | Точные bytes уже доступны → добавлены совместимые timezone helpers для Swap/mark-price/Coin-M. Mark-price — array of objects со string OHLC/volume; границы включительны, `1M` календарный. Нет искусственного признака finality. | root candle cases + existing raw tests |
| ID | Spot identifier helpers отправляли legacy ID/IDs → canonical `clientOrderId/clientOrderIds/cancelClientOrderId`; `newClientOrderId` сохранён там, где он документирован. Значения IDs не lower-case преобразуются SDK; response aliases не нормализуются. | root spot query/cancel/batch + existing spot tests |
| MARGIN | `ChangeMarginType` отклонял SEPARATE_ISOLATED → принимает три документированных режима; Separate Cross по-прежнему отвергается. Legacy `sopt` constant сохранён, но account overview нормализует его в `spot`; доступен новый `AccountTypeSpot`. | root margin/account-type, `TestChangeMarginType` |
| ERROR | 100410/109429 были generic → `RateLimitException` с реальным Code; 100413/100419/100421 — AuthenticationException. Другие бизнес-коды остаются ошибками с исходным APICode; нет автоматического retry/ремапа пользовательского msg. | `TestQ4BusinessErrorsNeverRetryWrite` |
| ROOT | Не было current permission helpers → `Account().GetAPIKeyPermissions/GetAPIRestrictions`, bare-root object, без фиктивного data wrapper; пустой/неверный объект отклоняется. Legacy GetAccountPermissions route оставлен deprecated. | root permissions; `TestQ4BarePermissionsFailClosed` |
| VST | Demo stream-фабрики выбирали live → dedicated VST WS URL, независимый `WithWebSocketURL`; listenKey экранируется и объединяется с existing query. Live defaults сохранены. | `TestQ4DemoStreamFactories`, WS endpoint construction |
| WS | TRADE_UPDATE попадал в unknown → отдельный per-fill `OnTradeUpdate` и label trade. `OnOrderUpdate` остаётся cumulative/status. `t`, `li`, pa/iw и zero positions не конвертируются. | `TestQ4WireEventsAndPrecision` |
| RETRY | Примеры советовали generic 5s/линейные retries → code-aware, bounded, caller-owned read policy; никакого автоматического повторения write/order. | README, skill.md, business-error call count |
| DOC | Новые FAQ/enum/пример/error labels сами по себе не требуют переписывать generic maps или добавлять новые исключения для каждого бизнес-кода. Они классифицированы в реестре ниже. | review сохранённых passthrough-контрактов |

Новые map helpers сохраняют соглашение legacy `Request` с background context и float64 для JSON numbers. Для точных numeric int64 UID/activity IDs используйте новые Agent/Activity Raw helpers, typed decode или `Decoder.UseNumber`. Строковые цены/количества остаются строками. Для остальных новых map helpers cancellable exact-byte запрос доступен через существующий `GetHTTPClient().RequestRaw(ctx, method, route, params)`; самостоятельного Raw counterpart у каждого helper нет.

## Ограничения, которые нельзя скрыть адаптацией

- **Trades:** `/openApi/swap/v1/market/historicalTrades` body прямо предупреждает: fromId сейчас не действует, доступно до 1000 последних trades (default limit 500). Текст параметра обещает стартовый ID, но это не доказательство работающей пагинации. Новый backfill-wrapper не добавлен; legacy aggTrades не подменён.
- **Funding:** settled history подтверждена; сортировка fundingTime descending, без selectors — последние 100 записей. Это не доказывает непрерывное полное покрытие диапазона и включение границ.
- **FillHistory:** доступное окно 7 дней, cap 1000 записей; start может быть молча обрезан retention. `(startTs,endTs]`, а не income/export `[startTime,endTime)` с секундной точностью. QuoteQty округляется отдельно; не восстанавливать его обязательно как formatted qty × price и не домножать на contract size. Для 8–30 дней документация отсылает к allFillOrders. ID исполнения не равен бизнес-транзакции income.tradeId/tranId.
- **Client IDs:** Spot query/cancel/cancelReplace по clientOrderId ограничены двумя часами; сохраняйте системный orderId. USDT-M сервер нормализует custom IDs в lower case; SDK не меняет пользовательский текст заранее.
- **VST:** shared live/VST keys не означают отдельный VST-only permission toggle. AssetMode на VST может быть HTTP 404. UID, userId и shortUid — разные идентификаторы; не подменять один другим. Test-order validation не гарантирует принятие настоящего ордера.
- **Лимиты:** 100410 — 300s block данного endpoint по IP/UID; Retry-After — seconds, X-RateLimit-Requests-Expire — epoch ms. 109429 — stop-and-fix circuit breaker. TradingRules — 5/10s/IP. Paused/offline/nonexistent 109415/109418/109425 — не повод повторять неизменный write. Системные 106551/109500 не дают SDK права безопасно воспроизвести ордер. 104103 при смене position mode, cancellation-rate ограничения и неподдержанный Separate Cross остаются явными business failures.
- **Устаревшие routes:** наличие legacy helper не доказывает актуальную серверную поддержку. Помимо отдельно помеченных OI/permissions, вне Q4 не переписывались все исторические `market/*`, copy-trading и account aliases. Это не полная live-сертификация всех 260+ SDK методов. При несовпадении route с current docs нужен отдельный migration contract, а не угадывание нового endpoint.

## WebSocket recovery contract (29 декабря)

SDK — транспорт/callback layer, не order-book reducer и не completeness oracle. Инициализировать книгу можно только по фактически полученному `action=all` **активного соединения**; pre-snapshot updates отбрасываются приложением. Snapshot до 1024 уровней с каждой стороны заменяет книгу; update заменяет абсолютное количество, zero удаляет уровень. N→N+1 описывает steady state, но startup duplicates и reset при reconnect допустимы. Нет predecessor ID/range/checksum. Swap REST depth не содержит lastUpdateId и с WS sequence не склеивается. После gap/rollback/drop/parse failure пересоздайте connection, подпишитесь и дождитесь фактического snapshot; три cached frames или increasing IDs не доказывают completeness. Автоматического reconnect у SDK нет.

`TRADE_UPDATE.o.X=FILLED` относится к fill и не завершает parent order. ACCOUNT_UPDATE.pa: Swap — base coin, Coin-M — contracts; iw/zero positions сохраняются. Kline `data[].T` — open time; rollover обновляет предыдущую свечу, но отсутствие нового frame не даёт права таймером синтезировать final candle. Legacy OnMessage превращает numeric IDs в float64; raw+UseNumber необходимы для lastUpdateId >2^53.

## Проверки

Контрактные тесты проходят через основной `bingx.NewClient` и реальные loopback HTTP/WS запросы; HMAC проверяется независимо. Большие numeric UID и sequence IDs проверяются без потери точности через raw. Старые validation-тесты Account/Trade/Contract переведены с обращений к api.test.com на изолированный transport. go.mod/go.sum не менялись. Итоговые команды и результаты приведены в сообщении задачи; отсутствие live-проверок не скрывается.

| Проверка | Результат |
| --- | --- |
| `go test ./...` на Go 1.21.13 и Go 1.27.4, Windows/amd64 | Passed |
| `go test -race ./... -count=1 -timeout=4m` | Passed |
| `go vet ./...`, `go build ./...`, `go mod verify` | Passed; modules verified |
| `golangci-lint run --timeout=5m` (local 2.15.0) | 0 issues |
| `gofmt -l .`, `git diff --check` | Без замечаний |
| Coverage с `-coverpkg=./...` для cross-package entry-point tests | 138/138 statements в изменённых coverage blocks выполнены. Это локальная block-оценка, **не Codecov patch coverage и не 100% всего SDK**. CI coverage-конфигурация не менялась; сравнение с coverage предыдущего commit не выполнялось. |
| Continuity skill | Python quick_validate недоступен без PyYAML; scalar frontmatter и локальные ссылки проверены отдельной fallback-проверкой. |
| Реальная биржа / аккаунты / writes | Не запускались; только documentation + synthetic/offline |

## Реестр всех записей changelog

Ключи отсылают к before/after и тестам выше. Повторные common-error refresh и FAQ зарегистрированы отдельно по дате, но не выданы за новые SDK endpoints.

| № | Дата | API path / раздел changelog | Классификация | Before → after / tests |
| --- | --- | --- | --- | --- |
| 1 | 2026-12-30 | All REST API Docs (Per-Endpoint Common Error Codes) | Документация; без нового endpoint | DOC |
| 2 | 2026-12-29 | USDT-M WebSocket Incremental Depth / Cookbook / FAQ ({symbol}@incrDepth / cookbook-orderbook / sign-faq) | Protocol/pass-through; без обещания completeness | WS |
| 3 | 2026-12-29 | Perpetual Position Mode / Cancel-Rate Rule / Coin-M Leverage / FAQ | Enums/валидация; совместимая коррекция | MARGIN, ERROR |
| 4 | 2026-12-29 | All REST API Docs (Per-Endpoint Common Error Codes) | Документация; без нового endpoint | DOC |
| 5 | 2026-12-28 | Rate Limit / Error Code 100410 / FAQ | Codes/backoff; без auto-write retry | ERROR, RETRY |
| 6 | 2026-12-28 | Perpetual Order / Margin Mode / Error 101414 / FAQ | Enums/валидация; совместимая коррекция | MARGIN, ERROR |
| 7 | 2026-12-28 | FAQ (/docs/sign-auth/sign-faq) | Документация/правила приложения; без глобальной переделки | DOC |
| 8 | 2026-12-28 | All REST API Docs (Per-Endpoint Common Error Codes) | Документация; без нового endpoint | DOC |
| 9 | 2026-12-28 | Perpetual Open Interest & History (swap/v2/quote/openInterest · swap/v1/openInterest/history · sign-faq) | Новый контракт / уточнение единиц | OI |
| 10 | 2026-12-27 | Open Interest / Error Codes / FAQ (openInterest · 109403/101414 · sign-faq) | Новый контракт / уточнение единиц | OI |
| 11 | 2026-12-27 | All REST API Docs (Per-Endpoint Common Error Codes) | Документация; без нового endpoint | DOC |
| 12 | 2026-12-26 | Coin-M K-line Docs & FAQ (cswap/v1/market/klines · sign-faq) | Документация; timezone helpers | CANDLE |
| 13 | 2026-12-26 | All REST API Docs (Per-Endpoint Common Error Codes) | Документация; без нового endpoint | DOC |
| 14 | 2026-12-26 | Error Code Reference (/docs/sign-auth/error-codes) | Документация кодов; generic passthrough сохранён | ERROR, DOC |
| 15 | 2026-12-25 | All REST API Docs (Per-Endpoint Common Error Codes) | Документация; без нового endpoint | DOC |
| 16 | 2026-12-25 | FAQ & Cookbooks (/docs/sign-auth/sign-faq · cookbook-vst-demo) | Документация/правила приложения; без глобальной переделки | DOC |
| 17 | 2026-12-24 | Rate Limits & FAQ (/docs/rate-limit · /docs/sign-auth/sign-faq) | Codes/backoff; без auto-write retry | ERROR, RETRY |
| 18 | 2026-12-24 | VST Demo Guide & USDT-M K-Lines Doc (cookbook-vst-demo · swap/v3/quote/klines) | Документация; timezone helpers | CANDLE |
| 19 | 2026-12-24 | USDT-M Perpetual Order Docs & FAQ (swap/v2/trade/order · batchOrders · sign-faq) | Документация/правила приложения; без глобальной переделки | DOC |
| 20 | 2026-12-24 | Spot Query Order Details (GET /openApi/spot/v1/trade/query) | Canonical keys и окно ID | ID |
| 21 | 2026-12-24 | All REST API Docs (Per-Endpoint Common Error Codes) | Документация; без нового endpoint | DOC |
| 22 | 2026-12-24 | Error Code Reference (/docs/sign-auth/error-codes) | Документация кодов; generic passthrough сохранён | ERROR, DOC |
| 23 | 2026-12-24 | FAQ (/docs/sign-auth/sign-faq) | Документация/правила приложения; без глобальной переделки | DOC |
| 24 | 2026-12-24 | FAQ (/docs/sign-auth/sign-faq) | Документация/правила приложения; без глобальной переделки | DOC |
| 25 | 2026-12-23 | USDT-M Perpetual Trigger Order Query & Cancel APIs (swap/v2/trade/order · openOrder · openOrders · DELETE order) | Server fields/enums; passthrough | ID, DOC |
| 26 | 2026-12-23 | USDT-M Perpetual API Error Messages & Codes (swap/v2 · swap/v3) | Codes/backoff; без auto-write retry | ERROR, RETRY |
| 27 | 2026-12-23 | All REST API Docs (Per-Endpoint Common Error Codes) | Документация; без нового endpoint | DOC |
| 28 | 2026-12-22 | FAQ (/docs/sign-auth/sign-faq) | Документация/правила приложения; без глобальной переделки | DOC |
| 29 | 2026-12-22 | All REST API Docs (Per-Endpoint Common Error Codes) | Документация; без нового endpoint | DOC |
| 30 | 2026-12-22 | Error Code Reference (/docs/sign-auth/error-codes) | Документация кодов; generic passthrough сохранён | ERROR, DOC |
| 31 | 2026-12-21 | Spot OCO Open Orders & Perpetual WS K-Line Docs (spot/v1/oco/openOrderList / swap-ws-kline / sign-faq) | Protocol/pass-through; без обещания completeness | WS, OCO |
| 32 | 2026-12-21 | FAQ & Account Docs (sign-faq / account/v1/uid / user/balance) | Документация/правила приложения; без глобальной переделки | DOC |
| 33 | 2026-12-21 | USDT-M Perpetual WebSocket Incremental Depth ({symbol}@incrDepth) | Protocol/pass-through; без обещания completeness | WS |
| 34 | 2026-12-21 | FAQ & Endpoint Docs (sign-faq / user/income / agent) | Документация/правила приложения; без глобальной переделки | DOC |
| 35 | 2026-12-21 | All REST API Docs (Per-Endpoint Common Error Codes) | Документация; без нового endpoint | DOC |
| 36 | 2026-12-21 | Error Code Reference (/docs/sign-auth/error-codes) | Документация кодов; generic passthrough сохранён | ERROR, DOC |
| 37 | 2026-12-20 | FAQ (/docs/sign-auth/sign-faq) | Документация/правила приложения; без глобальной переделки | DOC |
| 38 | 2026-12-20 | Error Code Reference (/docs/sign-auth/error-codes) | Документация кодов; generic passthrough сохранён | ERROR, DOC |
| 39 | 2026-12-20 | All REST API Docs (Per-Endpoint Common Error Codes) | Документация; без нового endpoint | DOC |
| 40 | 2026-12-19 | FAQ (/docs/sign-auth/sign-faq) | Документация/правила приложения; без глобальной переделки | DOC |
| 41 | 2026-12-19 | All REST API Docs (Per-Endpoint Common Error Codes) | Документация; без нового endpoint | DOC |
| 42 | 2026-12-19 | Error Code Reference (/docs/sign-auth/error-codes) | Документация кодов; generic passthrough сохранён | ERROR, DOC |
| 43 | 2026-12-18 | All REST API Docs (Per-Endpoint Common Error Codes) | Документация; без нового endpoint | DOC |
| 44 | 2026-12-18 | Error Code Reference (/docs/sign-auth/error-codes) | Документация кодов; generic passthrough сохранён | ERROR, DOC |
| 45 | 2026-12-17 | All REST API Docs (Per-Endpoint Common Error Codes) | Документация; без нового endpoint | DOC |
| 46 | 2026-12-16 | Developer Experience Upgrade (Cookbooks / Signature Debugger / Copy for AI / OpenAPI & Postman / Bilingual Parity) | Документация/правила приложения; без глобальной переделки | DOC |
| 47 | 2026-12-16 | Error Code 109429 Continuous-Error Circuit Breaker Guide (Error Codes / Rate Limits / FAQ / Examples) | Codes/backoff; без auto-write retry | ERROR, RETRY |
| 48 | 2026-12-16 | REST Response Examples Upgrade (Success + Error JSON Tabs & Privacy Masking Compliance) | Документация/правила приложения; без глобальной переделки | DOC |
| 49 | 2026-12-16 | REST List & Pagination Docs (Default Sort Order / Page Limits / Default Time Windows / CSwap Contract Status) | Документация/правила приложения; без глобальной переделки | DOC |
| 50 | 2026-12-16 | API Enum Value Completeness (USDT-M / Coin-M / Spot / Wallet Transfer / Announcements / Wealth) | Enums/валидация; совместимая коррекция | MARGIN, ERROR |
| 51 | 2026-12-16 | K-Line Market Endpoints & FAQ (USDT-M / Coin-M / Spot Regular & Historical K-Lines) | Документация; timezone helpers | CANDLE |
| 52 | 2026-12-16 | Perpetual Futures Error Codes (109415 Paused / 109418 Offline) | Codes/backoff; без auto-write retry | ERROR, RETRY |
| 53 | 2026-12-16 | Rate Limit Rules & FAQ (/docs/rate-limit · /docs/sign-auth/error-codes · /docs/sign-auth/sign-faq) | Codes/backoff; без auto-write retry | ERROR, RETRY |
| 54 | 2026-12-16 | Perpetual Futures Account & Trade APIs (openOrders / v3/user/balance / positions / FAQ) | Optional selectors; helpers | CURRENCY |
| 55 | 2026-12-16 | Rate Limits & Common Error Codes (/docs/rate-limit · /docs/sign-auth/error-codes) | Codes/backoff; без auto-write retry | ERROR, RETRY |
| 56 | 2026-12-16 | All REST API Docs (Per-Endpoint Common Error Codes) | Документация; без нового endpoint | DOC |
| 57 | 2026-12-15 | FAQ (/docs/sign-auth/sign-faq) | Документация/правила приложения; без глобальной переделки | DOC |
| 58 | 2026-12-15 | All REST API Docs (Per-Endpoint Common Error Codes) | Документация; без нового endpoint | DOC |
| 59 | 2026-12-15 | Error Code Reference (/docs/sign-auth/error-codes) | Документация кодов; generic passthrough сохранён | ERROR, DOC |
| 60 | 2026-12-15 | All Trading Open APIs (USDT-M Swap / Coin-M Swap / Spot / WebSocket) | Protocol/pass-through; без обещания completeness | WS |
| 61 | 2026-12-10 | WebSocket ACCOUNT_UPDATE | Protocol/pass-through; без обещания completeness | WS |
| 62 | 2026-12-09 | WebSocket ACCOUNT_UPDATE | Protocol/pass-through; без обещания completeness | WS |
| 63 | 2026-11-30 | /openApi/swap/v1/tradingRules | Уточнение лимита; без scheduler | RETRY |
| 64 | 2026-11-23 | /openApi/social/v1/swap/signal | Новый API / selector; реализован | REPORT |
| 65 | 2026-11-18 | /openApi/swap/v1/quote/chartSymbols | Новый signed API; реализован | CHART |
| 66 | 2026-11-18 | /openApi/swap/v1/liquidation/heatmap | Новый signed API; реализован | CHART |
| 67 | 2026-11-18 | /openApi/swap/v1/liquidation/levels | Новый signed API; реализован | CHART |
| 68 | 2026-11-18 | /openApi/swap/v1/openInterest/history | Новый контракт / уточнение единиц | OI |
| 69 | 2026-11-18 | /openApi/swap/v1/liquidation/statistics | Новый signed API; реализован | CHART |
| 70 | 2026-11-18 | /openApi/swap/v1/longShortRatio/history | Новый signed API; реализован | CHART |
| 71 | 2026-11-18 | /openApi/swap/v1/market/markPriceKlines | Документация; timezone helpers | CANDLE |
| 72 | 2026-11-18 | /openApi/swap/v2/quote/trades | Документация/правила приложения; без глобальной переделки | DOC |
| 73 | 2026-11-04 | /openApi/swap/v1/market/markPriceKlines | Документация; timezone helpers | CANDLE |
| 74 | 2026-11-03 | /openApi/swap/v1/market/markPriceKlines | Документация; timezone helpers | CANDLE |
| 75 | 2026-11-03 | /openApi/swap/v2/quote/premiumIndex | Уточнение epoch ms; без преобразования | DOC |
| 76 | 2026-11-02 | /openApi/swap/v1/quote/tradingSchedule | Новый public API; реализован | SCHEDULE |
| 77 | 2026-11-02 | /openApi/swap/v2/trade/order | Документация/правила приложения; без глобальной переделки | DOC |
| 78 | 2026-11-02 | /openApi/swap/v2/trade/fillHistory | Пагинация; отдельный current helper | FILL |
| 79 | 2026-10-30 | WebSocket {symbol}@incrDepth | Protocol/pass-through; без обещания completeness | WS |
| 80 | 2026-10-21 | /openApi/account/v1/uid | Документация/правила приложения; без глобальной переделки | DOC |
| 81 | 2026-10-21 | /openApi/activity/v1/getPublicActivityList | Новый API / selector; реализован | REPORT |
| 82 | 2026-10-20 | /openApi/activity/v1/getActivityList | Новый API / selector; реализован | REPORT |
| 83 | 2026-10-20 | /openApi/agent/v1/reward/channelCommissionList | Новый API / selector; реализован | REPORT |
| 84 | 2026-10-20 | /openApi/social/v1/swap/signal | Новый API / selector; реализован | REPORT |
| 85 | 2026-10-20 | WebSocket {symbol}@trade | Protocol/pass-through; без обещания completeness | WS |
| 86 | 2026-10-20 | Public market data APIs | Изменение auth; allowlist | AUTH |
| 87 | 2026-10-09 | WebSocket TRADE_UPDATE | Protocol/pass-through; без обещания completeness | WS |
