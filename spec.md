# traefik_con — Go-бинарь для мониторинга Traefik

## Context

Замена bash скрипта `~/.aux/scripts/traefik.sh` на Go бинарь. Мотивация:
- Docker SDK вместо os/exec — нативная работа через Unix socket
- Нативный JSON/CLF парсинг без python3/awk subprocess
- Параллельный geo lookup через горутины
- Персистентный кэш IP → geo между запусками
- Нативный парсинг X.509 сертификатов без openssl

## Команды (1:1 с traefik.sh)

| Команда | Описание |
|---------|----------|
| `log [-n N] [--ip X] [--status 5xx] [--path /api]` | Просмотр логов с фильтрацией, `-n 0` = follow |
| `top [--ip/--url/--status/--ip-status CODE] [-n N] [--since 1h]` | Аналитика: top IPs, URLs, статусы |
| `certs` | SSL сертификаты с датами expiry |
| `version` | Версия Traefik |

## Структура проекта

```
traefik_con/
├── main.go              # CLI (cobra), init Docker client, загрузка .env
├── go.mod
├── cmd/
│   ├── root.go          # root command, Docker auto-detect
│   ├── log.go           # log command
│   ├── top.go           # top command
│   ├── certs.go         # certs command
│   └── version.go       # version command
├── internal/
│   ├── docker/
│   │   └── client.go    # Docker SDK: find container, exec, copy file
│   ├── parser/
│   │   ├── json.go      # JSON log parser
│   │   ├── clf.go       # CLF log parser
│   │   └── detect.go    # auto-detect формата
│   ├── geo/
│   │   ├── ipinfo.go    # ipinfo.io HTTP клиент + worker pool
│   │   └── cache.go     # файловый кэш (~/.cache/traefik-con/geo.json)
│   ├── certs/
│   │   └── parser.go    # crypto/x509 парсинг acme.json
│   └── filter/
│       └── filter.go    # фильтры по IP, status, path
└── .gitignore
```

## Docker SDK (вместо os/exec)

- `github.com/docker/docker/client` — официальный Go SDK
- Подключение через Unix socket `/var/run/docker.sock`
- **Auto-detect контейнера:** `ContainerList` с фильтром по имени "traefik" (макс 1-2 на хосте)
- **Compose path:** из `container.Config.Labels["com.docker.compose.project.working_dir"]` — узнаём откуда запускался docker-compose
- **Чтение файлов:** `CopyFromContainer` → tar stream → читаем файл (acme.json, access.log)
- **Follow логов:** `ContainerExecCreate` + `ContainerExecAttach` через API для `tail -f` access.log
- **Версия:** `ContainerInspect` → image tag, или exec `traefik version` через API

## Парсинг логов

- Auto-detect: первая строка — `json.Unmarshal`, если fail → CLF
- JSON struct:
  ```go
  type AccessLog struct {
      ClientHost       string `json:"ClientHost"`
      ClientAddr       string `json:"ClientAddr"`
      DownstreamStatus int    `json:"DownstreamStatus"`
      OriginStatus     int    `json:"OriginStatus"`
      RequestMethod    string `json:"RequestMethod"`
      RequestPath      string `json:"RequestPath"`
      RouterName       string `json:"RouterName"`
      Duration         int64  `json:"Duration"`     // наносекунды
      StartUTC         string `json:"StartUTC"`
      Time             string `json:"time"`
  }
  ```
- CLF: regex `^(\S+) .* "(\w+) (\S+) .*" (\d+)`
- Duration: наносекунды → human readable (s/ms/us)
- IP: `ClientHost` приоритет, fallback `ClientAddr` (обрезаем порт)

## Geo кэш

- Файловый кэш: `~/.cache/traefik-con/geo.json`
  ```go
  type GeoEntry struct {
      City     string `json:"city"`
      Country  string `json:"country"`
      Org      string `json:"org"`
      CachedAt int64  `json:"cached_at"` // unix timestamp
  }
  ```
- TTL: 7 дней
- При `top` — собрать уникальные IP, отфильтровать кэшированные, оставшиеся резолвить параллельно (5 горутин)
- Сохранять кэш на диск после каждого batch lookup

## Сертификаты

- `CopyFromContainer` → достаём acme.json
- `crypto/x509` + `encoding/base64` — парсинг без openssl
- Вывод: домен, issuer, NotBefore, NotAfter, дней до expiry (зелёный >30д, жёлтый >7д, красный <=7д)

## CLI

- `cobra` для subcommands
- Цветной вывод: raw ANSI (без лишних зависимостей)

## Зависимости

- `github.com/spf13/cobra` — CLI
- `github.com/docker/docker/client` — Docker SDK
- stdlib: `net/http`, `crypto/x509`, `encoding/json`, `encoding/base64`

## Конфигурация

Читаем из `~/.aux/.env`:
- `IPINFO_TOKEN` — токен для ipinfo.io

## Порядок реализации

1. **Scaffold** — go mod init, main.go, cobra setup, .gitignore
2. **internal/docker** — client.go (Docker SDK: find container, exec stream, copy file, get compose dir)
3. **cmd/root.go** — auto-detect Traefik контейнера при старте
4. **cmd/version** — version command (валидация Docker SDK)
5. **internal/parser** — detect.go, json.go, clf.go
6. **internal/filter** — filter.go
7. **cmd/log** — log command с фильтрами и follow mode
8. **internal/geo** — ipinfo.go + cache.go (файловый кэш + worker pool)
9. **cmd/top** — top command с geo enrichment
10. **internal/certs** — parser.go (crypto/x509)
11. **cmd/certs** — certs command
