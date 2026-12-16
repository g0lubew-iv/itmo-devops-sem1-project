# Финальный проект 1 семестра

REST API-сервис для загрузки, обработки и выгрузки данных о ценах супермаркетов.

Проект реализован на языке Go с использованием PostgreSQL. Сервис позволяет импортировать данные из CSV-файлов, упакованных в ZIP или TAR-архивы, проверять корректность записей, обнаруживать дубликаты и экспортировать данные с фильтрацией.

## Требования к системе

Для локальной разработки и запуска приложения необходимы:

- Linux, macOS или Windows с поддержкой Go и Docker.
- Go версии 1.23.3 или совместимой.
- PostgreSQL 16 либо Docker для запуска PostgreSQL в контейнере.
- Git.
- Docker и Docker Compose (для контейнерного запуска).
- SSH-клиент (для развёртывания на удалённом сервере).

Используемые параметры PostgreSQL:

| Параметр | Значение               |
| -------- | ---------------------- |
| Host     | `localhost` (локально) |
| Port     | `5432`                 |
| User     | `validator`            |
| Password | `val1dat0r`            |
| Database | `project-sem-1`        |
| Table    | `prices`               |

HTTP-сервер по умолчанию запускается на порту `8080`.

## Установка и запуск

### 1. Клонирование проекта

```bash
git clone https://github.com/g0lubew-iv/itmo-devops-sem1-project-template
cd itmo-devops-sem1-project-template
```

### 2. Запуск PostgreSQL

Можно использовать установленный PostgreSQL или Docker:

```bash
docker run -d \
  --name prices-db \
  -p 5432:5432 \
  -e POSTGRES_DB=project-sem-1 \
  -e POSTGRES_USER=validator \
  -e POSTGRES_PASSWORD=val1dat0r \
  postgres:16-alpine
```

### 3. Установка зависимостей

```bash
go mod download
```

### 4. Запуск приложения

```bash
go run .
```

При запуске приложение подключается к PostgreSQL, создаёт необходимую таблицу (если она отсутствует) и запускает HTTP-сервер на порту `8080`.

Проверить работоспособность сервера можно запросом:

```bash
curl http://localhost:8080/health
```

Ожидаемый ответ:

```json
{
  "status": "ok"
}
```

### 5. Настройка переменных окружения

Приложение поддерживает следующие переменные окружения:

| Переменная    | Значение по умолчанию | Назначение        |
| ------------- | --------------------- | ----------------- |
| `DB_HOST`     | `localhost`           | Адрес PostgreSQL  |
| `DB_PORT`     | `5432`                | Порт PostgreSQL   |
| `DB_USER`     | `validator`           | Пользователь БД   |
| `DB_PASSWORD` | `val1dat0r`           | Пароль БД         |
| `DB_NAME`     | `project-sem-1`       | Название БД       |
| `APP_PORT`    | `8080`                | Порт HTTP-сервера |

Например:

```bash
export DB_HOST=localhost
export DB_PORT=5432
export DB_USER=validator
export DB_PASSWORD=val1dat0r
export DB_NAME=project-sem-1
export APP_PORT=8080

go run .
```

## Тестирование

В проекте предусмотрены модульные и интеграционные тесты.

Для запуска Go-тестов:

```bash
go test -v ./...
```

Для статического анализа:

```bash
go vet ./...
```

Для сборки приложения:

```bash
go build -o prices-api .
```

Также предусмотрен скрипт проверки API:

```bash
./scripts/tests.sh
```

Тесты проверяют:

- извлечение файлов из ZIP- и TAR-архивов;
- обработку CSV-файлов и проверку корректности данных;
- пропуск некорректных строк;
- обнаружение дубликатов;
- запись данных в PostgreSQL;
- импорт данных через POST;
- фильтрацию и экспорт данных через GET;
- работу HTTP-сервера.

Официальные автотесты сложного уровня были успешно пройдены.

## CI/CD

В проекте настроен GitHub Actions.

При отправке изменений в ветку `main` автоматически выполняется CI:

1. Загрузка исходного кода.
2. Установка Go.
3. Запуск Go-тестов.
4. Статический анализ с помощью `go vet`.
5. Сборка приложения.

После успешного завершения CI запускается CD:

1. Сборка Docker-образа.
2. Публикация образа в Docker Hub.
3. Подключение к виртуальной машине по SSH.
4. Обновление контейнера приложения.
5. Проверка доступности API.

Данные PostgreSQL сохраняются в Docker volume при обновлении контейнера приложения.

## Структура проекта

```text
project/
├── archive/       # Работа с ZIP и TAR
├── config/        # Конфигурация приложения
├── csvdata/       # Чтение, проверка и запись CSV
├── database/      # Работа с PostgreSQL
├── importer/      # Логика импорта данных
├── server/        # HTTP API и обработчики
├── sample_data/   # Пример CSV-данных
├── scripts/       # Bash-скрипты
├── .github/
│   └── workflows/ # CI/CD GitHub Actions
├── Dockerfile
├── .dockerignore
├── main.go
├── go.mod
├── go.sum
└── README.md
```

## Контакт

По вопросам, связанным с проектом, можно обращаться:

- Автор: Иван Голубев
- GitHub: https://github.com/g0lubew-iv/
- Email: g0lubew.iv@yandex.ru
