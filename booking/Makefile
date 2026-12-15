.PHONY: cov
cov:
	BOOKING_INTEGRATION_TESTS=1 BOOKING_KAFKA_TESTS=1 go test -count=1 -coverpkg=./... -coverprofile=coverage.out ./...
	go tool cover -func=coverage.out | tail -n 1
