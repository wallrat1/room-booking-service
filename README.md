[![Review Assignment Due Date](https://classroom.github.com/assets/deadline-readme-button-22041afd0340ce965d47ae6ef1cefeee28c7c493a6346c4f15d667ab976d596c.svg)](https://classroom.github.com/a/uvnTmvcw)
Room Booking Service

Сервис бронирования переговорок на Go с PostgreSQL и JWT-аутентификацией.

Проект реализует обязательную часть тестового задания: /_info, /dummyLogin, работу с переговорками, расписаниями, слотами и бронями, ролевую модель admin/user, UTC-время, а также дополнительные пункты: /register, /login, Swagger, нагрузочное тестирование и конфигурацию линтера. Спецификация API, обязательные эндпоинты, роли, формат JWT и ключевые бизнес-ограничения заданы в api.yaml и TASK.md.

Функциональность

Реализованы следующие сценарии:

POST /dummyLogin — получение тестового JWT по роли admin или user
POST /register — регистрация пользователя по email, паролю и роли
POST /login — авторизация по email и паролю
GET /rooms/list — список переговорок
POST /rooms/create — создание переговорки
POST /rooms/{roomId}/schedule/create — создание расписания переговорки
GET /rooms/{roomId}/slots/list?date=YYYY-MM-DD — список свободных слотов на дату
POST /bookings/create — создание брони на слот
GET /bookings/my — список будущих броней текущего пользователя
POST /bookings/{bookingId}/cancel — отмена своей брони
GET /bookings/list — список всех броней с пагинацией
GET /_info — healthcheck

Это соответствует набору эндпоинтов из спецификации, включая обязательные /_info и /dummyLogin, а также дополнительную auth-часть /register и /login.

Ролевая модель

Поддерживаются две роли:

admin — создание переговорок, создание расписаний, просмотр всех броней
user — просмотр переговорок и слотов, создание своих броней, просмотр своих броней, отмена своих броней

Администратор не может создавать брони. user_id для бронирования всегда берётся из JWT, а не из тела запроса.

Основные бизнес-правила

В проекте соблюдаются следующие ограничения:

один слот может иметь только одну активную бронь;
слоты одной переговорки не пересекаются;
если у переговорки нет расписания, слоты для неё не создаются и slots/list возвращает пустой список;
все даты и время хранятся и обрабатываются в UTC;
нельзя создать бронь на слот, начало которого уже в прошлом;
отмена брони идемпотентна;
/bookings/my возвращает только будущие брони пользователя;
длительность слота фиксирована и равна 30 минутам.
Архитектура

Использована простая прикладная структура:

controller/http -> service -> repo -> postgres

controller — HTTP-хендлеры, middleware, router
service — прикладная логика
repo — интерфейсы доступа к данным
repo/pgdb — PostgreSQL-реализации
entity — сущности системы
pkg — технические пакеты (jwt, postgres, hasher, mirotalk, httpserver)
Ключевое решение по слотам

Слот — это не вычисляемый на лету временной интервал, а полноценная запись в БД со стабильным UUID. Это важно, потому что бронирование происходит по slotId, а по условиям задания слоты должны быть сохранены в базе. Кроме того, самый нагруженный эндпоинт в системе — GET /rooms/{roomId}/slots/list?date=..., и в 99.9% случаев пользователи запрашивают слоты в пределах ближайших 7 дней.

Генерация и окно слотов

После создания расписания сервис сразу генерирует слоты на 14 дней вперёд и сохраняет верхнюю границу покрытия для переговорки. При запросе списка слотов сервис проверяет, покрывает ли уже сгенерированный диапазон запрошенную дату. Если дата выходит за пределы текущего покрытия, сервис догенерирует недостающий хвост окна и обновляет сохранённую верхнюю границу. После этого выполняется обычное чтение свободных слотов из таблицы slots.

Подход выбран по двум причинам:

он сохраняет стабильные slotId;
он разгружает hot endpoint slots/list, который по ТЗ является самым нагруженным и имеет целевой ориентир по времени ответа около 200 мс.
Аутентификация
/dummyLogin

Используется для быстрого получения тестового JWT. Для каждой роли используется фиксированный UUID, что позволяет стабильно тестировать сценарии, связанные с владельцем брони. JWT содержит как минимум user_id и role. Это обязательный эндпоинт по заданию.

/register и /login

Дополнительно реализованы регистрация и авторизация по email/паролю. При регистрации создаётся пользователь в БД, пароль сохраняется в виде хеша. При логине проверяются email и пароль, после чего возвращается JWT. Это соответствует дополнительному заданию.

Таблицы БД

Основные таблицы:

users
rooms
schedules
slots
bookings

Ключевые ограничения:

users.email — уникален;
schedules.room_id — уникален;
slots(room_id, start_at, end_at) — уникальны;
partial unique index на bookings(slot_id) для status='active' гарантирует одну активную бронь на слот.
Технологии
Go
PostgreSQL
Chi
pgx
JWT
Swagger (swaggo/swag)
golangci-lint
k6 для нагрузочного тестирования
Структура проекта
cmd/app                 точка входа
config                  конфигурация
internal/app            сборка приложения
internal/controller     HTTP-слой
internal/entity         сущности
internal/repo           интерфейсы репозиториев
internal/repo/pgdb      PostgreSQL-реализация
internal/service        бизнес-логика
internal/mocks          моки для unit-тестов
pkg/httpserver          HTTP server wrapper
pkg/postgres            подключение к PostgreSQL
pkg/jwt                 JWT
pkg/hasher              хеширование паролей
pkg/mirotalk            клиент conference link
migrations              SQL-миграции
e2e_tests/integration   интеграционные/E2E-тесты
load                    k6-скрипты
docs                    swagger docs
Конфигурация

Пример переменных окружения:

APP_NAME=room-booking-service
APP_ENV=local

HTTP_PORT=8080
HTTP_READ_TIMEOUT=5s
HTTP_WRITE_TIMEOUT=5s
HTTP_SHUTDOWN_TIMEOUT=10s

POSTGRES_HOST=localhost
POSTGRES_PORT=5432
POSTGRES_DB=room_booking
POSTGRES_USER=postgres
POSTGRES_PASSWORD=postgres
POSTGRES_SSLMODE=disable

JWT_SECRET=super-secret-for-local-dev
JWT_TTL=24h

SALT=secret
Запуск
Docker Compose
docker compose up --build

Сервис доступен по адресу:

http://localhost:8080

Спецификация API также использует http://localhost:8080 как базовый адрес.

Healthcheck
curl http://localhost:8080/_info
Swagger

Swagger генерируется на основе аннотаций в коде через swaggo/swag, что соответствует дополнительному заданию.

Генерация:

swag init -g cmd/app/main.go -o docs --parseInternal

UI:

http://localhost:8080/swagger/index.html
Линтер

Для статического анализа используется golangci-lint, конфигурация находится в .golangci.yml, что соответствует дополнительному заданию.

Запуск:

make lint

или

golangci-lint run ./...
Тестирование
Unit-тесты

Сервисный слой покрыт unit-тестами с моками. Покрываются сценарии:

auth: DummyLogin, Register, Login
room: CreateRoom, ListRooms
schedule: роли, валидация, существование комнаты, повторное создание, генерация стартового окна
slot: чтение в пределах окна и догенерация за его пределами
booking: создание, конфликт, бронь в прошлом, список своих броней, отмена, идемпотентность
Интеграционные/E2E-тесты

Покрыты обязательные сценарии из задания:

создание переговорки → создание расписания → создание брони пользователем
отмена брони пользователем

Запуск:

go test ./...
Нагрузочное тестирование

Для нагрузочного тестирования используется k6. В качестве основного сценария выбран hot endpoint GET /rooms/{roomId}/slots/list?date=..., так как именно он указан в задании как наиболее нагруженный.

Скрипт находится в load/k6_slots.js.

Запуск:

k6 run load/k6_slots.js

Краткий результат теста:

среднее время ответа: 4.75 ms
медиана: 4.38 ms
p95: 7.96 ms
p99: 11.28 ms
доля ошибочных запросов: 0%
средняя пропускная способность: 88.62 req/s

Результат укладывается в ориентир по времени ответа для самого нагруженного эндпоинта.

Примеры запросов
Получить тестовый токен
curl -X POST http://localhost:8080/dummyLogin \
  -H "Content-Type: application/json" \
  -d '{"role":"admin"}'
Зарегистрировать пользователя
curl -X POST http://localhost:8080/register \
  -H "Content-Type: application/json" \
  -d '{
    "email":"user@example.com",
    "password":"qwerty123",
    "role":"user"
  }'
Войти
curl -X POST http://localhost:8080/login \
  -H "Content-Type: application/json" \
  -d '{
    "email":"user@example.com",
    "password":"qwerty123"
  }'
Создать переговорку
curl -X POST http://localhost:8080/rooms/create \
  -H "Authorization: Bearer <admin-token>" \
  -H "Content-Type: application/json" \
  -d '{
    "name":"Room A",
    "description":"First room",
    "capacity":6
  }'
Создать расписание
curl -X POST http://localhost:8080/rooms/<roomId>/schedule/create \
  -H "Authorization: Bearer <admin-token>" \
  -H "Content-Type: application/json" \
  -d '{
    "roomId":"<roomId>",
    "daysOfWeek":[1,2,3,4,5],
    "startTime":"09:00",
    "endTime":"18:00"
  }'
Получить свободные слоты
curl "http://localhost:8080/rooms/<roomId>/slots/list?date=2026-04-10" \
  -H "Authorization: Bearer <token>"
Создать бронь
curl -X POST http://localhost:8080/bookings/create \
  -H "Authorization: Bearer <user-token>" \
  -H "Content-Type: application/json" \
  -d '{
    "slotId":"<slotId>"
  }'
Получить свои брони
curl http://localhost:8080/bookings/my \
  -H "Authorization: Bearer <user-token>"
Отменить бронь
curl -X POST http://localhost:8080/bookings/<bookingId>/cancel \
  -H "Authorization: Bearer <user-token>"
Получить все брони
curl "http://localhost:8080/bookings/list?page=1&pageSize=20" \
  -H "Authorization: Bearer <admin-token>"
Принятые решения
слоты хранятся в БД как materialized entities со стабильным UUID;
для каждой переговорки поддерживается окно уже сгенерированных слотов;
dummyLogin сохранён как обязательный тестовый способ получения JWT;
register/login реализованы как дополнительная auth-часть;
swagger генерируется из аннотаций в коде;
нагрузочный сценарий ориентирован на hot endpoint slots/list.
Итог

Проект реализует сервис бронирования переговорок в соответствии со спецификацией API и ключевыми бизнес-ограничениями задания: роли, JWT, UTC, materialized slots, идемпотентную отмену, горячий read endpoint для слотов, unit- и integration-тестирование, Swagger, линтер и нагрузочное тестирование.