# Makefile Guide

Этот Makefile упрощает работу с Encore backend и Next.js frontend.

## Быстрый старт

```bash
# Показать все доступные команды
make help

# Запустить backend и frontend одновременно
make dev
```

## 📦 Команды разработки

### Backend

```bash
# Запустить Encore backend
make run
# Доступен на http://localhost:4000
# Dashboard на http://localhost:9400
```

### Frontend

```bash
# Запустить Next.js в dev режиме
make frontend-dev
# Доступен на http://localhost:3000

# Собрать production build
make frontend-build
```

### Полный dev режим

```bash
# Запустить backend и frontend одновременно
make dev
# Backend: http://localhost:4000
# Frontend: http://localhost:3000
# Dashboard: http://localhost:9400
```

## 🗄️ Управление базами данных

### Сброс всех баз данных

```bash
# Сбросить все базы данных (auth, shops, media, products)
make db-reset-all
```

Эта команда:
1. Удаляет все данные
2. Пересоздает схему
3. Применяет все миграции

### Сброс отдельных баз данных

```bash
# Сбросить только auth базу
make db-reset-auth

# Сбросить только shops базу
make db-reset-shops

# Сбросить только media базу
make db-reset-media

# Сбросить только products базу
make db-reset-products
```

### Подключение к базе данных

```bash
# Открыть psql shell для конкретной базы
make db-shell DB=auth
make db-shell DB=shops
make db-shell DB=media
make db-shell DB=products

# Пример использования
make db-shell DB=auth
# auth=> SELECT * FROM "user";
# auth=> \dt  -- показать все таблицы
# auth=> \q   -- выход
```

## 🔧 Генерация клиента

```bash
# Сгенерировать TypeScript клиент из Encore API
make gen-client
# Создаст/обновит frontend/lib/client.ts
```

**Когда запускать:**
- После изменения Go API эндпоинтов
- После добавления новых сервисов
- После изменения типов request/response

## 📋 Типичные сценарии

### Начало работы над проектом

```bash
# 1. Сбросить все базы данных (чистый старт)
make db-reset-all

# 2. Запустить dev окружение
make dev
```

### После изменения Go backend

```bash
# 1. Сгенерировать новый клиент
make gen-client

# 2. Перезапустить backend (Ctrl+C и затем)
make run
```

### Проблемы с базой данных

```bash
# 1. Сбросить проблемную базу
make db-reset-auth  # или другую

# 2. Перезапустить Encore
make run
```

### Проверка данных в базе

```bash
# Открыть psql для нужной базы
make db-shell DB=auth

# В psql:
# \dt              - список таблиц
# \d "user"        - структура таблицы user
# SELECT * FROM "user";  - все пользователи
# \q               - выход
```

## 🚨 Важные замечания

### Сброс баз данных

⚠️ **ВНИМАНИЕ**: `make db-reset-all` удаляет **ВСЕ** данные из всех баз!

Используйте это только для:
- Локальной разработки
- Тестирования
- Исправления проблем с миграциями

**НЕ запускайте** на production!

### Порядок запуска

1. **Сначала backend** (`make run`)
2. **Потом frontend** (`make frontend-dev`)

Или используйте `make dev` для одновременного запуска.

### После db-reset

После `make db-reset-*` **обязательно перезапустите** Encore:

```bash
# Остановите encore run (Ctrl+C)
make run
```

## 🔍 Отладка

### Проверить статус баз данных

```bash
# Получить connection string
encore db conn-uri auth --env local
encore db conn-uri shops --env local
```

### Проверить таблицы

```bash
make db-shell DB=auth
# auth=> \dt
```

### Логи Encore

```bash
# Encore показывает логи в терминале где запущен make run
# Смотрите на ошибки миграций и подключения к БД
```

## 📚 Дополнительные команды Encore

```bash
# Создать новую миграцию
encore db migrate create <service> <name>

# Пример
encore db migrate create auth add_user_role

# Показать статус миграций
encore db migrate status

# Применить миграции вручную
encore db migrate up
```

## 🎯 Примеры использования

### Полный цикл разработки

```bash
# 1. Чистый старт
make db-reset-all

# 2. Запуск dev окружения
make dev

# 3. Работаете над кодом...

# 4. Изменили Go API
make gen-client

# 5. Проверяете данные
make db-shell DB=auth
```

### Исправление проблем с БД

```bash
# 1. Сбросить проблемную базу
make db-reset-auth

# 2. Перезапустить Encore (Ctrl+C в терминале с make run)
make run

# 3. Проверить что таблицы созданы
make db-shell DB=auth
# auth=> \dt
```

### Подготовка к коммиту

```bash
# 1. Собрать frontend
make frontend-build

# 2. Убедиться что всё работает
make dev

# 3. Проверить что клиент актуален
make gen-client
```

## 💡 Советы

1. **Используйте `make help`** чтобы увидеть все команды
2. **`make dev`** - самый простой способ начать работу
3. **После изменений в Go** всегда запускайте `make gen-client`
4. **Проблемы с БД?** Попробуйте `make db-reset-all`
5. **Смотрите логи** в терминале где запущен `make run`
