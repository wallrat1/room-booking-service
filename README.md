[![Review Assignment Due Date](https://classroom.github.com/assets/deadline-readme-button-22041afd0340ce965d47ae6ef1cefeee28c7c493a6346c4f15d667ab976d596c.svg)](https://classroom.github.com/a/uvnTmvcw)
Room Booking Service

# Room Booking Service

Сервис бронирования переговорок на Go с PostgreSQL и JWT-аутентификацией.

Проект реализует обязательную часть тестового задания: `/_info`, `/dummyLogin`, работу с переговорками, расписаниями, слотами и бронями, ролевую модель `admin/user`, UTC-время, а также дополнительные пункты: `/register`, `/login`, Swagger, нагрузочное тестирование и конфигурацию линтера.  

Спецификация API, обязательные эндпоинты, роли, формат JWT и ключевые бизнес-ограничения заданы в `api.yaml` и `TASK.md`.

---

## Функциональность

- POST /dummyLogin
- POST /register
- POST /login
- GET /rooms/list
- POST /rooms/create
- POST /rooms/{roomId}/schedule/create
- GET /rooms/{roomId}/slots/list
- POST /bookings/create
- GET /bookings/my
- POST /bookings/{bookingId}/cancel
- GET /bookings/list
- GET /_info

---

## Запуск

```bash
docker compose up --build
```

http://localhost:8080

---

## Healthcheck

```bash
curl http://localhost:8080/_info
```

---

## Swagger

```bash
swag init -g cmd/app/main.go -o docs --parseInternal
```

http://localhost:8080/swagger/index.html

---

## Примеры

```bash
curl -X POST http://localhost:8080/dummyLogin -d '{"role":"admin"}'
```
