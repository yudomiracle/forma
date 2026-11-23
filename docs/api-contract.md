# Контракт API: сайт FORMA с админ-панелью

Версия 0.5 · Backend (Go) ↔ Frontend · заменяет версии 0.1-0.4

**Что нового в 0.5:** контент сайта (`/api/content`, `/api/admin/content`, раздел 10) и профиль администратора (`/api/admin/profile`, смена пароля, сеансы, раздел 11). Токены теперь привязаны к сеансам и отзываются на сервере: после обновления все выданные ранее токены перестают работать, нужен повторный вход.

**Что было нового в 0.4:** партнёры (публичный `GET /api/partners` и админские эндпоинты, раздел 9). Остальное как в 0.3.

**Что было нового в 0.3:** статус подключения Telegram для админки (`GET /api/admin/integrations/telegram/status`), описание запуска всего проекта через Docker Compose. Все остальные эндпоинты как в 0.2: категории и фильтр по ним, `category_id` в товаре, загрузка изображений и раздача `/uploads/...`, `GET /api/admin/products/{id}`, лимиты запросов, CORS.

Готовые запросы для проверки: `docs/forma.postman_collection.json`.

## 1. Общие правила

- Базовый адрес: `/api`. Обмен в JSON (UTF-8), заголовок `Content-Type: application/json`, кроме загрузки файла.
- Идентификаторы (`id`): UUID-строки.
- Цены: целое число в тенге (`12500`). Пробелы и знак ₸ добавляет Frontend.
- Даты: ISO 8601, UTC (`2026-10-16T12:30:00Z`).
- Языки: `ru`, `kk`, `en`, `zh` (китайский это `zh`, не `cn`). Публичные запросы принимают `?lang=`; без параметра или с неизвестным значением используется `ru`. Если перевода нет, приходит русский текст.
- Админские запросы: заголовок `Authorization: Bearer <токен>`. Ответ 401 значит «войди заново».
- Списки в админке (товары, заявки): `?page=1`, по 20 записей. Ответ: `items`, `total`, `page`, `page_size`.
- Картинки: `image_url` это путь вида `/uploads/<uuid>.jpg`. Полный адрес: адрес сервера плюс этот путь. Если у Frontend dev-сервер с прокси, проксируйте и `/uploads`, не только `/api`.
- CORS: разрешены адреса из настройки сервера `CORS_ORIGINS` (по умолчанию `http://localhost:5173`). При запуске через Docker Compose фронтенд и API отдаются с одного адреса (nginx проксирует `/api` и `/uploads`), и CORS не нужен.
- Лимиты (на один IP, за минуту): `POST /api/orders` до 5 запросов, `POST /api/admin/auth/login` до 10, `PUT /api/admin/profile/password` до 5. Превышение: 429 `TOO_MANY_REQUESTS` и заголовок `Retry-After: 60`.
- Неизвестные поля в теле запроса сервер игнорирует без ошибки. Если имя поля написано неверно (например, `productId` вместо `product_id`), значение не будет учтено.

### Формат ошибок

```
{ "error": { "code": "VALIDATION_ERROR", "message": "Validation failed", "fields": { "phone": "invalid_format" } } }
```

- `code`: тип ошибки для программы.
- `message`: английский текст для разработчика, пользователю не показывать.
- `fields`: только у 400. Ключ это поле (для вложенных через точку: `name.ru`), значение это код причины. Тексты на нужном языке Frontend подбирает сам.

Коды причин: `required`, `too_short`, `too_long`, `invalid_format`, `out_of_range`, `consent_required`, `not_found`, `already_exists`, `invalid_transition`, `invalid_password` (неверный текущий пароль при его смене).

| HTTP | code | Когда |
|---|---|---|
| 400 | VALIDATION_ERROR | данные не прошли проверку |
| 401 | UNAUTHORIZED | нет токена, он неверный или просрочен; неверный логин или пароль |
| 404 | NOT_FOUND | записи нет (в том числе id не в формате UUID) |
| 413 | FILE_TOO_LARGE | файл больше 5 МБ |
| 415 | UNSUPPORTED_FILE_TYPE | не jpg, png или webp |
| 429 | TOO_MANY_REQUESTS | превышен лимит запросов |
| 502 | TELEGRAM_ERROR | Telegram не принял сообщение (повторная отправка) |
| 500 | INTERNAL_ERROR | ошибка сервера |

## 2. Публичные эндпоинты

### GET /api/categories?lang=kk

Активные категории по `sort_order`. Ответ 200:

```
[ { "id": "…", "slug": "chairs", "name": "Кресла" } ]
```

`name` уже на языке запроса. Нет категорий: `[]`.

### GET /api/products?lang=kk&category=chairs

Активные товары по `sort_order`, без страниц. `category` необязательный, это slug категории; неизвестный slug даёт `[]`. Ответ 200:

```
[ { "id": "…", "name": "Кресло", "description": "…", "price": 45000,
    "image_url": "/uploads/9b1c….webp",
    "category": { "id": "…", "slug": "chairs", "name": "Кресла" } } ]
```

`category` равно `null`, если у товара нет категории или категория скрыта. Товары скрытой категории остаются в каталоге.

### GET /api/products/{id}?lang=kk

Один товар, поля те же. Скрытый или несуществующий: 404.

### POST /api/orders

Тело запроса:

```
{ "product_id": "…", "name": "Айгерим", "phone": "+7 701 123 45 67",
  "email": "client@mail.kz", "quantity": 2, "comment": "Нужна доставка",
  "lang": "kk", "consent": true, "website": "" }
```

| Поле | Обязательное | Проверка |
|---|---|---|
| product_id | нет | UUID активного товара; для общей заявки не передавать или `null` |
| name | да | 2-50 символов |
| phone | да | `+` и 10-15 цифр; пробелы, дефисы и скобки допустимы |
| email | нет | корректный email |
| quantity | да | целое число 1-999 (число, не строка) |
| comment | нет | до 500 символов |
| lang | да | `ru`, `kk`, `en` или `zh` |
| consent | да | `true` |
| website | нет | скрытое поле-ловушка, всегда отправляйте пустую строку |

Ответ 201: `{ "number": 123 }`. В заявку копируются название (RU) и цена товара на момент заказа. Сбой Telegram на ответ не влияет. Если `website` не пустое, ответ 201 приходит как обычно, но заявка не сохраняется.

Ошибки: 400 (если товара нет или он скрыт: `fields: { "product_id": "not_found" }`), 429.

## 3. Админка: вход

### POST /api/admin/auth/login

Тело: `{ "email": "…", "password": "…" }`. Ответ 200: `{ "token": "…", "expires_at": "2026-10-17T12:30:00Z" }`. Токен действует 24 часа. Неверная почта или пароль: 401 (ответ одинаковый). Лимит 10 попыток в минуту.

### POST /api/admin/auth/logout

Ответ 204. Отзывает текущий сеанс на сервере: этот токен перестаёт работать сразу. Панель после этого удаляет токен у себя.

Все остальные эндпоинты из разделов 4-8 требуют заголовок `Authorization: Bearer <токен>`.

## 4. Админка: категории

Объект категории (все языки; нет перевода это пустая строка):

```
{ "id": "…", "slug": "chairs",
  "name": { "ru": "Кресла", "kk": "", "en": "Chairs", "zh": "" },
  "is_active": true, "sort_order": 0,
  "created_at": "…", "updated_at": "…" }
```

| Метод и адрес | Что делает | Ответ |
|---|---|---|
| GET /api/admin/categories | все категории по `sort_order`, массив без страниц | 200 |
| GET /api/admin/categories/{id} | одна категория | 200, 404 |
| POST /api/admin/categories | создать | 201 |
| PUT /api/admin/categories/{id} | заменить целиком | 200, 404 |
| DELETE /api/admin/categories/{id} | удалить; товары остаются, у них `category_id` становится `null` | 204, 404 |

Тело POST и PUT: `{ "slug": "chairs", "name": { "ru": "…", "en": "…" }, "is_active": true, "sort_order": 0 }`.

| Поле | Обязательное | Проверка |
|---|---|---|
| slug | да | маленькие латинские буквы, цифры и дефис (`office-chairs`), 2-60 символов, уникальный; занятый даёт `slug: already_exists` |
| name.ru | да | 1-100 символов |
| name.kk, name.en, name.zh | нет | до 100 символов |
| is_active | нет | по умолчанию `true` |
| sort_order | нет | целое от -1 000 000 до 1 000 000, по умолчанию 0; иначе `out_of_range` |

## 5. Админка: товары

Объект товара (все языки):

```
{ "id": "…",
  "name": { "ru": "Кресло", "kk": "", "en": "Chair", "zh": "" },
  "description": { "ru": "…", "kk": "", "en": "", "zh": "" },
  "price": 45000, "image_url": "/uploads/9b1c….webp",
  "is_active": true, "sort_order": 0, "category_id": "…",
  "translations": { "ru": true, "kk": false, "en": false, "zh": false },
  "created_at": "…", "updated_at": "…" }
```

`translations` показывает, на каких языках заполнены и название, и описание. `category_id` равно `null`, если категории нет.

### GET /api/admin/products?page=1&search=кресло&status=all&category_id=…

- `search`: по русскому названию, регистр не важен.
- `status`: `all` (по умолчанию), `active`, `hidden`.
- `category_id`: UUID категории или `none` (товары без категории); без параметра все.
- Порядок: по `sort_order`, затем недавно изменённые.

Ответ 200: `{ "items": [ товар, … ], "total": 57, "page": 1, "page_size": 20 }`.

### GET /api/admin/products/{id}

Один товар независимо от статуса (скрытые тоже). 200 или 404.

### POST /api/admin/products и PUT /api/admin/products/{id}

PUT заменяет товар целиком (присылайте все поля). Скрыть или показать товар: тот же PUT с другим `is_active`. Ответ POST 201, PUT 200 (объект товара), 404 если товара нет.

```
{ "name": { "ru": "…", "en": "…" }, "description": { "ru": "…", "en": "…" },
  "price": 45000, "image_url": "/uploads/9b1c….webp",
  "is_active": true, "sort_order": 0, "category_id": "…" }
```

| Поле | Обязательное | Проверка |
|---|---|---|
| name.ru | да | 1-150 символов |
| name.kk, name.en, name.zh | нет | до 150 символов |
| description.ru | да | 1-1000 символов |
| description.kk, description.en, description.zh | нет | до 1000 символов |
| price | да | целое от 0 до 2 000 000 000 |
| image_url | да | путь, полученный от `/api/admin/uploads` |
| is_active | нет | по умолчанию `true` |
| sort_order | нет | целое от -1 000 000 до 1 000 000, по умолчанию 0; иначе `out_of_range` |
| category_id | нет | UUID существующей категории; `null` или `""` значит «без категории»; несуществующая даёт `category_id: not_found` |

Пример ошибки: `{ "error": { "code": "VALIDATION_ERROR", "message": "Validation failed", "fields": { "name.ru": "required", "price": "out_of_range" } } }`. Для вложенных полей ключ с точкой, чтобы подсветить нужную вкладку языка.

### DELETE /api/admin/products/{id}

Ответ 204 или 404. Заявки не ломаются: в них хранятся название и цена на момент заказа. Файл картинки удаляется, если на него больше не ссылается ни один товар. При замене `image_url` в PUT старый файл удаляется так же.

## 6. Админка: загрузка изображений

### POST /api/admin/uploads

Формат `multipart/form-data`, поле `file`. Разрешены jpg, png, webp до 5 МБ; тип проверяется по содержимому файла, а не по имени. Ответ 201: `{ "image_url": "/uploads/9b1c….webp" }`.

Ошибки: 400 `fields: { "file": "required" }` (нет файла), 413 (больше 5 МБ), 415 (не тот тип).

Порядок работы панели: сначала загрузить файл, затем передать полученный `image_url` в товар. Файлы доступны без токена по `GET /uploads/<имя>`. Заголовок `Content-Type` для загрузки вручную не ставьте: браузер сам добавит границы multipart.

## 7. Админка: заявки

Объект заявки:

```
{ "id": "…", "number": 123, "product_id": "…", "product_name": "Кресло",
  "product_price": 45000, "quantity": 2, "total": 90000,
  "customer_name": "Айгерим", "customer_phone": "+7 701 123 45 67",
  "customer_email": "client@mail.kz", "comment": "Нужна доставка",
  "lang": "kk", "status": "new", "telegram_sent": true,
  "created_at": "…", "updated_at": "…" }
```

`total` это цена × количество. Для общей заявки `product_id`, `product_name`, `product_price` и `total` равны `null`; `customer_email` и `comment` тоже могут быть `null`.

### GET /api/admin/orders?page=1&status=new&date_from=2026-10-01&date_to=2026-10-31

- `status`: `new`, `in_progress`, `done`, `cancelled`; без параметра все.
- `date_from`, `date_to`: даты `ГГГГ-ММ-ДД`, обе границы включаются.
- Порядок: сначала новые.

Ответ 200: `{ "items": [ заявка, … ], "total": 57, "page": 1, "page_size": 20, "new_count": 4 }`. `new_count` это число заявок со статусом `new` во всей базе, независимо от фильтров (для счётчика в меню).

### GET /api/admin/orders/{id}

Объект заявки. 200 или 404.

### PATCH /api/admin/orders/{id}

Тело: `{ "status": "in_progress" }`. Ответ 200 (объект заявки), 404.

| Из статуса | Можно перейти в |
|---|---|
| new | in_progress, cancelled |
| in_progress | done, cancelled |
| done, cancelled | менять нельзя |

Недопустимый переход: 400, `fields: { "status": "invalid_transition" }`. Неизвестный статус: `invalid_format`. Удаления заявок нет.

### POST /api/admin/orders/{id}/notify

Повторная отправка уведомления в Telegram, тело не нужно. Ответ 200: `{ "telegram_sent": true }`. Если Telegram не настроен или не принял сообщение: 502 `TELEGRAM_ERROR`.

## 8. Админка: интеграции

### GET /api/admin/integrations/telegram/status

Показывает, подключён ли Telegram. Сервер обращается к Telegram (метод `getMe`) с таймаутом 8 секунд, поэтому запрос лучше делать при открытии страницы настроек, а не на каждом экране.

```
{ "connected": true, "bot_name": "FORMA Notify",
  "last_success_at": "2026-11-09T10:15:00Z", "last_error": null }
```

| Состояние | Код | connected | Что показать |
|---|---|---|---|
| подключён | 200 | `true` | «Telegram подключён», имя бота |
| не настроен | 200 | `false` | «Не настроен»: `last_error` равно `telegram is not configured` |
| токен отклонён | 200 | `false` | «Токен недействителен»: `last_error` содержит причину от Telegram |
| проверить не удалось (нет сети, таймаут) | 503 | `null` | «Не удалось проверить, повторите позже» |

Поле `bot_name` равно `null`, если подключения нет. `last_success_at` это время последней успешной проверки (после перезапуска сервера пока не было проверок это `null`). Токен бота и идентификаторы чатов в ответ не попадают.

Важно: статус «подключён» подтверждает только, что токен рабочий. Попадут ли сообщения в нужный чат, проверяется отправкой тестовой заявки или повтором `POST /api/admin/orders/{id}/notify`.

## 9. Партнёры

Объект партнёра (название не переводится):

```
{ "id": "…", "name": "Kaspi", "logo_url": "/uploads/9b1c….png",
  "website_url": "https://example.com", "is_active": true, "sort_order": 0,
  "created_at": "…", "updated_at": "…" }
```

`website_url` равно `null`, если ссылки нет. `logo_url` это путь, полученный от `/api/admin/uploads` (раздел 6).

### GET /api/partners

Публичный. Только активные партнёры по `sort_order`, без страниц. Нет партнёров: `[]`. Ответ 200:

```
[ { "id": "…", "name": "Kaspi", "logo_url": "/uploads/9b1c….png",
    "website_url": "https://example.com" } ]
```

### Админка (нужен `Authorization: Bearer <токен>`)

| Метод и адрес | Что делает | Ответ |
|---|---|---|
| GET /api/admin/partners | все партнёры (и скрытые) по `sort_order`, массив без страниц | 200 |
| GET /api/admin/partners/{id} | один партнёр | 200, 404 |
| POST /api/admin/partners | создать | 201 |
| PUT /api/admin/partners/{id} | заменить целиком (присылайте все поля) | 200, 404 |
| DELETE /api/admin/partners/{id} | удалить | 204, 404 |

Тело POST и PUT: `{ "name": "…", "logo_url": "/uploads/…", "website_url": "https://…", "is_active": true, "sort_order": 0 }`.

| Поле | Обязательное | Проверка |
|---|---|---|
| name | да | 1-100 символов |
| logo_url | да | путь, полученный от `/api/admin/uploads`, до 500 символов |
| website_url | нет | `http://` или `https://` адрес до 500 символов; `null` или `""` значит «без ссылки»; иначе `invalid_format` |
| is_active | нет | по умолчанию `true` |
| sort_order | нет | целое от -1 000 000 до 1 000 000, по умолчанию 0; иначе `out_of_range` |

Скрыть или показать партнёра: тот же PUT с другим `is_active`. Файл логотипа удаляется при удалении партнёра или замене `logo_url`, если на него больше не ссылается ни партнёр, ни товар.

## 10. Контент сайта

Один документ на весь сайт. `content` это объект по языкам `ru`, `kk`, `en`, `zh`; внутри языка разделы `hero`, `categories`, `about`, `benefits`, `projects`, `partners`, `contacts`, `seo`. Точные ключи внутри разделов определяет Frontend (`frontend/src/siteContent.ts`), сервер хранит их как есть. Пути к загруженным картинкам это `image_url` из `/api/admin/uploads`.

```
{ "content": { "ru": { "hero": { … }, "seo": { "title": "…", "description": "…" } },
               "en": { … } },
  "published_at": "2026-11-23T10:00:00Z" }
```

### GET /api/content

Публичный. Отдаёт все языки сразу (параметр `?lang=` не используется): если на нужном языке нет текста, русский вместо него подставляет Frontend. До первой публикации: `{ "content": {}, "published_at": null }`.

### GET /api/admin/content

То же самое, с токеном.

### PUT /api/admin/content

Тело: `{ "content": { … } }`. Заменяет документ целиком, ставит `published_at` и возвращает `{ content, published_at }`. Черновики хранит панель у себя, на сервер уходит только публикация.

Проверки (ошибки 400, ключ с точками): `content` обязателен (`required`) и должен быть объектом (`invalid_format`); языки только `ru`, `kk`, `en`, `zh` (`content.de: invalid_format`); внутри языка только перечисленные выше разделы (`content.ru.footer: invalid_format`); в `seo` строки `title` до 200 и `description` до 500 символов (`content.ru.seo.title: too_long`). Размер тела запроса не больше 1 МБ.

## 11. Профиль администратора

Админ определяется по токену.

```
{ "first_name": "Мирас", "last_name": "…", "email": "admin@forma.kz", "phone": "+7 701 123 45 67",
  "avatar_url": "/uploads/9b1c….png", "time_zone": "Asia/Almaty",
  "notifications": { "orders": true, "catalog": false, "weekly": false },
  "two_factor_enabled": false }
```

### GET /api/admin/profile и PUT /api/admin/profile

PUT заменяет профиль целиком (присылайте все поля, кроме `two_factor_enabled`, он только для чтения) и возвращает обновлённый профиль.

| Поле | Обязательное | Проверка |
|---|---|---|
| first_name, last_name | нет | до 50 символов |
| email | да | корректный адрес до 254 символов, хранится в нижнем регистре; занятый другим админом даёт `email: already_exists` |
| phone | нет | `+` и 10-15 цифр, пробелы, дефисы и скобки допустимы; пустая строка значит «не указан» |
| avatar_url | нет | путь от `/api/admin/uploads` или пустая строка, до 500 символов; при замене старый файл удаляется |
| time_zone | да | название из базы часовых поясов (`Asia/Almaty`, `UTC`); неизвестное даёт `invalid_format` |
| notifications | да | объект `{ orders, catalog, weekly }` из флагов true/false |

Флаги `notifications` пока только сохраняются: сервер по ним ничего не отправляет. Единственное уведомление сейчас это сообщение о новой заявке в общий Telegram-чат (раздел 7 ТЗ), оно не зависит от профиля.

Смена `email` не создаёт второго админа: при перезапуске сервер создаёт администратора из `ADMIN_EMAIL` и `ADMIN_PASSWORD` только в пустой таблице.

### PUT /api/admin/profile/password

Тело: `{ "current_password": "…", "new_password": "…" }`. Ответ 204. Проверки: `new_password` 8-72 байта (`too_short`, `too_long`). Неверный текущий пароль это **400** `current_password: invalid_password`, а не 401 (401 значит «войди заново» и разлогинил бы панель). После успеха отзываются **все** сеансы, включая текущий: панель отправляет на повторный вход. Лимит 5 запросов в минуту.

### GET /api/admin/profile/sessions

Действующие сеансы, самые свежие первыми:

```
[ { "id": "…", "device": "Chrome, macOS", "last_seen_at": "2026-11-23T10:00:00Z", "current": true } ]
```

`device` определяется по заголовку User-Agent (`Chrome, macOS`, `Safari, iOS`, `Неизвестное устройство`). `last_seen_at` обновляется не чаще раза в минуту.

### DELETE /api/admin/profile/sessions/others

Отзывает все сеансы, кроме текущего. Ответ 204. Токены отозванных сеансов сразу получают 401.

### Двухфакторная защита

В `two_factor_enabled` всегда `false`: настройка, подтверждение кодом и отключение пока не реализованы, формат согласуем отдельно.
