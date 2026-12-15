.PHONY: cov
cov:
	TICKET_INTEGRATION_TESTS=1 go test -count=1 -coverpkg=./... -coverprofile=coverage.out ./...
	go tool cover -func=coverage.out | tail -n 1
