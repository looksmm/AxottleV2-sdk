# AxottleV2 SDK

Общие контракты панели, движка и агента без привязки к PostgreSQL (`database/sql` и `pgx` запрещены тестом `arch_test.go`). Здесь определены форматы заданий, правила проверки конфигурации, статусы узлов, ограничения размера сообщений и метаданные версии. Пакет `contracttest` хранит примеры обмена, по которым обе стороны проверяют совместимость. SDK также содержит сетевые проверки и клиентские компоненты агента. Тест проверяет прямые и транзитивные зависимости.

## Переход на новые импорты

Серверные операции доступны в [Engine](https://github.com/looksmm/AxottleV2-engine) под `runtime/`. При обновлении серверного кода обновляйте оба модуля вместе. Протокол сообщений с агентом сохраняется.

| Раньше в SDK | Теперь в Engine |
| --- | --- |
| `availability.Worker`, `Inventory`, `InventoryForReport`, `History`, `Daily`, `AppliedTransit` | `availabilitystore` |
| `healthpolicy.Load`, `Reader` | `healthstore` |
| `tcprelay.Schema`, `Rows`, `Targets`, `Available`, `Resolve` | `tcprelaystore` |
| `flowconfig.Ensure`, `Load`, `Save`, `SaveXHTTPLocked`, `Serve`, `ReadGraph`, `DraftLegacy`, `RestoreRelays`, `LoadSystem`, `BindSystem` | `flowstore` |
| Методы `Relays.Resolve`, `RelayPaths.Resolve`, `SystemRegistry.Record` | Функции `flowstore.ResolveRelays`, `ResolveRelayPaths`, `RecordSystem` |

Типы событий, настройки, правила валидации и ошибки проверки привязок остаются в SDK.

## Сборка и проверка

Используйте версию Go из [go.mod](go.mod).

```sh
go test -race ./...
go vet ./...
```

Для изменения формата сначала добавьте пример нового сообщения и сохраните тесты старого. Проверьте декодирование старых сообщений в обоих компонентах до обновления закреплённой версии SDK.

## Происхождение

Модуль выделен из [AxottleV2](https://github.com/looksmm/AxottleV2/tree/b2ef237f32927aed9dd56c83cb9b732658d4459d), открытого форка [Axottle/axottle](https://github.com/Axottle/axottle) на базе [looksmm/axottle](https://github.com/looksmm/axottle). Сохранены [авторство и лицензия MIT](LICENSE).
