# CocobriMVNOProxy

архитектура приложения:

internal/domain/%name% — доменные типы/константы
internal/domain/port — контракты (репозитории/сторы: PolicyStore, CounterStore, AppInfoStore)
internal/domain/port/service.go use-cases (сервисные порты: PolicyService, CounterService, AppInfoService)

internal/service/<bounded> — application services (логика), зависят только от domain + domain/port
internal/infra/store/memory — реализации портов хранилищ (адаптеры)
internal/state — DI-контейнер use-cases для transport слоя (добавил /Users/astro/Code/cocobri/scripts/cocobriMVNOProxy/src/internal/state/app_state.go)
