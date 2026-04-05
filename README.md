[![Review Assignment Due Date](https://classroom.github.com/assets/deadline-readme-button-22041afd0340ce965d47ae6ef1cefeee28c7c493a6346c4f15d667ab976d596c.svg)](https://classroom.github.com/a/uvnTmvcw)
Room Booking Service

# Room Booking Service

Сервис бронирования переговорок на Go с PostgreSQL и JWT-аутентификацией.

Решение реализует обязательную часть задания:

- /_info
- /dummyLogin
- переговорки, расписания, слоты, брони
- роли admin/user
- UTC для дат и времени

Также реализованы дополнительные пункты:

- /register и /login
- опциональное createConferenceLink при создании брони
- Swagger
- нагрузочный сценарий k6
- конфигурация golangci-lint

Источник требований: TASK.md и api.yaml.

## Целевые метрики из ТЗ

- RPS: 100
- SLI успешности ответа: 99.9%
- Наиболее нагруженный эндпоинт: GET /rooms/{roomId}/slots/list
- Ориентир по времени ответа hot endpoint: около 200 ms

## Реализованные эндпоинты

- POST /dummyLogin
- POST /register
- POST /login
- GET /rooms/list
- POST /rooms/create
- POST /rooms/{roomId}/schedule/create
- GET /rooms/{roomId}/slots/list?date=YYYY-MM-DD
- POST /bookings/create
- GET /bookings/my
- POST /bookings/{bookingId}/cancel
- GET /bookings/list
- GET /_info

## Ролевая модель

- admin:
	- создание переговорок
	- создание расписаний
	- просмотр всех броней с пагинацией
- user:
	- просмотр переговорок и слотов
	- создание брони от своего имени
	- просмотр своих будущих броней
	- отмена своей брони

Администратор не может создавать брони.

## Бизнес-правила

- Один слот может иметь только одну активную бронь.
- Слоты одной переговорки не пересекаются.
- Если расписания у переговорки нет, список слотов пустой.
- Все даты и время обрабатываются в UTC.
- Бронь нельзя создать на слот, который уже начался в прошлом.
- Отмена брони идемпотентна.
- /bookings/my возвращает только будущие брони пользователя.
- Длительность слота фиксирована: 30 минут.

## Ключевое решение по слотам

Слоты хранятся в базе как materialized entities со стабильными UUID.

Почему так:

- Бронирование происходит по slotId, значит слоты должны существовать как записи в БД.
- Hot endpoint /rooms/{roomId}/slots/list работает как read из таблицы slots, без тяжелой генерации на каждый запрос.

### Окно генерации

- При создании расписания система генерирует слоты на 14 дней вперед.
- Для переговорки хранится last_date_generated.
- Если запрошенная дата выходит за окно, система догенерирует хвост до requestedDate+13 дней и обновляет last_date_generated.

## Опциональная конференц-ссылка

В /bookings/create поддерживается createConferenceLink.

- Если ссылка успешно получена от внешнего сервиса, она сохраняется в booking.
- Если внешний сервис временно недоступен, бронь все равно создается.
- Далее выполняются фоновые ретраи получения ссылки (до 3 попыток).

## Архитектура

Слои:

- controller/http
- service
- repo
- postgres

Структура:

- room-booking-service/cmd/app - точка входа
- room-booking-service/config - конфигурация
- room-booking-service/internal/controller - HTTP-слой
- room-booking-service/internal/service - бизнес-логика
- room-booking-service/internal/repo - интерфейсы репозиториев
- room-booking-service/internal/repo/pgdb - PostgreSQL-реализация
- room-booking-service/internal/entity - сущности
- room-booking-service/migrations - SQL-миграции
- room-booking-service/e2e_tests/integration - интеграционные тесты
- room-booking-service/docs - swagger-артефакты
- load - k6 скрипты

## База данных

Основные таблицы:

- users
- rooms
- schedules
- slots
- bookings

Ключевые ограничения:

- users.email уникален
- schedules.room_id уникален
- slots(room_id, start_at, end_at) уникальны
- partial unique index на bookings(slot_id) для status='active'

## Запуск

Из корня репозитория:

1. docker compose up --build

Сервис будет доступен на:

- http://localhost:8080

Healthcheck:

- GET http://localhost:8080/_info

## Конфигурация

Дефолтные значения задаются через docker-compose, а пример переменных есть в:

- room-booking-service/.env.example

## Swagger

UI:

- http://localhost:8080/swagger/index.html

Генерация:

1. cd room-booking-service
2. swag init -g cmd/app/main.go -o docs --parseInternal

## Тестирование

Unit-тесты (сервисный слой):

1. cd room-booking-service
2. go test ./internal/service/...

Покрытие сервисного слоя (локальный прогон):

1. cd room-booking-service
2. go test ./internal/service -cover

Интеграционные E2E сценарии:

- создание переговорки -> создание расписания -> создание брони
- отмена брони и повторная идемпотентная отмена

Запуск:

1. cd room-booking-service
2. go test ./e2e_tests/integration/...

Полный прогон:

1. cd room-booking-service
2. go test ./...

## Линтер

Из корня репозитория:

- make lint
- make lint-fix

Конфиг линтера:

- room-booking-service/.golangci.yml

## Нагрузочное тестирование

Скрипт:

- load/k6_slots.js

Сценарий сфокусирован на hot endpoint:

- GET /rooms/{roomId}/slots/list?date=...

Запуск:

1. k6 run load/k6_slots.js

Проверяемые пороги в скрипте:

- доля ошибок меньше 0.1%
- p95 меньше 200 ms
- p99 меньше 500 ms

## Дополнительные задания: статус

- Register/Login: выполнено
- Conference link: выполнено
- Makefile make up: выполнено
- Swagger: выполнено
- Нагрузочный сценарий: выполнено
- Конфиг линтера: выполнено