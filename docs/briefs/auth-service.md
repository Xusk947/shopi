# Бриф: микросервис Auth

Микросервис **auth** в Shopi отвечает за идентификацию и сессии пользователей: регистрация и вход по email/паролю, OAuth через Google, валидация токена для защищённых API и для raw-эндпоинтов (WebSocket, internal stream).

---

## Назначение

- **Регистрация и логин** по email и паролю (bcrypt).
- **Google OAuth:** выдача URL для входа, обработка callback (code → токен Google → создание/привязка пользователя → сессия).
- **Сессии:** создание сессии при успешной аутентификации (токен, срок жизни 24 часа), выход (удаление сессии).
- **Encore Auth:** AuthHandler по токену возвращает UID и AuthData (User + Token) для эндпоинтов с `//encore:api auth`.
- **Внутренние вызовы:** ValidateToken и GetUserByID -  для других сервисов (chatbot, ai), которые получают токен из cookie/header и должны подставить auth context в raw-запросы.

---

## Структура пакета (auth/)

| Файл | Назначение |
|------|------------|
| **service.go** | Определение `//encore:service`, подключение БД `auth` (migrations), типы: User, Session, Account, Verification. |
| **auth.go** | Регистрация, логин, createSession, GetUser, GoogleLogin/GoogleCallback, AuthHandler, ValidateToken, GetUserByID, Me, Logout. |
| **internal/google.go** | OAuth2 config (Google), GetGoogleUser (userinfo API). RedirectURL захардкожен под localhost:4000; в проде нужен конфигурируемый URL. |
| **auth_test.go** | Тесты сервиса. |
| **migrations/** | SQL-миграции: таблицы user, session, account, verification (схема в стиле Better Auth). |

---

## Зависимости

- **Encore:** сервис с БД `auth`, секреты GoogleClientID, GoogleClientSecret.
- **Внешние:** Google OAuth2 (userinfo.email, userinfo.profile), bcrypt для хеширования паролей.
- **Вызывают auth:** chatbot (ValidateToken при WebSocket), ai (ValidateToken + GetUserByID при POST /internal/chat/stream для подстановки auth в context инструментов).

---

## API (эндпоинты)

| Метод и путь | Доступ | Описание |
|--------------|--------|----------|
| POST `/auth/register` | public | Регистрация: email + password → хеш пароля, создание user и account (providerId=credential), сессия → token, user. |
| POST `/auth/login` | public | Вход: email + password → проверка по user+account (credential), bcrypt.Compare → сессия → token, user. |
| GET `/auth/google/login` | public | Возвращает auth_url для редиректа на Google OAuth (state в URL). |
| GET `/auth/google/callback` | public | Callback: code (+ state) → exchange token → GetGoogleUser; создание user/account при первом входе или привязка account (providerId=google), сессия → token, user. |
| GET `/auth/me` | auth | Текущий пользователь из auth.Data() (AuthData.User). |
| POST `/auth/logout` | auth | Удаление сессии по токену из AuthData. |
| -  | private | **ValidateToken**(token) → user_id или ошибка. Используется chatbot’ом и ai. |
| -  | private | **GetUserByID**(user_id) → User. Используется ai для построения auth context. |

Токен передаётся в запросах: cookie `encore_token` или заголовок `Authorization: Bearer <token>`.

---

## Модели и БД

- **user:** id, name, email (unique), emailVerified, image, createdAt, updatedAt.
- **session:** id, userId (FK → user), token (unique), expiresAt (24h при создании), ipAddress, userAgent, createdAt, updatedAt.
- **account:** id, userId (FK → user), accountId, providerId (credential | google), password (для credential), accessToken/refreshToken и др. -  для OAuth.
- **verification:** id, identifier, value, expiresAt, createdAt, updatedAt (схема под верификацию email и т.п.; в текущем коде не используется в описанных эндпоинтах).

Пароль хранится только для providerId=credential (bcrypt). Для Google пароль не пишется, accountId = Google user id.

---

## Потоки

1. **Email/пароль:** Register/Login → createSession (insert session, GetUser) → AuthResponse{token, user}. Клиент сохраняет token и передаёт в последующих запросах.
2. **Google:** клиент редиректит на auth_url (GET /auth/google/login) → пользователь логинится в Google → редирект на /auth/google/callback?code=... → exchange + GetGoogleUser → по email ищем user; если нет -  создаём user + account (google), если есть -  добавляем account с ON CONFLICT DO NOTHING → createSession → AuthResponse.
3. **Защищённый API:** запрос с cookie/header token → Encore вызывает AuthHandler → выборка session по token, проверка expiresAt, GetUser → auth.UID(userID), AuthData{User, Token}. Эндпоинты с `auth` получают auth.Data().
4. **Raw (WebSocket / internal stream):** chatbot/ai читают token из запроса, вызывают auth.ValidateToken → user_id, при необходимости auth.GetUserByID → подставляют encauth.WithContext(..., AuthData) для вызовов инструментов с проверкой прав.

---

## Секреты

- **GoogleClientID**, **GoogleClientSecret** -  Encore secrets (или env GOOGLE_CLIENT_ID, GOOGLE_CLIENT_SECRET для конфига инфраструктуры).

---

## Замечания

- RedirectURL в internal/google.go зафиксирован как `http://localhost:4000/auth/google/callback`. Для продакшена нужен настраиваемый base URL (например через env или конфиг).
- RefreshToken в AuthResponse не возвращается (пустая строка); продление сессии можно реализовать отдельно (например, продлевать expiresAt при активности или выдавать новый token).
- AuthHandler и ValidateToken дублируют логику проверки session; оба используются: первый -  для Encore auth, второй -  для сервис-к-сервис проверки токена в raw-хендлерах.

---

## Кратко

Микросервис **auth** -  единая точка аутентификации: email/пароль и Google OAuth, сессии в PostgreSQL, Encore AuthHandler для защищённых API и private-методы ValidateToken/GetUserByID для подстановки пользователя в raw-эндпоинтах (чат, AI stream).
