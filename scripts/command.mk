.PHONY: generate-api
generate-api:
	@./scripts/generate.sh

.PHONY: up
up:
	docker compose up -d --build --wait

.PHONY: infra
infra:
	docker compose up -d --wait catalog-db booking-db ticket-db redis redis-ui kafka kafka-ui

.PHONY: down
down:
	docker compose down

.PHONY: cov
cov:
	cd catalog && go test -count=1 -coverpkg=./... -coverprofile=coverage.out ./...
	cd catalog && go tool cover -func=coverage.out | tail -n 1

.PHONY: mock
mock:
	cd catalog && mockery

.PHONY: demo
demo:
	TICKETFLOW_DEMO=1 go -C ticket test -count=1 -v ./integration

.PHONY: cov-all
cov-all:
	CATALOG_TEST_DATABASE_URL='postgres://admin:admin@127.0.0.1:15432/catalog_db?sslmode=disable' $(MAKE) cov
	$(MAKE) -C booking cov
	$(MAKE) -C ticket cov
