#!/usr/bin/env bash
# Сквозная проверка контейнера на временном репозитории.
set -euo pipefail
cd "$(dirname "$0")/.."
export E2E_DIR="$(mktemp -d)"
ISSUER=https://auth.example.invalid/application/o/obsi-e2e/
URL=http://127.0.0.1:18080/
fail=0
check() { if [ "$2" = "$3" ]; then echo "ok   $1"; else echo "FAIL $1: got [$2] want [$3]"; fail=1; fi; }
compose() { docker compose -f compose.test.yaml "$@"; }
trap 'compose logs --no-color | tail -20 > "$E2E_DIR/logs.txt"; compose down -v >/dev/null 2>&1; kill "$FAKE_PID" 2>/dev/null || true' EXIT

# Поддельный Authentik: JWKS на хосте, токены подписываем здесь же тем же ключом
openssl genrsa -out "$E2E_DIR/key.pem" 2048 2>/dev/null
python3 scripts/fakeAuthentik.py 18091 "$(openssl rsa -in "$E2E_DIR/key.pem" -noout -modulus | cut -d= -f2)" &
FAKE_PID=$!
b64url() { openssl base64 -A | tr '+/' '-_' | tr -d '='; }
# mint <iss> <aud> <сдвиг exp в секундах>
mint() {
  local body; body=$(printf '{"alg":"RS256","typ":"JWT","kid":"e2e"}' | b64url).$(printf '{"iss":"%s","aud":"%s","sub":"e2e","exp":%d}' "$1" "$2" $(( $(date +%s) + $3 )) | b64url)
  printf '%s.%s' "$body" "$(printf '%s' "$body" | openssl dgst -sha256 -sign "$E2E_DIR/key.pem" | b64url)"
}

G="git -c user.name=mac -c user.email=mac@example.invalid"
git init -q --bare -b main "$E2E_DIR/bare.git"
$G clone -q "$E2E_DIR/bare.git" "$E2E_DIR/mac" 2>/dev/null
cd "$E2E_DIR/mac"; git checkout -q -b main
mkdir Здоровье; echo тайна > Здоровье/x.md; printf 'старт\nлог\n' > note.md; echo конфликт > c.md
$G add -A; $G commit -qm init; git push -q origin main
cd - >/dev/null
git clone -q -b main "$E2E_DIR/bare.git" "$E2E_DIR/server"
git -C "$E2E_DIR/server" remote set-url origin /remote/bare.git
chmod -R a+rwX "$E2E_DIR"

compose up -d --build --quiet-pull 2>&1 | tail -1
for _ in $(seq 40); do curl -sf -o /dev/null http://127.0.0.1:18090/livez && break; sleep 0.5; done

code() { curl -s -o /dev/null -w '%{http_code}' -X POST "$URL" -H "Authorization: Bearer $1" -H 'Content-Type: application/json' -H 'Accept: application/json, text/event-stream' -d '{"jsonrpc":"2.0","id":1,"method":"ping"}'; }
check "неверный токен" "$(code wrong)" 401
check "401 указывает на метаданные" "$(curl -si -X POST "$URL" -d '{}' | grep -ci 'resource_metadata=')" 1
check "метаданные ресурса" "$(curl -s http://127.0.0.1:18080/.well-known/oauth-protected-resource | python3 -c 'import json,sys;print(json.load(sys.stdin)["authorization_servers"][0])')" http://127.0.0.1:18080

# Вход через Authentik: фасад регистрации и авторизации, токен Authentik принимается
check "регистрация отдаёт client_id провайдера" "$(curl -s http://127.0.0.1:18080/oauth/register -H 'Content-Type: application/json' -d '{"redirect_uris":["http://localhost:1/callback"]}' | python3 -c 'import json,sys;print(json.load(sys.stdin)["client_id"])')" obsi-e2e
check "авторизация ведёт в Authentik" "$(curl -s -o /dev/null -w '%{redirect_url}' 'http://127.0.0.1:18080/oauth/authorize?client_id=obsi-e2e&state=s' | cut -d'?' -f1)" https://auth.example.invalid/application/o/authorize/
E2E_TOKEN=$(mint "$ISSUER" obsi-e2e 600)
check "токен Authentik принят" "$(code "$E2E_TOKEN")" 200
check "токен чужого провайдера отклонён" "$(code "$(mint https://auth.example.invalid/application/o/obsi-kss/ obsi-e2e 600)")" 401
check "токен чужого клиента отклонён" "$(code "$(mint "$ISSUER" obsi-kss 600)")" 401
check "просроченный токен отклонён" "$(code "$(mint "$ISSUER" obsi-e2e -60)")" 401

req() { curl -s "$URL" -H "Authorization: Bearer $E2E_TOKEN" -H 'Content-Type: application/json' -H 'Accept: application/json, text/event-stream' -d "$1"; }
tool() { req "$(python3 -c 'import json,sys;print(json.dumps({"jsonrpc":"2.0","id":2,"method":"tools/call","params":{"name":sys.argv[1],"arguments":json.loads(sys.argv[2])}}))' "$1" "$2")"; }
field() { python3 -c 'import json,sys;r=json.load(sys.stdin)["result"];print(r.get("structuredContent",{}).get(sys.argv[1],""))' "$1"; }
iserr() { python3 -c 'import json,sys;print(json.load(sys.stdin)["result"].get("isError",False))'; }

H=$(tool read '{"path":"note.md"}' | field hash)
EDIT=$(printf '{"path":"note.md","old_text":"старт","new_text":"правка","expected_hash":"%s"}' "$H")
STALE=$(printf '{"path":"note.md","old_text":"лог","new_text":"x","expected_hash":"%s"}' "$H")
check "правка" "$(tool replace "$EDIT" | iserr)" False
check "правка на диске" "$(head -1 "$E2E_DIR/server/note.md")" правка
check "устаревший хэш" "$(tool replace "$STALE" | iserr)" True
check "после устаревшего хэша заметка цела" "$(sed -n 2p "$E2E_DIR/server/note.md")" лог
check "чтение запрещённой папки" "$(tool read '{"path":"Здоровье/x.md"}' | iserr)" True
check "выход за базу" "$(tool read '{"path":"../../etc/passwd.md"}' | iserr)" True
check "запись .http" "$(tool write '{"path":"api.http","content":"GET https://example.invalid"}' | iserr)" False
check "чтение .http" "$(tool read '{"path":"api.http"}' | field content)" "GET https://example.invalid"
check "запись .canvas запрещена" "$(tool write '{"path":"x.canvas","content":"{}"}' | iserr)" True
check "запись в .git" "$(tool write '{"path":".git/hooks/x.md","content":"x"}' | iserr)" True
check "поиск не видит тайну" "$(tool search '{"query":"тайна"}' | field hits | tr -d "[]")" ""
check "коммит от Claude" "$(tool commit '{"message":"правка заметки"}' | field committed)" True
check "сервер запушил" "$(git -C "$E2E_DIR/bare.git" log -1 --format=%s main)" "правка заметки"

tool append '{"path":"note.md","text":"забыт коммит"}' >/dev/null
sleep 10
check "страховочный автокоммит" "$(git -C "$E2E_DIR/bare.git" log -1 --format=%s main | cut -c1-5)" "auto:"

# Брошенная блокировка: старую сервер снимает сам и коммитит дальше
touch -t 202001010000 "$E2E_DIR/server/.git/index.lock"
tool append '{"path":"note.md","text":"после блокировки"}' >/dev/null
sleep 10
check "брошенная блокировка снята" "$([ -e "$E2E_DIR/server/.git/index.lock" ] && echo есть || echo нет)" нет
check "коммит после блокировки" "$(git -C "$E2E_DIR/bare.git" show main:note.md | grep -c 'после блокировки')" 1
check "метрика успешной синхронизации" "$(curl -s http://127.0.0.1:18090/metrics | awk '/^obsi_mcp_git_last_success/{print ($2>1.7e9)?"да":"нет"}')" да

# Конфликт: Mac и сервер правят одну строку между синками.
compose pause >/dev/null 2>&1
cd "$E2E_DIR/mac"; git pull -q origin main; echo от-мака > c.md; $G commit -qam mac; git push -q origin main; MAC=$(git rev-parse HEAD); cd - >/dev/null
echo от-сервера > "$E2E_DIR/server/c.md"
git -C "$E2E_DIR/server" add -A
git -C "$E2E_DIR/server" -c user.name=s -c user.email=s@s.invalid commit -qm "правка сервера"
chmod -R a+rwX "$E2E_DIR/server/.git"
compose unpause >/dev/null 2>&1
sleep 5
check "main не тронут конфликтом" "$(git -C "$E2E_DIR/bare.git" rev-parse main)" "$MAC"
B=$(git -C "$E2E_DIR/bare.git" for-each-ref --format='%(refname:short)' 'refs/heads/claude/conflict-*' | head -1)
check "правка в ветке конфликта" "$(git -C "$E2E_DIR/bare.git" show "$B:c.md" 2>/dev/null)" от-сервера
check "о конфликте сообщили" "$(tool append '{"path":"note.md","text":"x"}' | field notice | grep -c "$B")" 1

# Защита контейнера.
compose exec -T obsi-mcp sh -c 'id -u' | { read u; check "не root" "$u" 1000; }
check "корень только для чтения" "$(compose exec -T obsi-mcp sh -c 'touch /x 2>/dev/null && echo w || echo ro')" ro

# Перезапуск: токен Authentik по-прежнему принимается (ключи перечитываются)
compose restart >/dev/null 2>&1
for _ in $(seq 40); do curl -sf -o /dev/null http://127.0.0.1:18090/livez && break; sleep 0.5; done
check "access-токен после перезапуска" "$(code "$E2E_TOKEN")" 200

LEAK=$(compose logs --no-color | grep -c -E "правка|тайна|забыт|$E2E_TOKEN" || true)
check "журнал без содержимого" "$LEAK" 0
exit $fail
