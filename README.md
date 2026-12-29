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

- `VAULT_DENY_PATHS` — папки через запятую, недоступные инструментам. Пусто — закрыты только скрытые (`.git`, `.obsidian`…).
- `VAULT_READ_EXTENSIONS` — расширения через запятую, доступные инструментам (например `.md,.canvas,.http`). Файлы с другими расширениями не видны ни в списке, ни в поиске. Только текст в UTF-8: другой файл `read` не отдаст (`file is not UTF-8 text`). Пусто — сервер не стартует.
- `VAULT_WRITE_EXTENSIONS` — какие из них можно менять инструментами `write`, `replace`, `append`, `move`. Пусто — база только для чтения. Расширение, которого нет в `VAULT_READ_EXTENSIONS`, не даст серверу стартовать. Изменение файла с другим расширением возвращает ошибку `changing files with extension ".x" is not allowed, allowed: …`.

Брошенные блокировки git (`index.lock` и другие, старше 5 минут) сервер снимает сам. Метрика `obsi_mcp_git_last_success_timestamp_seconds` на `/metrics` служебного порта — время последнего прохода без ошибок: по ней алерт в homeLab/devops.

Вход через Authentik (OAuth 2.1). Сервер проверяет access-токены провайдера по его JWKS: подпись, срок, `iss` = `AUTH_ISSUER`, `aud` = `AUTH_CLIENT_ID`. Клиентам он отдаёт фасад: метаданные Authorization Server, регистрацию-заглушку (RFC 7591), которая выдаёт всем заранее заведённый `AUTH_CLIENT_ID`, и `/oauth/authorize`, который перенаправляет в Authentik и добавляет scope `offline_access` для refresh-токена. Токены клиенты получают у Authentik напрямую (`AUTH_TOKEN_URL`). Провайдеры заведены blueprint'ом в homeLab (`k8s/config/authentik`).
