# Students на Go. Как пройти от запроса до строки в базе

У приложения две операции. Можно добавить сразу нескольких студентов и можно запросить студентов по списку ID. **Начни с вопроса «где появляется ID Ани?»** В запросе его нет, в ответе на запись тоже. Чтобы найти ответ, пройдём через все слои.

Если хочется сразу поставить точки останова, перейди к [практикуму](#practice) и открой рядом [запросы для GoLand](students.http). Для первого знакомства достаточно прочитать разделы 1–3. Дальше можно возвращаться к нужной теме по ссылкам.

1. [Карта и запуск приложения](#map)
2. [Запись Ани и чтение по ID](#trace)
3. [Как читать Go на этом примере](#go)
4. [gRPC, HTTP, генерация и все маршруты](#grpc)
5. [Модели и преобразования](#models)
6. [PostgreSQL и SQL](#sql)
7. [Kafka и Redis](#events)
8. [Практикум в GoLand, curl, grpcurl и тесты](#practice)
9. [Что исправить и как написать свой проект](#own)

<a id="map"></a>
## 1. Как устроено приложение

Один запуск [main.go](../catalog/cmd/app/main.go) создаёт **один процесс Go**. Он принимает запросы по HTTP и gRPC, а параллельно читает Kafka. Вся логика студентов находится в одном экземпляре `StudentService`.

```text
HTTP JSON :8080 → chi → gRPC-Gateway ──┐
                                      ↓
gRPC-клиент ───────────────────→ gRPC :50051 → StudentServiceAPI ─┐
                                                                 ↓
Kafka :9092 → Consumer → StudentsInfoProcessor ────────────→ StudentService
                                                                 ↓
                                                             PGstorage
                                                                 ↓
                                                         PostgreSQL :5432
```

Стрелки показывают, кто кого вызывает. Для чтения ответ идёт обратно по той же цепочке. Запись через HTTP не проходит через Kafka. Kafka может инициировать запись сама, если другой клиент отправит сообщение в топик.

### Что означает слово «сервис» в разных местах

| Имя из кода | Что делает | Кто вызывает |
|---|---|---|
| [`StudentsService`](../api/students_api/students.proto#L7) | Описывает доступные по сети операции, их входы и выходы | По этому описанию генератор строит клиент и серверный интерфейс |
| [`StudentServiceAPI`](../catalog/internal/api/student_service_api/students_api.go#L16) | Реализует серверный интерфейс, переводит данные между protobuf и Go | gRPC-сервер |
| [`StudentService`](../catalog/internal/services/studentsService/student_service.go#L14) | Проверяет данные перед записью. Чтение передаёт хранилищу | API и процессор Kafka |
| [`PGstorage`](../catalog/internal/storage/pgstorage/pgstorage.go#L11) | Держит пул соединений, создаёт таблицу, пишет и читает строки | `StudentService` |
| [`StudentInfoUpsertConsumer`](../catalog/internal/consumer/students_Info_upsert_consumer/consume.go#L13) | Читает сообщения Kafka и разбирает JSON | Фоновая горутина в `AppRun` |
| [`StudentsInfoProcessor`](../catalog/internal/services/processors/students_info_processor/handle.go#L9) | Превращает одного студента в список из одного элемента и вызывает запись | Consumer |

**Проверка по коду.** В [config.yaml](../catalog/config.yaml) есть `GroupServiceSettings`. В [структуре Config](../catalog/config/config.go#L10) для него нет поля, в `main` нет инициализации, в proto нет методов групп. Функционала групп сейчас нет.

### Что происходит при старте

Открой [main.go, строки 13–24](../catalog/cmd/app/main.go#L13). Код читается сверху вниз. Сначала создаются объекты, затем запускаются обработчики.

1. `os.Getenv("configPath")` берёт путь из переменной окружения. [LoadConfig](../catalog/config/config.go#L37) читает YAML и заполняет Go-структуру. При ошибке `panic` останавливает запуск.
2. [InitPGStorage](../catalog/internal/bootstrap/pgstorage.go#L11) собирает адрес БД и вызывает `NewPGStorge` (так написано в коде). Тот создаёт пул и выполняет `CREATE TABLE IF NOT EXISTS`. Если PostgreSQL недоступна, программа остановится ещё до запуска HTTP.
3. [InitStudentService](../catalog/internal/bootstrap/student_service.go#L11) передаёт сервису хранилище и две границы длины имени из настроек.
4. [InitStudentsInfoProcessor](../catalog/internal/bootstrap/processors.go#L8) и [InitStudentInfoUpsertConsumer](../catalog/internal/bootstrap/consumers.go#L11) собирают цепочку Kafka. [InitStudentServiceAPI](../catalog/internal/bootstrap/students_api.go#L8) получает тот же `studentService`, что и процессор.
5. [AppRun](../catalog/internal/bootstrap/server.go#L22) запускает `go ...Consume(...)` и `go func() {...}()` для gRPC. В основной горутине работает HTTP-сервер. Все три части могут работать одновременно. Для шлюза нужен существующий файл по пути `swaggerPath`.

Папка `bootstrap` отвечает за сборку приложения. Для понимания **порядка вызовов** читай `main` снизу вверх по зависимостям. При старте хранилище создаётся первым, а при запросе до него доходят последним.

<a id="trace"></a>
## 2. Один студент проходит через весь код

### Записываем Аню

Отправляем `POST /studentInfo/upsert` с телом

```json
{"students":[{"name":"Аня","email":"anna@example.org","age":"20"}]}
```

| Шаг | Где поставить точку останова | Что увидишь |
|---|---|---|
| 1 | [students.pb.gw.go, 70 и 76](../catalog/internal/pb/students_api/students.pb.gw.go#L70) | Шлюз декодирует JSON в `protoReq`. Вызов `client.UpsertStudentInfos` отправляет gRPC-запрос |
| 2 | [upsert_student_info.go, 13 и 22](../catalog/internal/api/student_service_api/upsert_student_info.go#L13) | `req.Students` содержит одну protobuf-модель. `mapStudentInfo` копирует имя, email и возраст во внутреннюю структуру |
| 3 | [upsert.go, 11](../catalog/internal/services/studentsService/upsert.go#L11) | В `studentsInfos[0]` теперь `ID: 0`, `Name: "Аня"`, `Age: 20`. Ноль — начальное значение поля Go, его никто не назначал |
| 4 | [validate.go, 14](../catalog/internal/services/studentsService/validate.go#L14) | Проверяются имя, возраст и email каждого студента. Если хотя бы один не прошёл, функция возвращает ошибку, хранилище не вызывается |
| 5 | [add.go, 18](../catalog/internal/storage/pgstorage/add.go#L18) | Посмотри `queryText` и `args`. В SQL только три колонки. При вставке PostgreSQL выдаёт ID через `SERIAL` |
| 6 | [upsert_student_info.go, 17](../catalog/internal/api/student_service_api/upsert_student_info.go#L17) | Хранилище вернуло `nil`, API создаёт пустой ответ. Клиент получает `200 {}` |

**Куда делся ID?** Он остался в PostgreSQL. У запроса нет `RETURNING id`, код использует `Exec`, в сообщении ответа нет полей. Даже после записи в исходной структуре Go останется `ID: 0`. На пустой базе первый ID обычно равен 1, но полагаться на это нельзя.

### Читаем Аню

Теперь предположим, что в таблице есть строка с ID 1, а ID 99 нет. Отправляем `POST /studentInfo/get-by-ids` с телом `{"ids":["1","99"]}`.

1. [Обработчик API](../catalog/internal/api/student_service_api/get_student_info_by_ids.go#L13) получает `req.Ids` типа `[]uint64` и пишет ID в лог.
2. [Метод сервиса](../catalog/internal/services/studentsService/get_student_info_by_ids.go#L9) только вызывает `s.studentStorage.GetStudentInfoByIDs(ctx, IDs)`. Здесь нет кэша, фильтров или проверки существования каждого ID.
3. [Хранилище](../catalog/internal/storage/pgstorage/get.go#L11) строит `SELECT ... WHERE id IN ($1,$2)`, выполняет `Query` и в цикле `rows.Next()` считывает найденные строки.
4. [mapStudentInfoByResponce](../catalog/internal/api/student_service_api/get_student_info_by_ids.go#L23) копирует все четыре поля в protobuf. Шлюз сериализует ответ в JSON.

```json
{"studentInfos":[{"id":"1","name":"Аня","email":"anna@example.org","age":"20"}]}
```

Для ID 99 не будет ни ошибки, ни заглушки. Повтор одного ID в запросе не дублирует строку в результате. Порядок без `ORDER BY` не гарантирован. Пустой список или отсутствие совпадений дают `{"studentInfos":[]}`.

### Где запрос может остановиться

Эти результаты получены через сгенерированный HTTP-шлюз, gRPC и временную PostgreSQL. Условия в [validate.go](../catalog/internal/services/studentsService/validate.go#L12) зависят от [настроек](../catalog/config.yaml#L15).

| Изменение запроса | Последняя точка | Что увидит HTTP-клиент |
|---|---|---|
| `age: -1` | Декодер шлюза, отрицательное число не помещается в `uint64` | 400, `InvalidArgument` |
| `age: 0` у второго из двух студентов | `validateInfo` | 500, ни один из двух не записан |
| Имя из одной латинской буквы `A` | `validateInfo` | 500, текст про ограничение в 100 символов вводит в заблуждение |
| `{"students":[]}` | `ToSql()`, нет значений для `INSERT` | 500, запрос к таблице не отправлен |
| То же значение email, имя изменено на «Анна» | PostgreSQL, ограничение `UNIQUE` | 500, `SQLSTATE 23505`, в таблице по-прежнему «Аня» |

Почему часть ошибок клиента выглядит как сбой сервера? Декодер возвращает gRPC-статус `InvalidArgument`. В сервисе используются обычные `errors.New` и `fmt.Errorf`. API просто возвращает их наверх. gRPC присваивает им код `Unknown` (2), шлюз преобразует его в HTTP 500.

**Правила валидации.** В конфиге границы 1 и 50. Код отклоняет `len <= 1` и `len >= 50`, поэтому проходят **2–49 байт**. В Go `len(string)` считает байты UTF-8. У «А» два байта, у «A» один. Для «Аня» длина равна 6. Возраст допускается от 1 до 100 включительно. Для email проверяются 3–254 байта, `mail.ParseAddress`, ровно один `@` и длина части справа 1–253 байта. При ошибке email в текст по ошибке подставляется возраст.


<a id="go"></a>
## 3. Как читать Go на этом примере

В [upsert.go](../catalog/internal/services/studentsService/upsert.go#L9) всего несколько строк. Если разобрать их, остальной код станет легче читать.

```go
func (s *StudentService) UpsertStudentInfo(ctx context.Context, studentsInfos []*models.StudentInfo) error {
    if err := s.validateInfo(studentsInfos); err != nil {
        return err
    }
    return s.studentStorage.UpsertStudentInfo(ctx, studentsInfos)
}
```

- `func` объявляет функцию. Часть `(s *StudentService)` перед именем делает её методом. `s` — объект, у которого вызвали метод. Звёздочка в типе означает указатель на объект.
- `ctx context.Context` — параметр с именем `ctx` и типом `context.Context`. Через него вызов может передать отмену и срок выполнения в БД. В API он приходит от gRPC. Consumer начинает с `context.Background()` без срока. Сам по себе контекст таймаут не устанавливает.
- `[]*models.StudentInfo` читается слева направо. `[]` — срез, то есть список переменной длины. `*` — его элементы являются указателями. `models.StudentInfo` — структура из пакета `models`.
- `error` после закрывающей скобки — тип результата. При успехе здесь возвращают `nil`, при проблеме — значение ошибки.
- `if err := ...; err != nil` сначала вызывает проверку, потом проверяет её результат. `:=` объявляет переменную с типом, который определяет Go. Если сработал `return err`, до SQL выполнение не дойдёт.
- Последняя строка вызывает метод **другого объекта** и сразу возвращает его ошибку. Рекурсии нет. Посмотри, что стоит слева от точки — `s.studentStorage`.

### Как Go решает, чью реализацию вызвать

В [student_service.go](../catalog/internal/services/studentsService/student_service.go#L9) описан интерфейс `StudentStorage`. Это список необходимых методов.

```go
type StudentStorage interface {
    GetStudentInfoByIDs(ctx context.Context, IDs []uint64) ([]*models.StudentInfo, error)
    UpsertStudentInfo(ctx context.Context, studentInfos []*models.StudentInfo) error
}
```

В `StudentService` есть поле `studentStorage StudentStorage`. Первое слово — имя поля, второе — его тип. Любой тип с обоими методами нужных сигнатур подходит автоматически. В Go не нужно писать `implements`.

- При запуске [bootstrap](../catalog/internal/bootstrap/student_service.go#L13) передаёт конструктору `*pgstorage.PGstorage`. Метод записи попадёт в [add.go](../catalog/internal/storage/pgstorage/add.go#L12).
- При тестировании [SetupTest](../catalog/internal/services/studentsService/upsert_test.go#L21) передаёт `*mocks.StudentStorage`. Вызов окажется в [сгенерированной подмене](../catalog/internal/services/studentsService/mocks/mocks.go). PostgreSQL не нужна.

Это внедрение зависимостей. Код, собирающий приложение, выбирает реализацию и передаёт её в конструктор. Сервису достаточно знать, что она умеет делать. Тот же приём использован в [API](../catalog/internal/api/student_service_api/students_api.go#L10) и [процессоре](../catalog/internal/services/processors/students_info_processor/students_info_processor.go#L9). API требует два метода сервиса, процессору достаточно одного.

**Упражнение в GoLand.** Перейди к определению `s.studentStorage.UpsertStudentInfo`. Если попал в интерфейс, выбери действие **Go to Implementation**. Среди реализаций найди `*PGstorage`. Именно такой переход придётся делать при чтении похожих проектов.

### Ещё десять конструкций из проекта

| Что встретилось | Как читать |
|---|---|
| `package studentsService` | Файлы пакета компилируются вместе. Тип можно объявить в одном файле, а его методы разместить в других |
| `StudentService` и `validateInfo` | Заглавная первая буква открывает имя для других пакетов, строчная оставляет внутри пакета |
| `NewStudentService(...)` | Обычная функция, создающая и заполняющая структуру. Префикс `New` — соглашение |
| `&models.StudentInfo{...}` | Создать структуру и получить её адрес. Неуказанные поля получают начальные значения типа |
| `*studentsApi` в `main` | В выражении звёздочка получает значение по указателю. `AppRun` принимает API по значению, внутри он передаёт `&api` серверу |
| `rows, err := ...` | Два результата одного вызова. Сначала обрабатываем ошибку, потом используем строки |
| `for _, info := range infos` | Перебрать элементы. Индекс не нужен, поэтому вместо переменной указан `_` |
| `lo.Map(in, func(...) ... {...})` | Для каждого элемента вызвать функцию и собрать новый срез. Здесь это копирование нужных полей |
| `go f()` и `defer r.Close()` | Первое запускает функцию в отдельной горутине. Второе откладывает закрытие до выхода из текущей функции |
| `args...` | Передать элементы среза как отдельные аргументы функции. С двумя значениями получится вызов вида `Exec(ctx, sql, name, email)` |

<a id="grpc"></a>
## 4. gRPC, HTTP и генерация

gRPC позволяет клиенту вызвать метод на сервере. Обе стороны заранее знают имя метода и структуру сообщений. Это соглашение записано в [students.proto](../api/students_api/students.proto). Protobuf описывает типы и способ кодирования данных. Оба метода здесь **унарные** — один запрос и один ответ, даже когда в запросе список из ста студентов.

### Все HTTP-маршруты

Базовый адрес при локальном запуске — `http://localhost:8080`.

| Метод и путь | Куда ведёт | Что возвращает |
|---|---|---|
| `POST /studentInfo/upsert` | `UpsertStudentInfos` | При успехе `{}` |
| `POST /studentInfo/get-by-ids` | `GetStudentInfoByIDs` | `{"studentInfos":[...]}` |
| `GET /swagger.json` | `http.ServeFile` в [server.go](../catalog/internal/bootstrap/server.go#L59) | [Описание API в OpenAPI v2](../catalog/internal/pb/swagger/students_api/students.swagger.json) |
| `GET /docs/*` | `httpSwagger.Handler` | Интерфейс Swagger UI и его файлы, открыть [страницу документации](http://localhost:8080/docs/index.html) |

У бизнес-операций стиль RPC поверх HTTP. Даже чтение использует `POST`, потому что так указан маршрут в proto и список ID приходит в теле. Отдельных методов удаления, получения всех студентов и обновления по ID нет.

### Как из одной записи в proto получается ручка

```proto
rpc GetStudentInfoByIDs (GetStudentInfoByIDsRequest) returns (GetStudentInfoByIDsResponse) {
    option (google.api.http) = {
        post: "/studentInfo/get-by-ids"
        body: "*"
    };
}
```

`rpc` задаёт метод и пару типов. Аннотация `google.api.http` добавляет HTTP-маршрут. `body: "*"` здесь означает, что всё сообщение запроса берётся из JSON-тела. В `repeated uint64 ids = 1;` слово `repeated` означает список, `uint64` — целое без знака, `1` — номер поля в бинарном формате. У уже используемых полей при развитии API сохраняй номера.

**Прямой gRPC.** В [server.go](../catalog/internal/bootstrap/server.go#L35) сервер слушает `:50051`. Вызов `RegisterStudentsServiceServer(s, &api)` регистрирует объект с реализацией методов. Клиент вызывает `/students.service.v1.StudentsService/GetStudentInfoByIDs` или `/students.service.v1.StudentsService/UpsertStudentInfos`. HTTP-порт 8080 в этом варианте не участвует.

**HTTP.** В [runGatewayServer](../catalog/internal/bootstrap/server.go#L48) роутер chi сам отдаёт Swagger. Остальные пути передаются через `r.Mount("/", mux)` шлюзу. `RegisterStudentsServiceHandlerFromEndpoint` создаёт gRPC-клиента к `:50051` без TLS. Внутри одного процесса запрос действительно проходит через сетевой gRPC-вызов. В сгенерированном коде есть и вариант `RegisterStudentsServiceHandlerServer` с прямым вызовом обработчика, но приложение выбирает `FromEndpoint`.

Чтобы увидеть весь переход, пройди по ссылкам для чтения по ID.

1. [Регистрация HTTP-пути](../catalog/internal/pb/students_api/students.pb.gw.go#L178) выбирает обработчик по методу и пути.
2. [Декодирование и вызов клиента](../catalog/internal/pb/students_api/students.pb.gw.go#L38) превращают JSON в `GetStudentInfoByIDsRequest`.
3. [Клиент](../catalog/internal/pb/students_api/students_grpc.pb.go#L42) вызывает `cc.Invoke` с полным именем RPC.
4. [Серверный обработчик](../catalog/internal/pb/students_api/students_grpc.pb.go#L105) распаковывает запрос и вызывает метод зарегистрированного объекта.
5. [Первая строка прикладного кода](../catalog/internal/api/student_service_api/get_student_info_by_ids.go#L14) пишет список ID в лог. Дальше идёт уже знакомый путь до PostgreSQL.

### Что писать руками, а что генерировать

| Файл | Назначение |
|---|---|
| [student_model.proto](../api/models/student_model.proto) и [students.proto](../api/students_api/students.proto) | Здесь вручную меняют поля, операции и HTTP-пути |
| [student_model.pb.go](../catalog/internal/pb/models/student_model.pb.go) и [students.pb.go](../catalog/internal/pb/students_api/students.pb.go) | Сгенерированные структуры Go для моделей, запросов и ответов |
| [students_grpc.pb.go](../catalog/internal/pb/students_api/students_grpc.pb.go#L65) | Клиент, серверный интерфейс, регистрация, диспетчеризация методов |
| [students.pb.gw.go](../catalog/internal/pb/students_api/students.pb.gw.go) | HTTP-обработчики, преобразование запросов и ответов |
| [students.swagger.json](../catalog/internal/pb/swagger/students_api/students.swagger.json) | Описание двух бизнес-операций для Swagger UI |
| [students_api.go](../catalog/internal/api/student_service_api/students_api.go#L16) и соседние файлы | Написанная вручную реализация gRPC. Встроенный `UnimplementedStudentsServiceServer` даёт стандартное поведение для ещё не реализованных методов |

Для обычного запуска всё уже сгенерировано. Если меняешь контракт, используй `make generate-api`. Посмотри [Makefile](../Makefile), [команды](../scripts/command.mk) и [generate.sh](../scripts/generate.sh). Нужны `protoc` и доступные в `PATH` плагины `protoc-gen-go`, `protoc-gen-go-grpc`, `protoc-gen-grpc-gateway`, `protoc-gen-openapiv2`. Проверь вывод всех вызовов и изменения в `internal/pb`. [buf.gen.yaml](../buf.gen.yaml) указывает другую папку `gen/go` и не описывает генерацию Swagger. Для этого проекта ориентируйся на скрипт.

<a id="models"></a>
## 5. Почему у студента несколько моделей

| Тип | Содержимое | Зачем существует |
|---|---|---|
| [`StudentsUpsertModel`](../api/models/student_model.proto#L13) | `name, email, age` | Один студент во входящем API-запросе. Клиент ID не назначает |
| [`StudentsInfoModel`](../api/models/student_model.proto#L6) | `id, name, email, age` | Один студент в ответе API |
| [`models.StudentInfo`](../catalog/internal/models/models.go#L3) | `ID uint64, Name string, Email string, Age uint64` | Внутренний тип сервиса. В него же consumer декодирует Kafka-сообщение |
| [`pgstorage.StudentInfo`](../catalog/internal/storage/pgstorage/models.go#L3) | Те же поля с тегами `db` | Промежуточный тип при записи. При чтении `Scan` заполняет сразу внутреннюю модель |

Ещё четыре типа — оболочки сообщений из [students.proto](../api/students_api/students.proto#L23).

| Операция | Вход | Выход |
|---|---|---|
| Запись | `GetStudentInfoUpsertRequest.students` — список `StudentsUpsertModel` | `GetStudentInfoUpsertResponce` — пустое сообщение. Написание `Responce` сохранено из кода |
| Чтение | `GetStudentInfoByIDsRequest.ids` — список `uint64` | `GetStudentInfoByIDsResponse.studentInfos` — список `StudentsInfoModel` |

Один и тот же студент выглядит по-разному на границах приложения. В запросе HTTP он внутри `students`. Шлюз переводит protobuf JSON в типизированные поля Go. Для `uint64` шлюз принимает числа и десятичные строки, а в JSON-ответе пишет строки. В Kafka используется стандартный `encoding/json` и обычная структура Go без тегов `json`. Там передавай возраст **числом**.

Преобразование в API позволяет позже добавить внутреннее поле, которое не нужно отдавать клиенту. Отдельная модель хранилища в нынешнем коде даёт мало пользы. Теги `db` сами по себе ничего не выполняют. Порядок колонок явно задан при построении SQL и в `rows.Scan`.


<a id="sql"></a>
## 6. Вся работа с PostgreSQL

[pgstorage.go](../catalog/internal/storage/pgstorage/pgstorage.go#L15) вызывает `pgxpool.ParseConfig` и `pgxpool.NewWithConfig`. Пул даёт параллельным запросам возможность брать и повторно использовать подключения. Настройки берутся из `database` в YAML. Поле `ssl_mode` загружается, но [сборка строки подключения](../catalog/internal/bootstrap/pgstorage.go#L13) его не добавляет.

### Таблица

[initTables](../catalog/internal/storage/pgstorage/pgstorage.go#L37) при каждом запуске выполняет эквивалент следующего SQL.

```sql
CREATE TABLE IF NOT EXISTS studentsInfo (
    id    SERIAL PRIMARY KEY,
    name  VARCHAR(100) NOT NULL,
    email VARCHAR(255) UNIQUE NOT NULL,
    age   INT
);
```

PostgreSQL приводит идентификаторы без двойных кавычек к нижнему регистру. В списке таблиц ищи `studentsinfo`. `SERIAL` создаёт целочисленный столбец со значением по умолчанию из последовательности. Пропуски в ID возможны, например после неудачной вставки. `UNIQUE` запрещает повтор email. База разрешает `NULL` в возрасте, хотя сервис требует 1–100. В коде нет отдельных миграций. Изменение этого `CREATE TABLE IF NOT EXISTS` не изменит уже созданную таблицу.

### Как получается SQL

В [add.go](../catalog/internal/storage/pgstorage/add.go#L25) библиотека Squirrel помогает собрать запрос. `Insert` выбирает таблицу, `Columns` задаёт порядок полей, цикл добавляет по `Values` для каждого студента. `PlaceholderFormat(squirrel.Dollar)` задаёт параметры PostgreSQL. Для двух студентов результат `ToSql()` выглядит так.

```sql
INSERT INTO studentsInfo (name,email,age)
VALUES ($1,$2,$3),($4,$5,$6);
```

`args` содержит отдельно шесть значений в порядке колонок. `db.Exec(ctx, queryText, args...)` посылает их драйверу. Вся пачка вставляется одним SQL-оператором. Если один email конфликтует с существующей строкой, вся вставка не проходит. В SQL нет ни `UPDATE`, ни `ON CONFLICT`. Название `Upsert` обещает больше, чем делает код.

В [get.go](../catalog/internal/storage/pgstorage/get.go#L32) выражение `squirrel.Eq{IDСolumnName: IDs}` получает список и превращается в условие `IN`.

```sql
SELECT id, name, email, age FROM studentsInfo WHERE id IN ($1, $2);
```

`db.Query` возвращает набор строк. `rows.Next()` переключает текущую строку. В `rows.Scan(&s.ID, &s.Name, &s.Email, &s.Age)` передаются адреса полей, чтобы драйвер мог записать туда значения. Порядок должен совпадать с `SELECT`. `append(students, &s)` добавляет указатель на очередную заполненную структуру в результат.

<a id="events"></a>
## 7. Что делают Kafka и Redis

### Kafka — ещё один вход в запись

Представь, что система приёмной комиссии уже знает о зачислении Олега. Внешняя программа может отправить в Kafka одно сообщение. В Students такого отправителя нет, реализовано только чтение.

| Параметр | Значение из проекта |
|---|---|
| Брокер с компьютера | `localhost:9092` |
| Брокер внутри сети Compose | `kafka:9094` |
| Имя входного топика | `studens_info_upsert` — именно `studens`, с пропущенной буквой |
| Группа читателей | `StudentService_group` |
| Настроенный второй топик | `studens_info_event`, публикации или чтения через это поле нет |
| Kafka UI | [localhost:8081](http://localhost:8081), если запущен `kafka-ui` |

Топик — именованный поток сообщений. Группа читателей позволяет нескольким экземплярам делить работу между собой. Kafka хранит позицию чтения группы для каждого раздела топика.

В Kafka UI выбери входной топик или создай его под точным именем из [config.yaml](../catalog/config.yaml#L12). Для локальной проверки с одним брокером хватит одного раздела и одной реплики. Отправь в поле **Value** один JSON-объект.

```json
{"name":"Олег","email":"oleg@example.org","age":21}
```

1. [Consume](../catalog/internal/consumer/students_Info_upsert_consumer/consume.go#L13) создаёт `kafka.Reader`, в цикле ждёт `ReadMessage(ctx)` и берёт полезную нагрузку `msg.Value`.
2. `var studentInfo *models.StudentInfo` создаёт пока пустой указатель. `json.Unmarshal(msg.Value, &studentInfo)` может выделить структуру для входящего объекта и записать её адрес в переменную.
3. [Handle](../catalog/internal/services/processors/students_info_processor/handle.go#L9) передаёт `[]*models.StudentInfo{studentsInfo}` в тот же `UpsertStudentInfo`, что вызывается из API. Внешняя обёртка `{"students":[...]}` здесь не нужна. Даже если передать `id`, запрос вставки его отбросит.
4. Результат смотри в PostgreSQL или логах. HTTP-ответа нет. При успехе этот код также не отправляет событие в другой топик.

**Риск потери обработки.** В версии `kafka-go v0.4.49` из [go.mod](../catalog/go.mod#L12) метод `ReadMessage` при заданном `GroupID` сам вызывает `CommitMessages` до возврата сообщения. Группа уже продвинула позицию, когда код приступает к разбору JSON. При сбое БД consumer логирует ошибку и идёт дальше. Для своей реализации можно использовать `FetchMessage` и подтверждать позицию после успешной обработки. Понадобятся правила повторов, обработки битых сообщений и защита от дублей. Если подтвердить более позднее сообщение того же раздела, можно пропустить предыдущее.

В текущем цикле после ошибки чтения отсутствует `continue` или выход при отмене контекста. Ещё один крайний случай — JSON `null`. Разбор может вернуть `nil` вместо студента без ошибки, а `validateInfo` обращается к `info.Name` без проверки. В своей версии проверь вход до вызова сервиса.

### Redis

В [docker-compose.yaml](../docker-compose.yaml#L4) есть Redis на порту 6379 с томом данных и проверкой `PING`. Клиента Redis, настроек подключения, чтения ключей и записи в кэш в Go-коде нет. Два одинаковых запроса по ID сейчас оба доходят до PostgreSQL. Для запуска приложения Redis можно пропустить.

Если в своём проекте захочешь потренировать кэширование, начни с чтения одной записи по ID. При отсутствии ключа загрузи её из БД и сохрани с ограниченным сроком жизни. При изменении записи удаляй старый ключ. Это упражнение для будущего проекта.

<a id="practice"></a>
## 8. Практикум

### Сначала без инфраструктуры

Из папки `catalog` с Go версии из [go.mod](../catalog/go.mod#L3) или совместимой более новой запусти

```sh
go test -v ./internal/services/studentsService
go test ./...
```

В [upsert_test.go](../catalog/internal/services/studentsService/upsert_test.go#L21) перед каждым из трёх тестов создаётся новое хранилище-заглушка. `EXPECT().UpsertStudentInfo(...).Return(nil)` означает «ожидаю вызов с этими параметрами, верну успех». Второй тест подставляет ошибку хранилища и проверяет её возврат. Третий передаёт пустое имя, вызова хранилища не ожидается. Границы имени в тестах 0 и 100, в приложении 1 и 50. Тесты не проверяют настоящий SQL.

Самый короткий путь в отладчике — поставить точку на [upsert.go, 11](../catalog/internal/services/studentsService/upsert.go#L11) и запустить **Debug** рядом с `TestExampleTestSuite`. В успешном тесте зайди в `validateInfo`, затем в `s.studentStorage.UpsertStudentInfo`. Во втором месте ты окажешься в моке. В тесте пустого имени исполнение туда вообще не попадёт.

### Запуск с контейнерами

[Compose](../docker-compose.yaml) запускает инфраструктуру. Само Go-приложение запускается на компьютере отдельно. Проверь, что используешь учебную БД и свободные порты. Для Docker Compose из корня проекта достаточно

```sh
docker compose up -d postgres kafka kafka-ui
docker compose ps
```

Дождись готовности PostgreSQL и Kafka. Если используешь Podman, в проекте есть `make up` и `make down`. Они вызывают `podman-compose` для всего набора контейнеров, включая Redis.

```sh
cd catalog
configPath="$PWD/config.yaml" \
swaggerPath="$PWD/internal/pb/swagger/students_api/students.swagger.json" \
go run ./cmd/app
```

Для **GoLand** создай Go Build с каталогом `catalog/cmd/app`, рабочей директорией `catalog` и двумя переменными окружения. Можно использовать относительные пути `configPath=./config.yaml` и `swaggerPath=./internal/pb/swagger/students_api/students.swagger.json`. Имена чувствительны к регистру. В [.vscode/launch.json](../.vscode/launch.json) пути заданы относительно корня проекта.

Открой [Swagger UI](http://localhost:8080/docs/index.html) или [students.http](students.http). В GoLand запускай блоки по одному зелёной кнопкой. Запрос №2 создаёт строку в базе, №4 проверяет дубликат. Для повторного прогона смени `@email`. Во втором терминале из корня проекта выполни команды ниже.

```sh
curl -i http://localhost:8080/studentInfo/upsert \
  -H 'Content-Type: application/json' \
  -d '{"students":[{"name":"Аня","email":"anna@example.org","age":"20"}]}'

docker compose exec postgres psql -U admin -d students \
  -c 'SELECT id, name, email, age FROM studentsinfo ORDER BY id;'

# Замени 1 на ID из SELECT
curl -i http://localhost:8080/studentInfo/get-by-ids \
  -H 'Content-Type: application/json' \
  -d '{"ids":["1","99"]}'
```

### Как вызвать gRPC напрямую

Если установлен `grpcurl`, выполни из корня проекта команду ниже. Сервер не включает gRPC reflection, поэтому передаём описание API явно. `-plaintext` соответствует локальному серверу без TLS.

```sh
grpcurl -plaintext -import-path ./api -proto students_api/students.proto \
  -d '{"ids":["1","99"]}' localhost:50051 \
  students.service.v1.StudentsService/GetStudentInfoByIDs
```

Поставь точки в [шлюзе](../catalog/internal/pb/students_api/students.pb.gw.go#L49) и [API](../catalog/internal/api/student_service_api/get_student_info_by_ids.go#L14). Сначала вызови `curl`, потом `grpcurl`. В первом случае сработают обе точки, во втором — только точка в API. Для Kafka поставь точки в [Handle](../catalog/internal/services/processors/students_info_processor/handle.go#L10) и в [upsert.go](../catalog/internal/services/studentsService/upsert.go#L11). Так видно, где сходятся пути записи.

Чтобы остановить свой запуск, нажми Ctrl+C в терминале приложения. Если контейнеры были подняты только для занятия, останови их через `docker compose stop postgres kafka kafka-ui`. Данные в томах сохранятся.

<a id="own"></a>
## 9. Как повторить архитектуру на своей теме

Для примера возьмём каталог книг. Сначала сформулируй, как отличить новую книгу от уже известной. Пусть в учебном каталоге одно издание определяется уникальным ISBN. Повторный ISBN должен обновить название. Теперь контракт можно проверить тестом.

| Students | Каталог книг |
|---|---|
| `StudentInfo{ID, Name, Email, Age}` | `Book{ID, Title, ISBN, Year}` |
| Уникальный `email` | Уникальный `isbn` |
| `StudentStorage` | `BookStorage` с `Save` и `GetByIDs` |
| `StudentService.validateInfo` | Проверка непустого названия, ISBN и допустимого года |
| `StudentsService` в proto | `BooksService` с `SaveBooks` и `GetBooksByIDs` |
| `/studentInfo/upsert` и `/studentInfo/get-by-ids` | `/books/save` и `/books/get-by-ids` |
| `StudentsInfoProcessor` | Импорт одной книги из сообщения `books_import` |

### В каком порядке писать

1. **Модель и действие.** Определи `Book`, вход для записи и результат. Реши, должен ли клиент получать ID сразу. Сделай один тест «сохраняю книгу, получаю ID».
2. **Сервис и интерфейс.** Напиши проверку данных и интерфейс хранения. Подставь простую реализацию в памяти. Проверь, что пустое название не доходит до хранилища, а повтор ISBN сохраняет прежний ID.
3. **База.** Реализуй интерфейс через `pgxpool`. Вынеси создание таблицы в миграцию. Проверь поведение с настоящим PostgreSQL, особенно конфликт ISBN.
4. **Контракт и gRPC.** Опиши вход и выход в proto, сгенерируй Go-код, напиши тонкий обработчик и зарегистрируй его. Проверь метод напрямую.
5. **HTTP.** Добавь аннотации, сгенерируй шлюз и Swagger. Сравни результаты одного и того же вызова по HTTP и gRPC.
6. **Импорт и кэш.** Когда первые пять шагов работают, добавь Kafka для загрузки книг из другого источника. Протестируй повтор сообщения. Redis подключай для конкретного сценария частых чтений.

Пример **для нового проекта**, если нужен настоящий upsert с возвратом ID одной книги.

```sql
INSERT INTO books (title, isbn, year)
VALUES ($1, $2, $3)
ON CONFLICT (isbn) DO UPDATE
SET title = EXCLUDED.title, year = EXCLUDED.year
RETURNING id;
```

Для такого SQL нужен уникальный индекс или ограничение на `isbn`. В Go результат можно считать через `db.QueryRow(ctx, sql, title, isbn, year).Scan(&id)`. ID должен пройти через возвращаемое значение хранилища, сервис и сообщение ответа proto. Так изменение одного требования затрагивает сразу несколько слоёв.

### Что стоит улучшить относительно Students

- Выбрать честное название `Create` или реализовать обновление при конфликте. Проверять пустой список и согласовать границы в конфиге, тестах и тексте ошибки. Для длины в символах считать руны через `utf8.RuneCountInString`, если правилу нужны именно кодовые точки.
- В API переводить ошибки валидации в `codes.InvalidArgument`, конфликт уникальности при создании в `codes.AlreadyExists`, неожиданные ошибки в `codes.Internal`. Подробности SQL оставлять в логах.
- В [get.go](../catalog/internal/storage/pgstorage/get.go#L17) после успешного `Query` добавить `defer rows.Close()` и проверить `rows.Err()` после цикла. Иначе можно принять частично полученный результат за полный.
- Согласовать типы с PostgreSQL. Например, `SERIAL` и `INT` имеют меньший диапазон, чем `uint64`. Предусмотреть завершение фонового цикла, остановку серверов и закрытие пула при выключении приложения.

### Проверь себя

1. Куда поставить одну точку останова, чтобы поймать запись и из Kafka, и из HTTP?
2. Почему при возрасте −1 сервис не вызывается, а при нуле вызывается?
3. Как проверить сервис без PostgreSQL и почему для проверки уникальности email этого мало?
4. Где надо изменить код, чтобы при создании вернуть новый ID?

<details>
<summary>Ответы</summary>

1. В `StudentService.UpsertStudentInfo`, [upsert.go, 11](../catalog/internal/services/studentsService/upsert.go#L11).
2. Отрицательное число не помещается в protobuf `uint64`. Ноль помещается и отклоняется бизнес-правилом.
3. Передать мок через `NewStudentService`. Ограничение `UNIQUE` реализовано в таблице, а мок выполняет только заданное ожидание.
4. Добавить `RETURNING id`, считать результат, изменить сигнатуры хранилища и сервиса, обновить вызывающий процессор, моки, тесты, ответ в proto и API. Для пачки определить, как сопоставлять возвращённые ID с входными записями, например по email.

</details>

