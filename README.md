# Questions & Answers API Service

REST API сервис для управления вопросами и ответами, реализованный на Go с использованием стандартной библиотеки `net/http`.

## Описание проекта

Сервис предоставляет API для создания и управления вопросами и ответами. Пользователи могут создавать вопросы, добавлять к ним ответы, просматривать вопросы с ответами и удалять их. Реализована валидация бизнес-логики и каскадное удаление связанных данных.

### Основные возможности

- Создание и управление вопросами
- Добавление ответов к вопросам
- Просмотр вопросов со всеми ответами
- Валидация: нельзя создать ответ к несуществующему вопросу
- Каскадное удаление: при удалении вопроса автоматически удаляются все его ответы
- Один пользователь может оставлять несколько ответов на один вопрос

## Технологии

- **Go 1.24+** - язык программирования
- **net/http** - стандартная библиотека для HTTP сервера
- **GORM** - ORM для работы с базой данных
- **PostgreSQL** - реляционная база данных
- **Goose** - инструмент для миграций БД
- **Docker & Docker Compose** - контейнеризация и оркестрация
- **Uber FX** - dependency injection framework
- **slog** - структурированное логирование
- **testify** - библиотека для тестирования

## Структура проекта

Проект следует принципам чистой архитектуры с разделением на слои:

```
.
├── source/
│   ├── cmd/
│   │   └── main.go                    # Точка входа приложения
│   ├── config/
│   │   ├── db.go                      # Конфигурация БД
│   │   └── http.go                    # Конфигурация HTTP сервера
│   └── internal/
│       ├── entities/                  # Доменные сущности (Question, Answer)
│       ├── storage/                   # Слой данных (репозитории)
│       │   ├── question/              # Репозиторий вопросов
│       │   │   ├── dto.go             # Data Transfer Objects
│       │   │   └── repository.go     # Реализация репозитория
│       │   └── answer/                # Репозиторий ответов
│       │       ├── dto.go
│       │       └── repository.go
│       ├── application/               # Слой бизнес-логики
│       │   ├── question_service.go    # Сервис вопросов
│       │   ├── answer_service.go      # Сервис ответов
│       │   └── module.go              # DI модуль
│       └── transport/                  # Слой транспорта (HTTP)
│           ├── module.go              # HTTP сервер и роутинг
│           └── handlers/              # HTTP обработчики
│               ├── questions/         # Обработчики вопросов
│               │   ├── create_question.go
│               │   ├── get_questions.go
│               │   ├── get_question_all_answers.go
│               │   ├── delete_question.go
│               │   └── handlers_test.go
│               └── answers/           # Обработчики ответов
│                   ├── create_answer.go
│                   ├── get_answer.go
│                   ├── delete_answer.go
│                   └── handlers_test.go
├── migrations/                         # SQL миграции (goose)
│   ├── 20240101000001_create_questions.sql
│   └── 20240101000002_create_answers.sql
├── Dockerfile                          # Docker образ приложения
├── docker-compose.yml                  # Docker Compose конфигурация
├── go.mod                              # Go модули
└── README.md                           # Документация
```

### Архитектура

- **entities** - доменные модели без зависимостей
- **storage** - работа с базой данных через GORM, репозитории
- **application** - бизнес-логика и валидация
- **transport** - HTTP handlers, роутинг, преобразование DTO

## API Endpoints

### Questions

- `GET /questions/` - список всех вопросов
- `POST /questions/` - создать вопрос
- `GET /questions/{id}` - получить вопрос с ответами
- `DELETE /questions/{id}` - удалить вопрос

### Answers

- `POST /questions/{id}/answers/` - создать ответ
- `GET /answers/{id}` - получить ответ
- `DELETE /answers/{id}` - удалить ответ

## Требования

- Docker и Docker Compose
- Или локально: Go 1.24+, PostgreSQL 15+

## Запуск проекта

### Быстрый старт через Docker Compose

Самый простой способ запустить проект:

```bash
docker-compose up --build
```

Эта команда:
1. Соберет Docker образ приложения
2. Запустит PostgreSQL контейнер
3. Автоматически выполнит миграции базы данных
4. Запустит API сервер

Сервис будет доступен на **http://localhost:8080**

### Запуск в фоновом режиме

```bash
docker-compose up -d --build
```

### Остановка сервисов

```bash
docker-compose down
```

### Просмотр логов

```bash
docker-compose logs -f app
```

### Пересборка после изменений

```bash
docker-compose up --build --force-recreate
```

### Локальный запуск

1. Установите PostgreSQL

2. Создайте БД:
```sql
CREATE DATABASE questions_db;
```

3. Запустите миграции:
```bash
goose -dir migrations postgres "host=localhost user=postgres password=postgres dbname=questions_db sslmode=disable" up
```

4. Установите зависимости:
```bash
go mod download
```

5. Запустите приложение:
```bash
go run source/cmd/main.go
```

## Переменные окружения

- `DB_HOST` - хост БД (по умолчанию: localhost)
- `DB_PORT` - порт БД (по умолчанию: 5432)
- `DB_USER` - пользователь БД (по умолчанию: postgres)
- `DB_PASSWORD` - пароль БД (по умолчанию: postgres)
- `DB_NAME` - имя БД (по умолчанию: questions_db)
- `HTTP_PORT` - порт HTTP сервера (по умолчанию: 8080)

## Примеры запросов

### Создать вопрос
```bash
curl -X POST http://localhost:8080/questions/ \
  -H "Content-Type: application/json" \
  -d '{"text": "What is Go?"}'
```

### Создать ответ
```bash
curl -X POST http://localhost:8080/questions/1/answers/ \
  -H "Content-Type: application/json" \
  -d '{"user_id": "user-123", "text": "Go is a programming language"}'
```

### Получить вопрос с ответами
```bash
curl http://localhost:8080/questions/1
```

### Получить все вопросы
```bash
curl http://localhost:8080/questions/
```

### Удалить вопрос
```bash
curl -X DELETE http://localhost:8080/questions/1
```

## Проверка работоспособности

После запуска через `docker-compose up`, проверьте что сервис работает:

```bash
# Проверка здоровья сервиса
curl http://localhost:8080/questions/
```

Должен вернуться пустой массив `[]` или список вопросов.

## Тестирование

Запуск всех тестов:

```bash
go test ./source/...
```

Запуск тестов с подробным выводом:

```bash
go test ./source/... -v
```

Запуск тестов конкретного пакета:

```bash
go test ./source/internal/transport/handlers/questions/... -v
go test ./source/internal/transport/handlers/answers/... -v
```

## Особенности реализации

### Бизнес-логика

- ✅ **Каскадное удаление**: при удалении вопроса автоматически удаляются все его ответы (реализовано через `ON DELETE CASCADE` в миграциях)
- ✅ **Валидация**: проверка существования вопроса перед созданием ответа
- ✅ **Множественные ответы**: один пользователь может оставлять несколько ответов на один вопрос

### Технические особенности

- **Модульная архитектура**: использование Uber FX для dependency injection
- **Слоистая архитектура**: четкое разделение на entities, storage, application, transport
- **Логирование**: структурированное логирование через `slog` с информацией о HTTP запросах
- **Тестирование**: покрытие тестами всех HTTP handlers с использованием `httptest` и `testify`
- **Миграции**: автоматическое выполнение миграций при запуске через docker-compose
- **Стандартная библиотека**: использование `net/http` вместо сторонних фреймворков

## Миграции

Миграции выполняются **автоматически** при запуске через `docker-compose up`. 

### Ручное управление миграциями

Если нужно выполнить миграции вручную (при локальном запуске):

```bash
# Установка goose
go install github.com/pressly/goose/v3/cmd/goose@latest

# Применение миграций
goose -dir migrations postgres "host=localhost user=postgres password=postgres dbname=questions_db sslmode=disable" up

# Откат последней миграции
goose -dir migrations postgres "host=localhost user=postgres password=postgres dbname=questions_db sslmode=disable" down

# Просмотр статуса миграций
goose -dir migrations postgres "host=localhost user=postgres password=postgres dbname=questions_db sslmode=disable" status
```

### Структура миграций

- `20240101000001_create_questions.sql` - создание таблицы вопросов
- `20240101000002_create_answers.sql` - создание таблицы ответов с внешним ключом и каскадным удалением

## Разработка

### Локальная разработка без Docker

1. Установите PostgreSQL и создайте БД:
```sql
CREATE DATABASE questions_db;
```

2. Установите зависимости:
```bash
go mod download
```

3. Выполните миграции (см. раздел выше)

4. Запустите приложение:
```bash
go run source/cmd/main.go
```

### Переменные окружения для локального запуска

```bash
export DB_HOST=localhost
export DB_PORT=5432
export DB_USER=postgres
export DB_PASSWORD=postgres
export DB_NAME=questions_db
export HTTP_PORT=8080
```






