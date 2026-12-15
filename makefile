deploy-check-all: go-mod-tidy-all
	cd pkg; make deploy-check
	cd server; make deploy-check

go-mod-tidy-all:
	cd pkg; go mod tidy
	cd server; go mod tidy

submodule-update:
	git submodule update --init --recursive --remote

e2e:
	./scripts/e2e.sh

# Образ из git-тега на HEAD → ghcr: тег версии и latest. PUSH=0 — только собрать
image:
	PUSH=$(or $(PUSH),1) ./scripts/image.sh
