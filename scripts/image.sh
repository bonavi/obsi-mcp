#!/usr/bin/env bash
# Сборка образа obsi-mcp из git-тега и пуш в ghcr под двумя тегами: версия и latest.
#
# Версия — тег vX.Y.Z, стоящий ровно на HEAD; рабочее дерево должно быть чистым, а тег — уже в origin,
# иначе в реестре окажется образ, которого нет в истории.
# latest нужен личным obsi-mcp на pi: helmfile при apply берёт digest latest (homeLab/devops,
# config/obsi-mcp*). Без него pi не увидит новую версию.
#
# Платформы: arm64 — pi, amd64 — knowledge-mcp (LeadLinks). Драйвер docker multi-platform не умеет,
# поэтому builder multiarch (docker-container): docker buildx create --name multiarch --driver docker-container
#
# Запуск: make image            — собрать и запушить
#         make image PUSH=0     — только собрать (проверка, без пуша)
set -euo pipefail

IMAGE="ghcr.io/bonavi/obsi-mcp"
PLATFORMS="linux/amd64,linux/arm64"
BUILDER="multiarch"
PUSH="${PUSH:-1}"

cd "$(git rev-parse --show-toplevel)"

if [ -n "$(git status --porcelain)" ]; then
  echo "Рабочее дерево не чистое — закоммить или убери изменения" >&2
  exit 1
fi

VERSION="$(git tag --points-at HEAD --list 'v*.*.*' | sort -V | tail -n 1)"
if [ -z "$VERSION" ]; then
  echo "На HEAD нет тега vX.Y.Z — поставь: git tag vX.Y.Z && git push origin vX.Y.Z" >&2
  exit 1
fi

if ! git ls-remote --exit-code --tags origin "refs/tags/$VERSION" >/dev/null; then
  echo "Тега $VERSION нет в origin — сначала git push origin $VERSION" >&2
  exit 1
fi

BUILD="$(git rev-parse --short HEAD)"
BUILD_DATE="$(date -u +%Y-%m-%dT%H:%M:%SZ)"

if [ "$PUSH" = "1" ]; then
  OUTPUT="--push"
  echo "Собираю и пушу $IMAGE:$VERSION и :latest ($BUILD, $PLATFORMS)"
else
  # Без --push multi-platform образ остаётся только в кэше builder: проверка, что собирается
  OUTPUT=""
  echo "Собираю $IMAGE:$VERSION без пуша ($BUILD, $PLATFORMS)"
fi

docker buildx build \
  --builder "$BUILDER" \
  --platform "$PLATFORMS" \
  --file build/Dockerfile \
  --build-arg VERSION="$VERSION" \
  --build-arg BUILD="$BUILD" \
  --build-arg BUILD_DATE="$BUILD_DATE" \
  --tag "$IMAGE:$VERSION" \
  --tag "$IMAGE:latest" \
  $OUTPUT \
  .

if [ "$PUSH" = "1" ]; then
  echo "Готово: $IMAGE:$VERSION = $IMAGE:latest"
  docker buildx imagetools inspect "$IMAGE:latest" --format '{{.Manifest.Digest}}'
fi
