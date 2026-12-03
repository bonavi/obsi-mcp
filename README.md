# obsi-mcp

MCP-сервер над git-клоном базы Obsidian. Структура и стандарты кода как у серверов Tasks и SimpleVPN: `server` + подмодуль `pkg`, см. `CLAUDE.md`. Архитектура и решения: заметка «Claude-агент для Obsidian» в базе.

Инструменты: `list`, `read`, `search`, `write`, `replace`, `append`, `move`, `commit`. Удаления нет намеренно.

После клонирования: `git submodule update --init`.

```bash
cd server && go test -race ./...
./scripts/e2e.sh
```

`scripts/e2e.sh` поднимает контейнер на временном репозитории. Настоящую базу в проверки не подключать.

Переменные окружения обязательные, список в `compose.test.yaml`.

Вход через Authentik (OAuth 2.1). Сервер проверяет access-токены провайдера по его JWKS: подпись, срок, `iss` = `AUTH_ISSUER`, `aud` = `AUTH_CLIENT_ID`. Клиентам он отдаёт фасад: метаданные Authorization Server, регистрацию-заглушку (RFC 7591), которая выдаёт всем заранее заведённый `AUTH_CLIENT_ID`, и `/oauth/authorize`, который перенаправляет в Authentik и добавляет scope `offline_access` для refresh-токена. Токены клиенты получают у Authentik напрямую (`AUTH_TOKEN_URL`). Провайдеры заведены blueprint'ом в homeLab (`k8s/config/authentik`).
