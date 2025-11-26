# Link Checker Service

Веб-сервис для проверки доступности интернет-ресурсов с возможностью генерации PDF-отчетов.

## Описание

Сервис принимает ссылки от пользователей, проверяет их доступность и возвращает результаты. Все проверки сохраняются и могут быть экспортированы в PDF-отчет.

## Архитектурные решения и паттерны

### 1. **Graceful Shutdown**
Сервис корректно обрабатывает сигналы остановки (SIGINT, SIGTERM):
- HTTP-сервер получает 30 секунд на завершение текущих запросов
- Данные сохраняются в файл перед остановкой
- Используется `context.WithTimeout` для контроля времени остановки

```go
signal.Notify(stop, os.Interrupt, syscall.SIGTERM)
ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
```

### 2. **Персистентное хранилище (Persistent Storage)**
- Данные хранятся в JSON-файле `storage.json`
- При старте сервис загружает предыдущие данные
- Асинхронное сохранение после каждой операции
- Восстановление последнего `currentID` при загрузке

**Преимущества:**
- Данные не теряются при перезапуске
- Не требуется внешняя БД
- Простота реализации

### 3. **Concurrent Processing (Параллельная обработка)**
Проверка ссылок происходит параллельно с использованием горутин:

```go
for _, link := range req.Links {
    wg.Add(1)
    go func(l string) {
        defer wg.Done()
        status := checkLink(l)
        // ...
    }(link)
}
wg.Wait()
```

**Преимущества:**
- Быстрая обработка множества ссылок
- Эффективное использование I/O

### 4. **Thread-Safe Storage**
Использование `sync.RWMutex` для безопасного доступа:
- `RLock/RUnlock` для чтения
- `Lock/Unlock` для записи

```go
type Storage struct {
    mu sync.RWMutex
    batches map[int]*CheckBatch
    // ...
}
```

### 5. **RESTful API Design**
Три эндпоинта с понятной семантикой:
- `POST /check` - проверка ссылок
- `POST /report` - генерация отчета
- `GET /health` - проверка здоровья сервиса

### 6. **Timeout Pattern**
HTTP-клиент с таймаутом для предотвращения зависания:

```go
client := &http.Client{
    Timeout: 5 * time.Second,
}
```

## Запуск

### Установка зависимостей
```bash
go mod download
```

### Запуск сервера
```bash
go run main.go
```

Сервер запустится на порту `8080`.

## API

### 1. Проверка ссылок

**Endpoint:** `POST /check`

**Request:**
```json
{
  "links": ["google.com", "malformedlink.gg"]
}
```

**Response:**
```json
{
  "links": {
    "google.com": "available",
    "malformedlink.gg": "not available"
  },
  "links_num": 1
}
```

**Пример curl:**
```bash
curl -X POST http://localhost:8080/check \
  -H "Content-Type: application/json" \
  -d '{"links": ["google.com", "yandex.ru"]}'
```

### 2. Генерация отчета

**Endpoint:** `POST /report`

**Request:**
```json
{
  "links_list": [1, 2]
}
```

**Response:** PDF-файл с отчетом

**Пример curl:**
```bash
curl -X POST http://localhost:8080/report \
  -H "Content-Type: application/json" \
  -d '{"links_list": [1, 2]}' \
  --output report.pdf
```

### 3. Health Check

**Endpoint:** `GET /health`

**Response:** `200 OK`

## Обработка перезагрузки

### Что происходит при остановке сервера:

1. **Перехват сигнала:** Сервер ловит SIGINT (Ctrl+C) или SIGTERM
2. **Graceful Shutdown:** 
   - HTTP-сервер перестает принимать новые запросы
   - Текущие запросы обрабатываются до конца (до 30 секунд)
3. **Сохранение данных:** Все данные записываются в `storage.json`
4. **Завершение:** Сервер корректно останавливается

### Что происходит при запуске:

1. **Загрузка данных:** Сервис читает `storage.json`
2. **Восстановление состояния:** Восстанавливается счетчик ID и все предыдущие проверки
3. **Готовность к работе:** Сервис готов принимать новые запросы

### Обработка новых запросов во время остановки:

- Запросы, поступившие **до начала shutdown**, обрабатываются полностью
- Запросы, поступившие **во время shutdown**, получат ошибку соединения
- Запросы, поступившие **после остановки**, не будут обработаны до перезапуска
- **Рекомендация:** Использовать retry-логику на стороне клиента

## Структура проекта

```
├── cmd 
│   └── main.go  // Точка входа, сервер
├── go.mod       // Зависимости Go
├── go.sum.      // Checksums зависимостей (генерируется автоматически)
├── internal
│   ├── models   // Структуры объектов
│   ├── service  // Сервис проверка ссылок
│   └── storage  // Хранилище
├── pkg
│   └── pdf      // Генерация PDF
├── storage.json // Файл хранения данных (создается автоматически)

```

## Используемые технологии

- **Go 1.24+** - язык программирования
- **net/http** - стандартный HTTP-сервер
- **encoding/json** - работа с JSON
- **github.com/jung-kurt/gofpdf** - генерация PDF
- **sync** - синхронизация горутин
- **context** - управление жизненным циклом

## Особенности реализации

### 1. Автоматическое добавление схемы
Если ссылка не содержит `http://` или `https://`, добавляется `http://`:

```go
if link[:4] != "http" {
    url = "http://" + link
}
```

### 2. Fallback с HEAD на GET
Сначала используется HEAD-запрос (быстрее), при ошибке - GET:

```go
resp, err := client.Head(url)
if err != nil {
    resp, err = client.Get(url)
}
```

### 3. Диапазон успешных статусов
Ссылка считается доступной при кодах 200-399:

```go
if resp.StatusCode >= 200 && resp.StatusCode < 400 {
    return "available"
}
```

### 4. Асинхронное сохранение
Сохранение в файл происходит в отдельной горутине, не блокируя ответ:

```go
go s.save()
```

## Ограничения и улучшения

### Текущие ограничения:
- Файловое хранилище не подходит для высоконагруженных систем
- Нет аутентификации/авторизации
- Нет rate limiting
- PDF генерируется синхронно (может тормозить при больших отчетах)

### Возможные улучшения:
1. Добавить Redis/PostgreSQL для production
2. Реализовать очередь задач (RabbitMQ/Kafka)
3. Добавить метрики (Prometheus)
4. Логирование в structured формате (zerolog/zap/slog)
5. Добавить валидацию URL
6. Кэширование результатов проверок
7. Retry-механизм для проверки ссылок
8. Rate limiting для защиты от злоупотреблений

## Тестирование

### Запуск тестов
```bash
go test -v
```

### Пример теста (можно добавить в `main_test.go`):

```go
package main

import (
    "testing"
)

func TestCheckLink(t *testing.T) {
    tests := []struct {
        link     string
        expected string
    }{
        {"google.com", "available"},
        {"invalidlink.zzz", "not available"},
    }

    for _, tt := range tests {
        result := checkLink(tt.link)
        if result != tt.expected {
            t.Errorf("checkLink(%s) = %s; want %s", 
                tt.link, result, tt.expected)
        }
    }
}
```

## Остановка сервера

Нажмите `Ctrl+C` в терминале. Сервер корректно завершит работу:

```
^C
2025/11/26 15:26:53 Shutting down server...
2025/11/26 15:26:53 Server stopped gracefully
```

## Лицензия

MIT

## Автор

Проект создан как тестовое задание.