# Go REST API

Простой REST API на Go, который запускается через Docker и работает на порту `7070`.

## Что внутри

- `GET /` — информация о сервисе
- `GET /api/health` — проверка, что сервис жив
- `GET /api/users` — список пользователей
- `POST /api/users` — создать пользователя
- `GET /api/users/{id}` — получить пользователя по id
- `PUT /api/users/{id}` — обновить пользователя
- `DELETE /api/users/{id}` — удалить пользователя

Данные пользователей хранятся в памяти, после перезапуска контейнера они пропадают.

## Как запустить

### Через Docker Compose

```bash
docker compose up --build -d
```

После запуска сервис будет доступен по адресу:

```text
http://localhost:7070
```

### Остановить контейнер

```bash
docker compose down
```

## Проверка API

### Проверка здоровья

```bash
curl http://localhost:7070/api/health
```

Пример ответа:

```json
{"status":"ok"}
```

### Получить список пользователей

```bash
curl http://localhost:7070/api/users
```

### Создать пользователя

```bash
curl -X POST http://localhost:7070/api/users \
  -H "Content-Type: application/json" \
  -d '{"name":"Ivan","email":"ivan@test.com"}'
```

### Получить пользователя по id

```bash
curl http://localhost:7070/api/users/1
```

### Обновить пользователя

```bash
curl -X PUT http://localhost:7070/api/users/1 \
  -H "Content-Type: application/json" \
  -d '{"name":"Ivan Petrov","email":"ivan.petrov@test.com"}'
```

### Удалить пользователя

```bash
curl -X DELETE http://localhost:7070/api/users/1
```

## Формат ответов

Успешные ответы возвращаются в JSON. Ошибки тоже возвращаются в JSON, например:

```json
{"error":"user not found"}
```

## Сборка

Dockerfile собирает бинарник внутри образа, поэтому отдельно Go устанавливать не нужно.