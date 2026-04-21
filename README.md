# Task Service

Сервис для управления задачами с HTTP API на Go.

## Требования

- Go `1.23+`
- Docker и Docker Compose

## Быстрый запуск через Docker Compose

```bash
docker compose up --build
```

После запуска сервис будет доступен по адресу `http://localhost:8080`.

Если `postgres` уже запускался ранее со старой схемой, пересоздай volume:

```bash
docker compose down -v
docker compose up --build
```

Причина в том, что SQL-файл из `migrations/0001_create_tasks.up.sql` монтируется в `docker-entrypoint-initdb.d` и применяется только при инициализации пустого data volume.

## Swagger

Swagger UI:

```text
http://localhost:8080/swagger/
```

OpenAPI JSON:

```text
http://localhost:8080/swagger/openapi.json
```

## API

Базовый префикс API:

```text
/api/v1
```

Основные маршруты:

- `POST /api/v1/tasks`
- `GET /api/v1/tasks`
- `GET /api/v1/tasks/today`
- `GET /api/v1/tasks/{id}`
- `PUT /api/v1/tasks/{id}`
- `DELETE /api/v1/tasks/{id}`

## Логика работы

Периодичность не создаёт новые записи в базе.

Вместо этого реализован метод:

ShouldOccurOn(date)

который определяет, должна ли задача выполняться в указанную дату.

Endpoint /tasks/today использует эту логику для фильтрации задач.

## Периодичность задач

1)Daily(каждые N дней):
```
{ 
"type": "daily", 
"interval": 2 
}
```
2)Monthly (определённые дни месяца):
```
{ 
"type": "monthly", 
"days": [1,15]
}
```
3)Specific dates (конкретные даты):
```
{ 
"type": "specific_dates", 
"dates": ["2026-04-21T00:00:00Z"]
}
```
4)Even days(четные дни):
```
{ 
"type": "even_days"
}
```
5)Odd days(нечетные дни):
```
{ 
"type": "odd_days"
}
```