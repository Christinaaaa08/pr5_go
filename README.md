# Практична робота №5 — API для обліку інцидентів на Go

## Мета
Зробити простий HTTP-сервіс, який зберігає інциденти в базі PostgreSQL і віддає їх через API у форматі JSON.

## Що це за програма
Це невеликий сервер на порту **8080**. Він вміє:

- показати список усіх інцидентів;
- створити новий інцидент.

Дані зберігаються не в пам’яті, а в **PostgreSQL**. Тому після перезапуску сервера інциденти не зникають.

## Що потрібно встановити

1. **Go** — з офіційного сайту <https://go.dev/dl/> (Windows installer `.msi`).
2. **Docker Desktop** — з <https://www.docker.com/products/docker-desktop/>.

Docker потрібен, щоб швидко підняти PostgreSQL. Вручну встановлювати базу не треба.

Перевірити, що все є:

```powershell
go version
docker --version
```

## Як запустити

### 1. Підняти PostgreSQL

У папці `pr5_go` виконати:

```powershell
docker compose up -d
```

Це запустить контейнер `postgres-dev` з базою на порту `5432`. Пароль — `postgres`.

Перевірити, що контейнер працює:

```powershell
docker ps
```

### 2. Запустити сервер

```powershell
go mod download
go run .
```

У консолі буде приблизно таке:

```text
[DB] Підключення до PostgreSQL успішне, міграцію виконано
[СЕРВЕР] Incident Tracker API запущено на порту :8080
```

Таблиця в базі створюється сама під час запуску.

### 3. Зупинити

- Сервер — `Ctrl + C`.
- Базу — `docker compose down`.

Якщо треба видалити й дані теж:

```powershell
docker compose down -v
```

## Які є адреси

| Метод | Адреса | Що робить |
|---|---|---|
| `GET` | `/api/v1/incidents` | Показує всі інциденти |
| `POST` | `/api/v1/incidents` | Створює новий інцидент |

## Як перевірити

### Подивитися список

```powershell
curl.exe http://localhost:8080/api/v1/incidents
```

Спочатку буде порожній список:

```json
[]
```

### Створити інцидент

```powershell
curl.exe -X POST http://localhost:8080/api/v1/incidents `
  -H "Content-Type: application/json" `
  -d "{\"title\":\"Падіння сервера\",\"description\":\"Сервер не відповідає на запити\",\"priority\":\"high\"}"
```

Відповідь:

```json
{
  "id": 1,
  "title": "Падіння сервера",
  "description": "Сервер не відповідає на запити",
  "priority": "high",
  "status": "open",
  "created_at": "2026-12-02T20:03:37+02:00"
}
```

Тепер `GET` покаже цей інцидент у списку.

## Скріншот роботи

![Робота API](screenshots/result.png)

## Які поля є в інциденті

| Поле | Обов’язкове | Що означає |
|---|---|---|
| `id` | ставить сервер | Номер інциденту |
| `title` | так | Коротка назва, від 3 до 100 символів |
| `description` | так | Опис проблеми |
| `priority` | так | Важливість: `low`, `medium`, `high` або `critical` |
| `status` | ставить сервер | Стан інциденту, за замовчуванням `open` |
| `created_at` | ставить сервер | Коли інцидент створено |

Якщо якесь поле пропущене або неправильне, сервер поверне `400` і напише, що саме не так.

## Розбір коду простими словами

### `main.go` — запуск

1. `database.Connect()` підключається до PostgreSQL.
2. `db.AutoMigrate(...)` створює таблицю, якщо її ще немає.
3. `gin.Default()` створює сервер.
4. `handler.NewIncidentHandler(db).Register(v1)` додає адреси `/api/v1/incidents`.
5. `r.Run(":8080")` запускає сервер.

### `internal/database/database.go` — підключення до бази

```go
const DefaultDSN = "host=localhost user=postgres password=postgres dbname=postgres port=5432 sslmode=disable"
```

Це рядок підключення. Якщо треба інша база, можна задати змінну середовища `DATABASE_DSN`.

Далі код:

- відкриває з’єднання через GORM;
- перевіряє його через `Ping()`;
- створює таблицю для інцидентів.

### `internal/model/incident.go` — як виглядає інцидент

```go
type Incident struct {
    ID          uint      `gorm:"primaryKey" json:"id"`
    Title       string    `gorm:"size:100;not null" json:"title"`
    Description string    `gorm:"type:text;not null" json:"description"`
    Priority    string    `gorm:"size:20;not null" json:"priority"`
    Status      string    `gorm:"size:20;not null;default:open" json:"status"`
    CreatedAt   time.Time `json:"created_at"`
}
```

- `gorm:"..."` підказує базі, як створити стовпчик.
- `json:"..."` задає назву поля у відповіді.

### `internal/dto/incident_dto.go` — перевірка вхідних даних

```go
Title       string `json:"title" binding:"required,min=3,max=100"`
Description string `json:"description" binding:"required"`
Priority    string `json:"priority" binding:"required,oneof=low medium high critical"`
```

`binding` — це правила перевірки. Наприклад, `min=3` означає «не коротше 3 символів», а `oneof` — «тільки одне з цих значень».

### `internal/handler/incident_handler.go` — обробка запитів

`List` бере всі інциденти з бази й віддає їх:

```go
h.db.Order("id").Find(&incidents)
c.JSON(http.StatusOK, incidents)
```

`Create`:

1. читає JSON із запиту;
2. перевіряє поля;
3. створює запис у базі;
4. повертає `201 Created` і сам інцидент.

Якщо дані неправильні — повертає `400 Bad Request` з поясненням по кожному полю.

## Статус-коди

| Код | Коли |
|---|---|
| `200 OK` | Список успішно отримано |
| `201 Created` | Інцидент створено |
| `400 Bad Request` | Неправильні або неповні дані |
| `500 Internal Server Error` | Проблема з базою |

## Висновок
Практична показує, як на Go з’єднати HTTP-сервер із PostgreSQL. Gin приймає запити, GORM працює з базою, а Docker дозволяє швидко підняти базу без складної установки. Вийшов простий, але робочий API для обліку інцидентів.
