# Домашняя SQL-практика: пользователи сервиса заказов в PostgreSQL

На занятии разберём Docker и Compose. Дома сначала пройдите «Начать здесь — Docker и PostgreSQL.md». Этот файл — продолжение для самостоятельной работы дома, после запуска окружения.

Обработчики HTTP, структура User, команды запуска и тесты уже подготовлены. Ваша работа — миграция и пять TODO в `store.go`. Полного решения в этом архиве нет.

Пользователь — покупатель в знакомом сервисе заказов. Сначала сохраняем покупателей; связь с заказами добавим отдельно. JSON содержит только `id`, `email`, `name`, `created_at`. Поле status не входит в базовую работу.

## Описание решения

Описание ниже относится к коммиту `f1b2b91`. Далее изменил структуру проекта

> Пока что не добавил тесты и описание нового решения, но ручки все реализованы

Была создана миграция создания таблица. Миграция создает таблицу `users` и индекс `created_at`. При откате таблица удаляется

Также были реализованы методы для работы с БД:

- `Open()`:  метод открывает базу данных Postgres, задает ее параметры и проверяет ее соедения
- `Create()`: создает запись в БД пользователя с заданной почтой и именем
- `GetByID()`: получение пользователя по ID
- `List()`:  выводит список пользователей по возрастанию id с заданным лимитом

Для запуска БД были использованы команды из этапа подготовки:

```bash
docker compose up -d --wait
export DATABASE_URL='postgres://postgres:postgres@127.0.0.1:55414/lesson14?sslmode=disable'
export TEST_DATABASE_URL="$DATABASE_URL"
```

Для применения и проверки миграций:

```bash
go run ./cmd/migrate -up
go run ./cmd/migrate -status
```

После написания всех методов проверка тестов из рабочей директории:

```bash
go test -v ./...
```

```bash
=== RUN   TestStoreCreateGetList
2026/12/14 23:02:11 OK   00001_create_users.sql (23.1ms)
2026/12/14 23:02:11 goose: successfully migrated database to version: 1
--- PASS: TestStoreCreateGetList (0.09s)
=== RUN   TestStoreConcurrentDuplicate
2026/12/14 23:02:11 OK   00001_create_users.sql (24.25ms)
2026/12/14 23:02:11 goose: successfully migrated database to version: 1
--- PASS: TestStoreConcurrentDuplicate (0.10s)
=== RUN   TestStoreCancelled
2026/12/14 23:02:11 OK   00001_create_users.sql (22.52ms)
2026/12/14 23:02:11 goose: successfully migrated database to version: 1
--- PASS: TestStoreCancelled (0.07s)
=== RUN   TestMigrationsDownUp
2026/12/14 23:02:11 OK   00001_create_users.sql (26.62ms)
2026/12/14 23:02:11 goose: successfully migrated database to version: 1
2026/12/14 23:02:11 OK   00001_create_users.sql (10.25ms)
2026/12/14 23:02:11 OK   00001_create_users.sql (24.84ms)
2026/12/14 23:02:11 goose: successfully migrated database to version: 1
--- PASS: TestMigrationsDownUp (0.12s)
PASS
ok      usersdb 0.385s
?       usersdb/cmd/api [no test files]
?       usersdb/cmd/check-db    [no test files]
?       usersdb/cmd/demo        [no test files]
?       usersdb/cmd/migrate     [no test files]
```

Все тесты проходит, пропущенных нет

Также была проверена работы БД с помощью демо:

``` bash
go run ./cmd/demo
```

```bash
created: id=1 email=demo-1797276653565084879@lesson.local name=Покупатель
go run ./cmd/demo -id 1
```

```bash
go run ./cmd/demo -id 1
```

```bash
loaded: id=1 email=demo-1797276653565084879@lesson.local name=Покупатель
```

После перезапуска API БД работает корректно:

```bash
ADDR=127.0.0.1:8080 go run ./cmd/api
```

Во втором терминале создал пользователя:

```bash
curl -i -X POST http://127.0.0.1:8080/users \
  -H 'Content-Type: application/json' \
  -d "{\"email\":\"restart-$(date +%s)@lesson.local\",\"name\":\"Проверка перезапуска\"}"
```

Вывод:

```bash
HTTP/1.1 201 Created
Content-Type: application/json
Date: Mon, 14 Dec 2026 20:07:29 GMT
Content-Length: 148

{"id":2,"email":"restart-1797278849@lesson.local","name":"Проверка перезапуска","created_at":"2026-12-14T23:07:29.626454+03:00"}
```

Остановил API с помощью `Ctrl+C` и запустил той же командой

Во втором терминале выполнил запрос, подставив полученный `id`:

```bash
curl -i http://127.0.0.1:8080/users/2
```

Вывод:

```bash
HTTP/1.1 200 OK
Content-Type: application/json
Date: Mon, 14 Dec 2026 20:08:13 GMT
Content-Length: 148

{"id":2,"email":"restart-1797278849@lesson.local","name":"Проверка перезапуска","created_at":"2026-12-14T23:07:29.626454+03:00"}
```

Все совпадает. БД работает корректно после перезапуска API

## Подготовка

В терминале **из этой папки**:

```bash
docker compose up -d --wait
export DATABASE_URL='postgres://postgres:postgres@127.0.0.1:55414/lesson14?sslmode=disable'
export TEST_DATABASE_URL="$DATABASE_URL"
go mod download
```

В Windows PowerShell вместо двух строк export используйте `$env:DATABASE_URL = 'postgres://postgres:postgres@127.0.0.1:55414/lesson14?sslmode=disable'` и `$env:TEST_DATABASE_URL = $env:DATABASE_URL`.

В новом терминале экспорт повторить. Для TEST_DATABASE_URL использовать только учебную БД с правом создавать схемы. Тесты создают и удаляют собственные схемы `lesson14_test_*`, пользовательские таблицы не очищают. Без TEST_DATABASE_URL интеграционные тесты пропускаются; это не подтверждает работоспособность. С заданной переменной недоступная БД считается ошибкой.

## Шаг 1: схема и подключение

В `migrations/00001_create_users.sql` реализуйте Up и Down. Нужны `id BIGSERIAL PRIMARY KEY`, `email TEXT NOT NULL UNIQUE`, `name TEXT NOT NULL`, `created_at TIMESTAMPTZ NOT NULL DEFAULT now()`. Добавьте индекс по created_at. Это учебный пример индекса: в реальном сервисе индекс выбирают под запросы.

В `Open` создайте sqlx.DB, задайте MaxOpenConns=10, MaxIdleConns=5, ConnMaxLifetime=30 минут. Проверьте PingContext с таймаутом 3 секунды от переданного контекста. При ошибке закройте пул.

```bash
go run ./cmd/migrate -up
go run ./cmd/migrate -status
```

Не запускайте миграцию с пустым TODO: goose может отметить её выполненной. Если так случилось в вашей учебной базе, откатите пустую версию командой `-down`, допишите файл и выполните `-up`. Уже применённые миграции в общей среде не редактируют.

## Шаг 2: запись и чтение

Реализуйте Create и GetByID. В Create потренируйте BeginTxx → отложенный Rollback → INSERT RETURNING → StructScan → Commit. Все запросы выполняйте через tx. Успех возвращайте после успешного Commit. Предварительный SELECT EXISTS необязателен: он не устраняет гонку. Нарушение ограничения users_email_key с кодом PostgreSQL 23505 переведите в ErrEmailTaken.

Один INSERT уже атомарен; отдельная транзакция здесь нужна для упражнения и будущего расширения. Смысл объединения нескольких изменений показан в демонстрации 04.

GetByID: явный список колонок, WHERE id=$1; sql.ErrNoRows преобразуется в ErrNotFound. Значения передавайте параметрами, не склеивайте SQL со строками пользователя.

## Шаг 3: список и проверка

List возвращает записи по id по возрастанию; limit от 1 до 100, вне диапазона — 50. Пустой результат — непустой по указателю срез нулевой длины: JSON `[]`, а не `null`.

```bash
go test -race -v -timeout 60s ./...
go run ./cmd/demo
```

Для проверки сохранения данных запустите `go run ./cmd/demo`. Программа создаст пользователя и напечатает готовую команду чтения по его ID. После завершения выполните эту команду в том же терминале: запись должна остаться. HTTP-обработчики можно отдельно изучить в редакторе; для базовой проверки хранилища сервер запускать не требуется.

Готово, если миграции применяются, тесты действительно выполняются без SKIP, а второй процесс читает созданную запись. Дополнительно посмотрите «Домашнее задание.md».
