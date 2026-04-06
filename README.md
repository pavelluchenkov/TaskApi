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
- `GET /api/v1/tasks/{id}`
- `PUT /api/v1/tasks/{id}`
- `DELETE /api/v1/tasks/{id}`

## Периодические задачи

При создании задачи можно передать объект `recurrence` для автоматической генерации серии задач.

### Параметры повторения

| Поле | Тип | Описание |
|------|-----|----------|
| `type` | string | `daily`, `monthly`, `specific_dates`, `parity` |
| `interval_days` | int | для `daily`: через сколько дней повторять (по умолчанию 1) |
| `month_day` | int | для `monthly`: число месяца (1-30) |
| `specific_dates` | []string | для `specific_dates`: даты в формате "YYYY-MM-DD" |
| `parity` | string | для `parity`: `"even"` или `"odd"` |
| `repeat_count` | int | количество повторений (включая первую задачу) |
| `end_date` | string | конечная дата (альтернатива `repeat_count`) |

### Примеры

**Ежедневно каждыe 2 дня, 5 раз**

```json
{
  "title": "Обзвон",
  "scheduled_at": "2025-04-07T09:00:00Z",
  "recurrence": {
    "type": "daily",
    "interval_days": 2,
    "repeat_count": 5
  }
}
```
**Ежемесячно 15-го числа до конца года**

```json
{
  "recurrence": {
    "type": "monthly",
    "month_day": 15,
    "end_date": "2025-12-31"
  }
}
```
**Конкретные даты**

```json
{
  "recurrence": {
    "type": "specific_dates",
    "specific_dates": ["2025-04-10", "2025-04-20"]
  }
}
```
**Чётные дни**

```json
{
  "recurrence": {
    "type": "parity",
    "parity": "even",
    "repeat_count": 5
  }
}
```