# Blog Management API

Полнофункциональный REST API для управления блогом, написанный на Go.   
Поддерживает управление пользователями, постами и комментариями с аутентификацией на основе JWT.

## Быстрый старт

```bash
# Клонируйте репозиторий
git clone <repository-url>
cd BlogManagement

# Запустите с Docker Compose
docker-compose up --build

# API будет доступен по адресу http://localhost:8080
```

## Требования

- Go 1.25.0 или выше
- PostgreSQL 15 или выше
- Docker и Docker Compose (опционально)
##  Внешние зависимости

Проект использует следующие внешние Go модули:

| Модуль | Версия | Назначение |
|--------|--------|------------|
| `github.com/gorilla/mux` | v1.8.1 | HTTP маршрутизатор для создания REST API эндпоинтов |
| `github.com/jackc/pgx/v5` | v5.9.1 | PostgreSQL драйвер для Go с поддержкой пула соединений |
| `github.com/golang-jwt/jwt/v5` | v5.3.1 | Библиотека для создания и валидации JWT токенов |
| `golang.org/x/crypto` | v0.49.0 | Криптографические функции, включая bcrypt для хеширования паролей |
| `github.com/joho/godotenv` | v1.5.1 | Загрузка переменных окружения из .env файла |
| `github.com/stretchr/testify` | v1.11.1 | Пакет для создания мок-объектов и тестирования бизнес-логики в изоляции от базы данных.



## Установка


1. **Клонируйте репозиторий**
   ```bash
   git clone <repository-url>
   cd BlogManagement
   ```

2. **Создайте файл `.env`**
   ```bash
   cp .env.example .env  # или создайте вручную
   ```

3. **Заполните переменные окружения** (см. [Переменные окружения](#переменные-окружения))

4. **Запустите приложение**
   ```bash
   docker-compose up --build
   ```

API будет доступен по адресу `http://localhost:8080/api`

## 📖 Использование

### Примеры запросов

#### 1. Регистрация пользователя
```bash
curl -X POST http://localhost:8080/api/register \
  -H "Content-Type: application/json" \
  -d '{
    "username": "john_doe",
    "email": "john@example.com",
    "password": "secure_password"
  }'
```

#### 2. Вход в систему
```bash
curl -X POST http://localhost:8080/api/login \
  -H "Content-Type: application/json" \
  -d '{
    "email": "john@example.com",
    "password": "secure_password"
  }'
```

Ответ содержит JWT токен:
```json
{
  "token": "eyJhbGciOiJIUzI1NiIs..."
}
```

#### 3. Создание поста
```bash
curl -X POST http://localhost:8080/api/posts \
  -H "Content-Type: application/json" \
  -H "Authorization: Bearer <your-jwt-token>" \
  -d '{
    "title": "My First Post",
    "content": "This is the content of my post",
    "state": "DRAFT"
  }'
```

#### 4. Получение всех постов
```bash
curl http://localhost:8080/api/posts
```

#### 4.1 Получение постов с пагинацией
```bash
curl "http://localhost:8080/api/posts?page=2&page_size=1"
```

**Параметры query:**
- `page` - порядковый номер страницы
- `page_size` - количество постов на странице (по умолчанию 10)

**Ответ:**
```json
{
  "posts": [
    {
      "id": 1,
      "title": "First Post",
      "content": "Content...",
      "state": "PUBLISHED",
      "created_at": "2024-01-01T10:00:00Z",
      "updated_at": "2024-01-01T10:00:00Z",
      "publish_at": "2024-01-01T10:00:00Z",
      "author": {
        "id": 1,
        "username": "john_doe",
        "email": "john@example.com"
      }
    }
  ]
}
```

#### 5. Получение поста по ID
```bash
curl http://localhost:8080/api/posts/1 \
  -H "Authorization: Bearer <your-jwt-token>"
```

#### 6. Обновление поста
```bash
curl -X PUT http://localhost:8080/api/posts/1 \
  -H "Content-Type: application/json" \
  -H "Authorization: Bearer <your-jwt-token>" \
  -d '{
    "title": "Updated Title",
    "content": "Updated content",
    "state": "PUBLISHED"
  }'
```

#### 7. Удаление поста
```bash
curl -X DELETE http://localhost:8080/api/posts/1 \
  -H "Authorization: Bearer <your-jwt-token>"
```

#### 8. Добавление комментария
```bash
curl -X POST http://localhost:8080/api/posts/1/comments \
  -H "Content-Type: application/json" \
  -H "Authorization: Bearer <your-jwt-token>" \
  -d '{
    "content": "Great post!"
  }'
```

#### 9. Получение комментариев к посту
```bash
curl http://localhost:8080/api/posts/1/comments \
  -H "Authorization: Bearer <your-jwt-token>"
```

#### 10. Получение профиля пользователя
```bash
curl http://localhost:8080/api/profile \
  -H "Authorization: Bearer <your-jwt-token>"
```

**Ответ:**
```json
{
  "id": 1,
  "username": "john_doe",
  "email": "john@example.com"
}
```

## API Endpoints

### Health Check
| Метод | Endpoint | Описание | Требует Auth |
|-------|----------|---------|-------------|
| GET | `/api/health` | Проверка работоспособности сервиса | ❌ |

### Пользователи (Users)
| Метод | Endpoint | Описание | Требует Auth |
|-------|----------|---------|-------------|
| POST | `/api/register` | Регистрация нового пользователя | ❌ |
| POST | `/api/login` | Вход в систему | ❌ |
| GET | `/api/profile` | Получить профиль текущего пользователя | ✅ |

### Посты (Posts)
| Метод | Endpoint | Описание | Требует Auth |
|-------|----------|---------|-------------|
| GET | `/api/posts` | Получить все посты (с пагинацией через query параметры) | ✅ |
| GET | `/api/posts/{post_id}` | Получить пост по ID | ✅ |
| POST | `/api/posts` | Создать новый пост | ✅ |
| PUT | `/api/posts/{post_id}` | Обновить пост | ✅ |
| DELETE | `/api/posts/{post_id}` | Удалить пост | ✅ |

### Комментарии (Comments)
| Метод | Endpoint | Описание | Требует Auth |
|-------|----------|---------|-------------|
| GET | `/api/posts/{post_id}/comments` | Получить комментарии к посту | ✅ |
| POST | `/api/posts/{post_id}/comments` | Добавить комментарий | ✅ |

## 📁 Структура проекта

```
BlogManagement/
├── api/                         # API документация (опционально)
├── cmd/
│   └── api/
│       ├── main.go              # Точка входа приложения
│       └── main_test.go         # Тесты маршрутов
├── internal/
│   ├── handlers/
│   │   ├── auth_handler.go      # Обработчики аутентификации
│   │   ├── post_handler.go      # Обработчики постов
│   │   ├── comment_handler.go   # Обработчики комментариев
│   │   ├── not_allowed_handler.go # Обработчик запрещенных методов
│   │   └── utils.go             # Утилиты для обработчиков
│   ├── middleware/
│   │   ├── auth.go              # JWT middleware аутентификации
│   │   └── logging.go           # Middleware логирования
│   ├── model/
│   │   ├── models.go            # Структуры данных
│   │   └── dto.go               # Data Transfer Objects
│   ├── services/
│   │   ├── user_service.go      # Бизнес-логика пользователей
│   │   ├── post_service.go      # Бизнес-логика постов
│   │   ├── comment_service.go   # Бизнес-логика комментариев
│   │   ├── utils.go             # Утилиты сервисов
│   │   ├── post_service_test.go # Тесты постов
│   │   └── user_service_test.go # Тесты пользователей
│   └── storage/
│       ├── storage.go           # Интерфейсы хранилища
│       └── postgres_repo/
│           ├── postgres_database.go      # Подключение к БД
│           ├── user_repository.go        # Репозиторий пользователей
│           ├── post_repository.go        # Репозиторий постов
│           └── comment_repository.go     # Репозиторий комментариев
│       └── mocks/
│           ├── user_repository_mock.go   # Мок репозитория пользователей для тестов
│           ├── post_repository_mock.go   # Мок репозитория постов для тестов
├── migrations/
│   └── create_tables.sql        # Миграции БД
├── tests/                       # Дополнительные тесты
├── docker-compose.yml           # Docker Compose конфигурация
├── Dockerfile                   # Dockerfile для приложения
├── go.mod                       # Go модули
├── go.sum                       # Зависимости (генерируется автоматически)
├── init.sql                     # Инициализация БД
└── README.md                    # Этот файл
```

## 🏗️ Архитектура

Проект следует **Clean Architecture** паттерну с четырьмя слоями:

### 1. **Handlers Layer** 
- Обработка HTTP запросов
- Парсинг и валидация входных данных
- Возврат JSON ответов

### 2. **Services Layer**
- Бизнес-логика приложения
- Валидация бизнес-правил
- Работа с несколькими репозиториями

### 3. **Repository Layer**
- Взаимодействие с базой данных
- SQL запросы
- Трансформация данных

### 4. **Model Layer**
- Структуры данных (User, Post, Comment)
- Transfer Objects (DTO)
- Бизнес-модели

```
HTTP Request
    ↓
[Middleware] - JWT верификация и логгирование HTTP запросов
    ↓
[Handler] - парсинг запроса
    ↓
[Service] - бизнес-логика
    ↓
[Repository] - работа с БД
    ↓
[Database]
```

## Технологический стек

| Компонент | Технология | Версия | Назначение |
|-----------|-----------|--------|----------|
| Язык | Go | 1.25.0+ | Основной язык программирования |
| Web Framework | Gorilla Mux | 1.8.1 | HTTP маршрутизация |
| БД | PostgreSQL | 15+ | Релационная база данных |
| Драйвер БД | pgx/v5 | 5.9.1 | PostgreSQL драйвер для Go |
| Аутентификация | JWT (golang-jwt) | 5.3.1 | JWT токены |
| Шифрование | golang.org/x/crypto | 0.49.0 | Хеширование паролей (bcrypt) |
| Утилиты | godotenv | 1.5.1 | Загрузка .env файлов |
| Контейнеризация | Docker | Latest | Контейнеризация приложения |
| Оркетстрация | Docker Compose | Latest | Многоконтейнерные приложения |

