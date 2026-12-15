# TicketFlow

Учебный проект на Go для создания мероприятий, бронирования мест и выпуска билетов.

Стартовая структура основана на [Students](https://github.com/Domenick1991/students). Сервис `catalog` предоставляет gRPC и REST API для мероприятий, залов и мест. Сервис `booking` бронирует места, фиксирует учебную оплату и публикует заказы в Kafka. Сервис `ticket` получает оплаченные заказы из Kafka и выпускает билеты с QR-кодами.

## Быстрый запуск всего проекта

Запусти Docker Desktop с Docker Compose v2. В корне TicketFlow выполни

```sh
make up
```

Команда собирает три образа из исходников, запускает PostgreSQL, Redis, Redis UI, Kafka и Kafka UI, создаёт топик `ticket_events` и ждёт готовности приложений. Если Make не установлен, выполни `docker compose up -d --build --wait`. Для запуска контейнеров локальный Go и protoc не нужны. При первой сборке нужен интернет для загрузки образов и модулей Go.

**[Открыть единый Swagger TicketFlow](http://127.0.0.1:8084/)** — 16 операций на одной странице. Раскрой метод в нужной группе, нажми **Try it out**, заполни параметры и нажми **Execute**. Nginx отправит запрос в соответствующий сервис. Для списка билетов по заказу путь `/orders/{orderId}/tickets` ведёт в Ticket, остальные пути `/orders` ведут в Booking.

Общая спецификация доступна по адресу [swagger.json](http://127.0.0.1:8084/swagger.json). Отдельные страницы сервисов также доступны.

| Сервис | Swagger | gRPC | Назначение |
|---|---|---|---|
| Catalog | [8080](http://127.0.0.1:8080/docs/index.html) | 50051 | Мероприятия, залы и места |
| Booking | [8082](http://127.0.0.1:8082/docs/index.html) | 50052 | Брони и учебная оплата |
| Ticket | [8083](http://127.0.0.1:8083/docs/index.html) | 50053 | Билеты, QR и контроль прохода |

[Redis UI](http://127.0.0.1:8085/) открывает Redis Commander в режиме чтения. После `POST /orders` и до оплаты нажми **Refresh** в разделе **Keys**. Например, для мероприятия 2 и места 1 раскрой **booking → {2} → seat → 1**. Число в скобках — ID мероприятия. Справа **TTL** показывает оставшееся время брони в секундах. Нажми **Refresh** в карточке места, чтобы обновить время. После оплаты, отмены или истечения 15 минут обнови список ключей. Освобождённая блокировка исчезнет. Информация о проданных местах хранится в PostgreSQL.

[Kafka UI](http://127.0.0.1:8081) показывает топик `ticket_events` и группу `ticket-service`. Контейнер `kafka-init` штатно завершается с кодом 0 после подготовки топика. Чтобы проверить состояние, выполни `docker compose ps -a`. Логи приложений доступны через `docker compose logs -f catalog booking ticket`. Для остановки выполни `make down`. Именованные тома с данными сохраняются.

## Демонстрация и тесты

В запущенном проекте выполни из корня с установленным Go 1.25 или новее

```sh
make demo
make cov-all
```

Каждый запуск `make demo` создаёт в локальных базах зал, два места, мероприятие и заказ пользователя 3. Сценарий проверяет отказ второго покупателя при попытке занять те же места, оплачивает заказ, ждёт билетов, декодирует QR первого билета и проверяет отказ при повторном проходе. Второй билет остаётся действующим. Ссылка на PNG выводится в терминале. Демонстрационные данные сохраняются.

`make cov-all` запускает тесты трёх модулей с PostgreSQL, Redis и Kafka. В отчёте каждого сервиса смотри строку `total`. Покрытие включает сгенерированный Go-код. Подробный отчёт можно открыть, например, командой `go -C ticket tool cover -html=coverage.out`.

## Как проходит покупка

1. В Catalog создай зал через `POST /halls`, места через `POST /seats`, затем мероприятие через `POST /events`. Укажи `PUBLISHED`, время в будущем и цену в копейках. ID мест возвращает `GET /events/{id}/seats`.
2. В Booking передай ID пользователя, мероприятия и выбранных мест. Booking проверит их через gRPC Catalog, заблокирует места в Redis и запишет заказ в PostgreSQL. По умолчанию действует лимит в 4 билета на человека за мероприятие.
3. Оплати заказ в течение 15 минут. Booking отправит сообщение в Kafka. Ticket выпустит отдельный билет на каждое место. Получи список, скачай PNG и передай считанный код в `POST /tickets/use`.

Проект предназначен для локального обучения. Реального списания денег нет. Клиент сам передаёт ID пользователя, аутентификации и проверки роли контролёра нет. Не открывай доступ к сервисам из интернета.

## Разработка без контейнеров Go

Если приложения уже работают через Compose, сначала выполни `make down`, чтобы освободить порты и остановить второй экземпляр Consumer. Для запуска Go из IDE используй `make infra` и отдельный терминал для каждого приложения. Конфигурации `config.yaml` используют адреса хоста, а `config.docker.yaml` — имена сервисов в сети Compose.

## Локальный запуск Catalog

```sh
make infra
cd catalog
configPath=./config.yaml \
swaggerPath=./internal/pb/swagger/catalog_api/catalog.swagger.json \
go run ./cmd/app
```

Открой [Swagger UI](http://127.0.0.1:8080/docs/index.html). Порт gRPC — 50051. При запуске создаются таблицы `halls`, `seats` и `events`. Проверь список мероприятий командой `curl http://127.0.0.1:8080/events`. Для просмотра таблиц из корня проекта в другом терминале выполни

```sh
docker compose exec catalog-db psql -U admin -d catalog_db -c '\dt'
```

Нажми Ctrl+C для остановки Go и выполни `make down` из корня проекта, чтобы остановить контейнеры TicketFlow. При этом данные в именованных томах сохранятся.

## Проверка хранилища каталога

После `make infra` или `make up` выполни из корня в отдельном терминале

```sh
cd catalog
CATALOG_TEST_DATABASE_URL='postgres://admin:admin@127.0.0.1:15432/catalog_db?sslmode=disable' go test -count=1 -cover -v ./internal/storage/pgstorage
```

Тесты создают отдельную схему PostgreSQL, проверяют запись, чтение, обновление и ограничения таблиц, затем удаляют тестовую схему. Без переменной `CATALOG_TEST_DATABASE_URL` интеграционные тесты пропускаются.

## Запуск Booking

Сначала запусти Catalog по инструкции выше. Во втором терминале из корня TicketFlow выполни

```sh
docker compose up -d --wait booking-db redis kafka kafka-ui
cd booking
configPath=./config.yaml go run ./cmd/app
```

[Swagger Booking](http://127.0.0.1:8082/docs/index.html) доступен на HTTP-порту 8082. Порт gRPC — 50052. Booking вызывает Catalog по gRPC, принимает бронь только на будущие мероприятия со статусом `PUBLISHED` и рассчитывает сумму в копейках. Укажи ID существующих мест зала. В учебной версии клиент сам передаёт `userId`, аутентификации нет.

| HTTP | gRPC | Пример тела |
|---|---|---|
| `POST /orders` | CreateOrder | `{"userId":"3","eventId":"1","seatIds":["1","2"]}` |
| `GET /orders/1?userId=3` | GetOrderByID | — |
| `POST /orders/1/cancel` | CancelOrder | `{"userId":"3"}` |
| `POST /orders/1/pay` | PayOrder | `{"userId":"3"}` |

При запуске создаются таблицы `orders`, `order_seats` и `payments`. Redis удерживает места 15 минут. PostgreSQL учитывает оплаченные билеты при проверке лимита.

После оплаты Booking отправляет в `ticket_events` JSON с полями `order_id`, `user_id`, `event_id`, `seat_ids`, `payment_id`, `amount` (копейки) и `paid_at`. Ключ Kafka — номер заказа. Если отправка не подтверждена, повтори `PayOrder` с тем же заказом. Повторный вызов использует сохранённый платёж. Ticket исключает дубли по паре `order_id` и `seat_id`.

Проверка с тестовым gRPC-сервером Catalog, PostgreSQL, Redis и временным топиком Kafka из корня проекта

```sh
docker compose up -d --wait booking-db redis kafka
make -C booking cov
```

Команда `make cov` из корня или папки `catalog` показывает покрытие только Catalog.

## Запуск Ticket

Из корня TicketFlow запусти PostgreSQL для Ticket и Kafka. В отдельном терминале запусти Ticket. Consumer, gRPC и HTTP стартуют вместе.

```sh
docker compose up -d --wait ticket-db kafka
cd ticket
configPath=./config.yaml go run ./cmd/app
```

Ticket читает `ticket_events` в группе `ticket-service`. Одна оплата создаёт запись в `ticket_orders` и по одному билету на место в `tickets`. Билет содержит PNG с уникальным кодом. При повторной доставке сохраняются прежние билеты и их статусы. После прохода статус меняется с `ISSUED` на `USED`.

При временном сбое PostgreSQL обработчик повторяет запись. Невалидные сообщения и конфликты с сохранёнными заказами попадают в лог и пропускаются. [Swagger Ticket](http://127.0.0.1:8083/docs/index.html) доступен на HTTP-порту 8083. Порт gRPC — 50053.

| HTTP | gRPC | Результат |
|---|---|---|
| `GET /orders/1/tickets?userId=3` | GetTicketsByOrderID | Билеты по заказу. Пока оплата обрабатывается, список может быть пустым |
| `GET /tickets/2/qr?userId=3` | GetTicketQR | PNG действующего билета |
| `POST /tickets/use` | UseTicket | Погашение билета, статус `USED` |

В примере замени номера заказа, пользователя, билета и мероприятия своими. Открой ссылку на QR в браузере или скачай PNG. Отсканируй изображение и передай полученный текст в поле `token`.

```sh
curl -f 'http://127.0.0.1:8083/orders/1/tickets?userId=3'
curl -f 'http://127.0.0.1:8083/tickets/2/qr?userId=3' -o ticket.png
curl -H 'Content-Type: application/json' -d '{"eventId":"1","token":"КОД_ИЗ_QR"}' http://127.0.0.1:8083/tickets/use
```

Повторное погашение возвращает HTTP 404. Использованный билет остаётся в списке, его QR больше не выдаётся. В учебной версии нет аутентификации покупателя и контролёра. Используй API только локально.

Проверка из корня проекта в другом терминале

```sh
docker compose exec ticket-db psql -U admin -d tickets_db -c 'SELECT id, order_id, event_id, seat_id, status FROM tickets ORDER BY id'
make -C ticket cov
```

Интеграционный тест использует временные схему PostgreSQL и топик Kafka.

## Порты Docker Compose

| Контейнер | Адрес с компьютера | База или назначение |
|---|---|---|
| catalog-db | 127.0.0.1:15432 | catalog_db |
| booking-db | 127.0.0.1:15433 | orders_db |
| ticket-db | 127.0.0.1:15434 | tickets_db |
| redis | 127.0.0.1:16379 | Для Booking |
| kafka | 127.0.0.1:19092 | Для Booking и Ticket |
| kafka-ui | 127.0.0.1:8081 | Интерфейс Kafka |

Для запуска инфраструктуры без приложений выполни `make infra`. В сети Compose адрес Kafka — `kafka:9094`. Учебное руководство в `docs/Students.md` описывает исходный Students. При работе с TicketFlow используй команды и порты из этого README.

## Генерация API Catalog, Booking и Ticket

Для генерации нужны `protoc` и четыре Go-плагина. Проверь компилятор командой `protoc --version`. Если его нет, на macOS можно установить его через `brew install protobuf`. В TicketFlow проверена версия 31.1.

Один раз установи плагины из `catalog/go.mod`, выполнив из корня проекта

```sh
mkdir -p "$HOME/.local/bin"
export PATH="$HOME/.local/bin:$PATH"
GOBIN="$HOME/.local/bin" go -C catalog install -mod=readonly tool
```

Если в новом терминале `~/.local/bin` отсутствует в `PATH`, добавь строку с `export` в `~/.zshrc`.

После изменения файлов `.proto` запусти из корня проекта

```sh
make generate-api
```

Скрипт генерирует Go-код для gRPC, HTTP-шлюз и описание OpenAPI в `catalog/internal/pb`, `booking/internal/pb` и `ticket/internal/pb`. Общий файл `swagger/ticketflow.swagger.json` создаётся той же командой из трёх контрактов. Контейнер читает его из папки `swagger`, поэтому после генерации достаточно обновить страницу. Маршруты прокси определены в `swagger/nginx.conf.template`. Редактируй исходные файлы `.proto`, поскольку повторная генерация перезаписывает код и Swagger.
