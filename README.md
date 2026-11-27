# FORMA

Сайт компании офисной мебели с админ-панелью. В репозитории находятся фронтенд на Vue и бэкенд на Go с PostgreSQL.

- Публичный сайт: каталог товаров на четырех языках (ru, kk, en, zh), форма заявки.
- Админка: товары, категории, загрузка фотографий, заявки со статусами.
- Уведомления о новых заявках приходят в Telegram.

## Состав репозитория

| Папка или файл | Что это |
|---|---|
| `backend/` | сервер на Go: REST API, миграции базы, загрузка файлов, Telegram |
| `backend/migrations/` | SQL-миграции, применяются автоматически при старте сервера |
| `frontend/` | сайт и админка на Vue, сборка Vite и конфигурация nginx |
| `docker-compose.yml` | запуск сайта, бэкенда и PostgreSQL одной командой |
| `.env.example` | пример настроек, из него делается `.env` |
| `docs/api-contract.md` | контракт API: адреса, форматы запросов и ошибок |

## Быстрый запуск (Docker)

Нужен Docker Desktop (или Docker Engine с плагином Compose v2). Go устанавливать не нужно.

1. Создайте файл настроек:

   ```bash
   cp .env.example .env
   ```

2. Откройте `.env` и заполните:
   - `POSTGRES_PASSWORD`: пароль базы (латинские буквы и цифры);
   - `JWT_SECRET`: секретный ключ, не короче 32 символов. Сгенерировать: `openssl rand -hex 32`;
   - `ADMIN_EMAIL` и `ADMIN_PASSWORD`: логин и пароль первого администратора (пароль не короче 8 символов).

3. Запустите:

   ```bash
   docker compose up -d --build
   ```

4. Проверьте:

   ```bash
   docker compose ps
   curl http://localhost:8080/api/categories
   ```

   База должна перейти в состояние `healthy`, а `backend` и `frontend` — запуститься. Запрос к категориям возвращает JSON-массив.

При первом запуске база создается сама: миграции из `backend/migrations/` применяются автоматически, а первый администратор создается из `ADMIN_EMAIL` и `ADMIN_PASSWORD`.

| Сервис | Адрес |
|---|---|
| Сайт | http://localhost:8080 |
| Админка | http://localhost:8080/admin |
| API | http://localhost:8080/api |
| Загруженные картинки | http://localhost:8080/uploads/... |
| PostgreSQL (для pgAdmin) | localhost:5433, база `forma`, пользователь `forma` |

### Полезные команды

| Что нужно | Команда |
|---|---|
| посмотреть логи сервера | `docker compose logs -f backend` |
| остановить | `docker compose stop` |
| запустить снова | `docker compose start` |
| пересобрать после изменений в коде | `docker compose up -d --build` |
| остановить и удалить контейнеры (данные сохранятся) | `docker compose down` |
| удалить все, включая базу и загруженные файлы | `docker compose down -v` |

## Тестовый доступ в админку

Администратор создается при запуске из переменных `ADMIN_EMAIL` и `ADMIN_PASSWORD`. Вход:

```bash
curl -X POST http://localhost:8080/api/admin/auth/login \
  -d '{"email":"admin@example.com","password":"ВАШ_ПАРОЛЬ"}'
```

В ответе приходит `token`. Его передают в заголовке `Authorization: Bearer <token>` во всех запросах `/api/admin/...`. Токен действует 24 часа.

Если администратор с такой почтой уже есть в базе, смена `ADMIN_PASSWORD` пароль не меняет. Чтобы создать администратора заново, удалите запись и перезапустите сервер:

```bash
docker compose exec db psql -U forma -d forma -c "DELETE FROM admin_users;"
docker compose restart backend
```

## Переменные окружения

| Переменная | Обязательная | Описание |
|---|---|---|
| `DATABASE_URL` | да | адрес базы; Compose по умолчанию подставляет адрес локальной PostgreSQL |
| `DATABASE_URL_UNPOOLED` | нет | прямое подключение к той же базе для миграций, если `DATABASE_URL` указывает на пулер Neon |
| `JWT_SECRET` | да | ключ для подписи токенов, не короче 32 символов |
| `ADMIN_EMAIL` | да | почта первого администратора |
| `ADMIN_PASSWORD` | да | пароль первого администратора, не короче 8 символов |
| `POSTGRES_PASSWORD` | нет | пароль базы (по умолчанию тестовый, для сервера задайте свой) |
| `CORS_ORIGINS` | нет | адреса фронтенда через запятую (по умолчанию `http://localhost:5173`) |
| `TELEGRAM_BOT_TOKEN` | нет | токен бота; без него уведомления выключены |
| `TELEGRAM_CHAT_ID` | нет | ID чата или нескольких чатов через запятую |
| `ADMIN_BASE_URL` | нет | адрес админки для ссылки в сообщении Telegram |
| `UPLOADS_DIR` | нет | папка для загруженных картинок (по умолчанию `uploads`, в Docker `/app/uploads`) |
| `TRUST_PROXY` | нет | в Compose по умолчанию `true`, поскольку Go доступен через nginx. При прямой раздаче из Go используйте `false` |

## Подключение Telegram-бота

1. В Telegram откройте `@BotFather`, отправьте `/newbot`, задайте имя и логин (оканчивается на `bot`). Он выдаст токен.
2. Откройте созданного бота и отправьте ему любое сообщение (для группы: добавьте бота в группу и напишите там сообщение).
3. Узнайте ID чата: откройте в браузере `https://api.telegram.org/bot<ТОКЕН>/getUpdates` и найдите `"chat":{"id":...}`. Для личного чата число положительное, для группы отрицательное.
4. Впишите `TELEGRAM_BOT_TOKEN` и `TELEGRAM_CHAT_ID` в `.env` и перезапустите: `docker compose up -d`.
5. Отправьте тестовую заявку: сообщение должно прийти в течение нескольких секунд.

Если Telegram недоступен, заявка все равно сохраняется. Повторно отправить уведомление можно из админки или запросом `POST /api/admin/orders/{id}/notify`.

Токен бота нельзя публиковать и коммитить. Если он попал в чужие руки, получите новый у `@BotFather` командой `/revoke`.

## Разработка фронтенда

При запущенном Compose выполните `npm ci` и `npm run dev` в папке `frontend`. Vite на порту 5173 проксирует `/api` и `/uploads` на nginx по адресу `http://localhost:8080`.

Для другого сервера создайте локальный файл `frontend/.env.development.local` с настройкой `FORMA_API_PROXY_TARGET=http://адрес-сервера:8080` и перезапустите Vite. Этот файл исключён из Git и Docker-сборки.

## Запуск Go без контейнера (для разработки)

Нужен Go. Базу поднимаем в Docker, сервер запускаем из папки `backend`:

```bash
docker compose up -d db

cd backend
export DATABASE_URL=postgres://forma:ВАШ_ПАРОЛЬ_БАЗЫ@localhost:5433/forma
export JWT_SECRET=...
export ADMIN_EMAIL=admin@example.com
export ADMIN_PASSWORD=...
go run .
```

Перед запуском `go run .` остановите контейнеры `frontend` и `backend`, если они работают. Порт 8080 нужен локальному Go-серверу.

Проверка кода перед коммитом:

```bash
cd backend
gofmt -w . && go vet ./... && go build .
```

## PostgreSQL в Neon

Передайте `DATABASE_URL` и `DATABASE_URL_UNPOOLED` сервису Go. Для Vercel добавьте их в переменные окружения проекта. Для локального Compose, если Neon CLI записал их в `.env.local`, загрузите оба файла из корня проекта:

```bash
docker compose --env-file .env --env-file .env.local up -d --build
```

В `.env` остаются настройки приложения из `.env.example`. Если Neon записал подключение прямо в `.env`, достаточно обычной команды `docker compose up -d --build`.

После запуска проверьте `GET /api/categories?lang=ru` и вход через `/admin`.

### Фото на Vercel

Добавьте `UPLOADS_STORAGE=postgres` в окружение Production. Go будет сохранять новые загрузки в PostgreSQL и отдавать их по существующим адресам `/uploads/…`. При обычном запуске Compose файлы по-прежнему хранятся в томе `uploads`. Предел Vercel для тела запроса составляет 4,5 МБ вместе с данными формы.

Для миграции старых фото выполните на Mac из корня FORMA, где расположен файл настроек Compose. Команды берут последнюю копию с рабочего стола и импортируют её в базу `forma_import` на ветке `production`:

```bash
backup_dir=$(ls -td "$HOME"/Desktop/forma-backup.* | head -n 1)
restore_dsn=$(npx --yes neon@latest connection-string production --project-id cold-feather-47184004 --database-name forma_import)
test -n "$restore_dsn" && test -s "$backup_dir/uploads.tar.gz" &&
docker compose build backend &&
DATABASE_URL="$restore_dsn" DATABASE_URL_UNPOOLED="$restore_dsn" \
  docker compose run --rm --no-deps -T -e DATABASE_URL -e DATABASE_URL_UNPOOLED \
  backend /app/forma import-uploads < "$backup_dir/uploads.tar.gz"
unset restore_dsn
```

Импортер печатает число новых файлов. Повторный запуск сохраняет уже загруженные файлы и добавляет только отсутствующие. После деплоя откройте фото товара и логотип партнёра на публичном сайте.

### Личный Telegram администратора

Используйте токен действующего бота `TELEGRAM_BOT_TOKEN`. Добавьте в Production имя бота `TELEGRAM_BOT_USERNAME` и секрет `TELEGRAM_WEBHOOK_SECRET` (например, из `openssl rand -hex 32`). `ADMIN_BASE_URL` задаёт адрес сайта для ссылок на заявки.

После деплоя зарегистрируйте у бота webhook по адресу `https://<домен>/api/telegram/webhook` с тем же секретом. Выполняйте команду в терминале, где `TELEGRAM_BOT_TOKEN`, `TELEGRAM_WEBHOOK_SECRET` и `ADMIN_BASE_URL` уже заданы:

```bash
curl --fail-with-body -sS -X POST "https://api.telegram.org/bot${TELEGRAM_BOT_TOKEN}/setWebhook" \
  --data-urlencode "url=${ADMIN_BASE_URL%/}/api/telegram/webhook" \
  --data-urlencode "secret_token=${TELEGRAM_WEBHOOK_SECRET}" \
  --data-urlencode 'allowed_updates=["message"]'
```

В профиле FORMA нажмите «Привязать Telegram», откройте бота и нажмите «Старт». Вернитесь в профиль и проверьте статус. Личные уведомления о заявках учитывают переключатель «Новые заявки» и содержат номер и ссылку на админку. Общий чат из `TELEGRAM_CHAT_ID` продолжает получать уведомления.

## API

Полное описание: `docs/api-contract.md`. Коротко:

Готовая коллекция запросов для Postman: docs/forma.postman_collection.json (Import, затем заполнить adminEmail и adminPassword в переменных коллекции).

| Что | Адрес |
|---|---|
| каталог | `GET /api/products?lang=ru&category=slug` |
| категории | `GET /api/categories?lang=ru` |
| заявка | `POST /api/orders` |
| вход администратора | `POST /api/admin/auth/login` |
| товары, категории, заявки, загрузка файлов | `/api/admin/...` (нужен токен) |

Ограничения: заявки не более 5 в минуту, попытки входа не более 10 в минуту с одного IP.

## Перед публикацией на сервер

- Укажите `FORMA_PUBLIC_URL=https://ваш-домен` в корневом `.env` и пересоберите фронтенд через `docker compose up -d --build`. Адрес используется в метаданных языковых страниц, подготовленных при сборке.
- Перед публикацией обновите черновой текст политики в `frontend/src/i18n/siteCopy.ts` на всех четырёх языках, укажите владельца и рабочий контакт. После утверждения текста уберите отметку черновика и `noindex` для страницы политики.

- Замените все секреты (`JWT_SECRET`, `ADMIN_PASSWORD`, `POSTGRES_PASSWORD`, токен бота), `.env` не коммитьте.
- Уберите публикацию порта базы (строка с `5433` в `docker-compose.yml`).
- Настройте HTTPS на внешнем обратном прокси. В Compose запросы к бэкенду идут через nginx контейнера `frontend`, у `backend` нет опубликованного порта.
- Укажите реальные адреса сайта и админки в `CORS_ORIGINS` и `ADMIN_BASE_URL`.
- Настройте резервное копирование тома `pgdata` и загруженных файлов (том `uploads`).

## Частые проблемы

| Симптом | Причина и решение |
|---|---|
| `required variable JWT_SECRET is missing` | нет файла `.env` или в нем не заполнены обязательные переменные |
| порт 8080 занят | остановите `go run .` или другой процесс, который его использует |
| `password authentication failed` | пароль базы изменили после первого запуска: том хранит старый. Верните прежний пароль или, если данные не нужны, выполните `docker compose down -v` |
| `address already in use` на порту 5433 | порт занят другим PostgreSQL, замените число слева в строке `127.0.0.1:5433:5432` |
| в Telegram ничего не приходит | в логах `docker compose logs backend` ищите строки `telegram:`: `401` значит неверный токен, `400` неверный ID чата, `403` бот не может писать (отправьте ему `/start`) |
| браузер блокирует запросы к API | адрес фронтенда не указан в `CORS_ORIGINS` |
