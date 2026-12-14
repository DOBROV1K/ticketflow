.PHONY: generate-api
generate-api:
	@./scripts/generate.sh

.PHONY: up
up:
	podman-compose up -d

.PHONY: down
down:
	podman-compose down

.PHONY: cov
cov:
	cd catalog && go test -cover ./...

.PHONY: mock
mock:
	cd catalog && mockery
