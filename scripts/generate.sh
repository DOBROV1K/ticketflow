#!/bin/bash
set -e

cd "$(dirname "$0")/.." || exit

# Генерация gRPC кода
protoc -I ./api \
  -I ./api/google/api \
  --go_out=./catalog/internal/pb --go_opt=paths=source_relative \
  --go-grpc_out=./catalog/internal/pb --go-grpc_opt=paths=source_relative \
  ./api/catalog_api/catalog.proto \
  ./api/models/event.proto ./api/models/hall.proto ./api/models/seat.proto

# Генерация gRPC-Gateway
protoc -I ./api \
  -I ./api/google/api \
  --grpc-gateway_out=./catalog/internal/pb \
  --grpc-gateway_opt paths=source_relative \
  --grpc-gateway_opt logtostderr=true \
  ./api/catalog_api/catalog.proto

# Генерация OpenAPI
protoc -I ./api \
  -I ./api/google/api \
  --openapiv2_out=./catalog/internal/pb/swagger \
  --openapiv2_opt logtostderr=true \
  ./api/catalog_api/catalog.proto

# Клиент Catalog для отдельного Go-модуля Booking.
mkdir -p booking/internal/pb
pb=github.com/DOBROV1K/ticketflow/booking/internal/pb
protoc -I ./api \
  --go_out=booking/internal/pb --go_opt=paths=source_relative \
  --go_opt=Mmodels/event.proto=$pb/models \
  --go_opt=Mmodels/hall.proto=$pb/models \
  --go_opt=Mmodels/seat.proto=$pb/models \
  --go_opt=Mcatalog_api/catalog.proto=$pb/catalog_api \
  --go-grpc_out=booking/internal/pb --go-grpc_opt=paths=source_relative \
  --go-grpc_opt=Mcatalog_api/catalog.proto=$pb/catalog_api \
  api/catalog_api/catalog.proto api/models/event.proto api/models/hall.proto api/models/seat.proto

# Booking: gRPC, HTTP-шлюз и Swagger.
mkdir -p booking/internal/pb/swagger
protoc -I ./api \
  --go_out=booking/internal/pb --go_opt=paths=source_relative \
  --go-grpc_out=booking/internal/pb --go-grpc_opt=paths=source_relative \
  --grpc-gateway_out=booking/internal/pb --grpc-gateway_opt=paths=source_relative \
  --openapiv2_out=booking/internal/pb/swagger \
  api/booking_api/booking.proto

# Ticket: gRPC, HTTP-шлюз и Swagger.
mkdir -p ticket/internal/pb/swagger
protoc -I ./api \
  --go_out=ticket/internal/pb --go_opt=paths=source_relative \
  --go-grpc_out=ticket/internal/pb --go-grpc_opt=paths=source_relative \
  --grpc-gateway_out=ticket/internal/pb --grpc-gateway_opt=paths=source_relative \
  --openapiv2_out=ticket/internal/pb/swagger --openapiv2_opt=openapi_configuration=api/ticket_api/swagger.yaml \
  api/ticket_api/ticket.proto

# Одна спецификация для всех трёх сервисов.
protoc -I ./api \
  --openapiv2_out=swagger \
  --openapiv2_opt=allow_merge=true,merge_file_name=ticketflow,openapi_configuration=swagger/openapi.yaml \
  api/catalog_api/catalog.proto api/booking_api/booking.proto api/ticket_api/ticket.proto
