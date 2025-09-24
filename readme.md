# File Download Service

## Описание проекта

`File Download Service` — это веб-сервис, написанный на Go, который позволяет пользователям асинхронно скачивать файлы из интернета по заданным ссылкам (URL). Сервис сохраняет файлы в локальную папку и предоставляет статус выполнения задач через REST API. Проект реализован в соответствии с принципами **Clean Architecture**, что обеспечивает высокую читаемость, модульность и поддерживаемость кода.

### Основные возможности
- **Создание задач скачивания**: Пользователь отправляет список URL, получает уникальный ID задачи.
- **Асинхронная обработка**: Файлы скачиваются параллельно (с ограничением до 5 одновременных загрузок, чтобы избежать перегрузки сервера).
- **Мониторинг статуса**: Проверка прогресса, статуса (pending, downloading, completed, error) и списка скачанных файлов.
- **Persistent состояние**: Задачи сохраняются в JSON-файлы, что позволяет возобновлять загрузки после перезагрузки сервера.
- **Graceful shutdown**: При остановке сервиса (например, SIGTERM) активные задачи корректно завершаются или сохраняются для продолжения.
- **Обработка ошибок**: Кастомные ошибки, логирование через logrus, валидация входных данных.
- **Сохранение файлов**: Файлы скачиваются в папку `./downloads/{taskID}/`, параллельно обновляется прогресс.

### Почему этот сервис полезен?
- Для обработки больших volumes файлов без блокировки основного потока.
- В сценариях, где важна отказоустойчивость (рестарты, ошибки сети).
- Пример реализации Clean Architecture в Go для веб-сервисов.

## Архитектура (Clean Architecture)

Проект следует принципам Clean Architecture, разделяя код на четыре слоя для минимизации зависимостей от внешних компонентов:

1. **Entity** (`internal/entity/`): Доменные объекты и правила. Здесь определяются бизнес-сущности, такие как `Task` — независимые от фреймворков.
2. **Usecase** (`internal/usecase/`): Бизнес-логика и интеракторы. Содержит правила приложения (создание задач, обработка скачиваний), использует доменные объекты. Независят от интерфейсов ввода-вывода.
3. **Handler** (`internal/handler/`): Интерфейсы ввода (Adapters). HTTP-обработчики для Gin-сервера, обрабатывают запросы и возвращают ответы.
4. **Adapter/Repository** (`internal/adapter/`): Адаптеры вывода. Реализация хранения задач в JSON-файлы (без подключения к БД).

Зависимости идут только внутрь: Entity не зависит ни от чего, Usecase зависит от Entity, Handler от Usecase, Adapter от Usecase.

### Ключевые паттерны и практики
- **Repository Pattern**: Абстракция хранения данных (интерфейс `TaskRepository`), позволяющая легко заменить реализацию (например, на БД в будущем).
- **Dependency Injection**: Передача зависимостей в конструкторы (например, usecase получает repository).
- **Goroutines and Semaphore**: Асинхронная обработка с ограничением параллельности для контроля ресурсов.
- **Context Cancellation**: Использование `context` для отмены операций в usecase и handlers.
- **Logging**: Structured logging через logrus для отладки и мониторинга.
- **Error Handling**: Кастомные ошибки, error wrapping, проверка контекста.
- **Graceful Shutdown**: Обработка сигналов ОС, таймауты на закрытие, персистенс при shutdown.
- **File Handling**: Правильное закрытие файлов (defer), удаление неполных файлов при ошибке, создание директорий.
- **Configuration**: Минимальные настройки (пути к папкам) прямо в коде; легко расширить на env vars или config files.
- **Concurrent Safety**: Sync.WaitGroup для ожидания goroutines, каналы для shutdown.

## Установка и запуск

### Предварительные требования
- Go 1.21+ установлен.
- Git для клонирования (или копируй файлы вручную).
- Порты 8080 должны быть свободны.

### Установка зависимостей
```bash
go mod tidy
```

### Запуск сервиса
```bash
go run cmd/main.go
```
Сервер запустится на `http://localhost:8080`. Логи отображаются в консоли (JSON-формат для production).

### Остановка
Нажми Ctrl+C в терминале. Сервис завершится корректно, сохранив состояние задач.

## API

Сервис предоставляет REST API для взаимодействия.

### Endpoints
- **POST /tasks**: Создать новую задачу скачивания.
- Тело запроса: `{"urls": ["https://example.com/file1.jpg", "https://example.com/file2.pdf"]}`.
- Ответ: `{"task_id": "uuid-string"}` (при успехе, 200).
- Ошибки: 400 (неверный JSON), 500 (внутренняя ошибка).
- **GET /tasks/{task_id}**: Получить статус задачи.
- Ответ: Полный объект задачи (пример ниже), 200 при успехе.
- Ошибки: 404 (задача не найдена), 500 (ошибка чтения).

### Форматы данных
- **Task** (JSON отзыв):
```json
{
"id": "550e8400-e29b-41d4-a716-446655440000",
"urls": ["https://httpbin.org/image/png", "https://httpbin.org/image/jpg"],
"status": "completed",
"progress": 100.0,
"downloaded": ["./downloads/taskID/uuid1.png", "./downloads/taskID/uuid2.jpg"],
"created_at": "2023-10-01T12:00:00Z"
}
```
- **Errors**: `{"error": "task not found"}`.

## Примеры использования API (cURL команды)

Вот команды для тестирования сервиса. Убедись, что сервер запущен (`go run cmd/main.go`).

1. **Создать задачу с одним файлом**:
```bash
curl -X POST http://localhost:8080/tasks \
-H "Content-Type: application/json" \
-d '{"urls": ["https://httpbin.org/image/png"]}'
```
Ожидаемый ответ: `{"task_id": "some-uuid"}`. Файл скачается в `./downloads/{task_id}/`.

2. **Создать задачу с несколькими файлами**:
```bash
curl -X POST http://localhost:8080/tasks \
-H "Content-Type: application/json" \
-d '{"urls": ["https://httpbin.org/image/png", "https://httpbin.org/uuid", "https://httpbin.org/status/200"]}'
```
Задача обрабатывается асинхронно; статус с 0% до 100%.

3. **Проверить статус задачи**:
```bash
curl -X GET http://localhost:8080/tasks/YOUR_TASK_ID_HERE
```
Пример ответа (если скачивание идёт):
```json
{
"id": "YOUR_TASK_ID",
"urls": ["https://httpbin.org/image/png"],
"status": "downloading",
"progress": 50.0,
"downloaded": ["./downloads/YOUR_TASK_ID/uuid.png"],
"created_at": "2023-10-01T12:00:00Z"
}
```

4. **Тестирование graceful shutdown**:
- Создай задачу с несколькими файлами.
- Пока загружается, останови сервер (Ctrl+C в терминале).
- Запусти заново (`go run cmd/main.go`).
- Проверь статус: Задача возобновится и до завершения (или покажет ошибки).

5. **Ошибка: Неверный task_id**:
```bash
curl -X GET http://localhost:8080/tasks/invalid-id
```
Ответ: `{"error": "task not found"}` (404).

6. **Ошибка: Пустые URL**:
```bash
curl -X POST http://localhost:8080/tasks \
-H "Content-Type: application/json" \
-d '{"urls": []}'
```
Ответ: `{"error": "Key: 'URLs' Error:Field validation for 'URLs' failed on the 'min' tag"}` (400).

## Дополнительная информация

### Как работает graceful shutdown
- При получении SIGTERM/SIGINT сервер закрывается с таймаутом 30 секунд.
- Активные загрузки прерываются или завершаются.
- Все задачи сохраняются в `./data/tasks/` (JSON), новые приходят в очередь.
- После перезапуска (`LoadAndResume`) — восстановление и продолжение.

### Логирование
- Логи в JSON-формате (logrus): `{"level":"info","component":"usecase","task_id":"uuid","time":"2023-10-01T10:00:00Z","message":"Task created"}`.
- Уровни: debug, info, warn, error. Для дебаг добавь `logger.SetLevel(logrus.DebugLevel)` в main.go.

### Структура файлов на диске
- `./data/tasks/{task_id}.json`: Состояние задачи.
- `./downloads/{task_id}/{file}`: Скачанные файлы (например, `uuid_1_image.png`).

### Ограничения и улучшения
- Лимит: Макс 5 одновременных загрузок.
- Скачивание чувствительно к сети.

### Поддерживаемые платформы
- Linux, macOS, Windows (где работает Go).

### Версия и лицензия
- Версия: 1.0.0
- Лицензия: MIT.

### Команды cURL для тестирования (отдельный список)
1. Создать задачу:
```bash
curl --noproxy localhost -X POST http://localhost:8080/tasks -H "Content-Type: application/json" -d '{"urls": ["https://httpbin.org/image/png"]}'
```

2. Проверить статус:
```bash
curl --noproxy localhost -X GET http://localhost:8080/tasks/YOUR_TASK_ID
```

3. Ошибка (неверный ID):
```bash
curl --noproxy localhost -X GET http://localhost:8080/tasks/fake-id
```

4. Ошибка (пустые URL):
```bash
curl --noproxy localhost -X POST http://localhost:8080/tasks -H "Content-Type: application/json" -d '{"urls": []}'
```