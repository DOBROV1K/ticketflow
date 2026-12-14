# TicketFlow

Учебный проект на Go для создания мероприятий, бронирования мест и выпуска билетов.

Стартовая структура основана на [Students](https://github.com/Domenick1991/students). В `catalog` пока работает исходный API студентов. Папки `booking` и `ticket` подготовлены для следующих сервисов.

## Проверка стартового проекта

Из корня репозитория запусти

```sh
cd catalog
go test ./...
```

[Разбор Students](docs/Students.md) и [запросы для GoLand](docs/students.http) помогут проследить, как запрос проходит от HTTP до PostgreSQL.
