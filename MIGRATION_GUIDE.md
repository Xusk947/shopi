# Encore Client + next-intl Migration Guide

## Что было изменено

### 1. ❌ Старый подход (Manual Fetch)

```typescript
// Ручные fetch вызовы с управлением авторизацией
const resp = await fetch("/api/shops", {
  headers: {
    "Authorization": `Bearer ${session?.session.token}`
  }
})
const data = await resp.json()
```

**Проблемы:**
- ❌ Нет type-safety между backend и frontend
- ❌ Ручное управление заголовками авторизации
- ❌ Ручная обработка ошибок
- ❌ Дублирование кода
- ❌ Легко допустить ошибки в URL и типах

### 2. ✅ Новый подход (Encore Generated Client)

```typescript
// Типизированный Encore client
const encoreClient = new Client(Local, {
  auth: () => session?.session.token || ""
})

// Вызов API с полной type-safety
const data = await encoreClient.shops.ListUserShops()
```

**Преимущества:**
- ✅ Полная type-safety (TypeScript знает все типы из Go backend)
- ✅ Автоматическое управление авторизацией
- ✅ Автоматическая генерация клиента из Go кода
- ✅ Меньше кода, меньше ошибок
- ✅ IntelliSense и автодополнение в IDE

## Как работает Encore Client

### Генерация клиента

```bash
# В frontend/package.json добавлен скрипт:
pnpm run gen
```

Эта команда:
1. Анализирует ваш Go backend код
2. Находит все `//encore:api` эндпоинты
3. Генерирует типизированный TypeScript клиент в `lib/client.ts`
4. Создает типы для всех request/response структур

### Использование клиента

```typescript
import Client, { Local } from "@/lib/client"
import type { shops } from "@/lib/client"

// Создание клиента с авторизацией
const encoreClient = new Client(Local, {
  auth: () => session?.session.token || ""
})

// Типизированные вызовы
const shops = await encoreClient.shops.ListUserShops()
await encoreClient.shops.CreateShop({ name, description, slug, logo_url })
await encoreClient.shops.UpdateShop(shopID, { name, description, ... })
await encoreClient.shops.DeleteShop(shopID)
```

## next-intl интеграция

### Структура переводов

```
messages/
  ├── en.json  # Английские переводы
  └── ru.json  # Русские переводы
```

### Использование в компонентах

```typescript
import { useTranslations } from "next-intl"

export default function DashboardPage() {
  const t = useTranslations('Dashboard')
  
  return (
    <h1>{t('title')}</h1>
    <p>{t('description')}</p>
    <Button>{t('createShop')}</Button>
  )
}
```

### Вложенные переводы

```json
{
  "Dashboard": {
    "createDialog": {
      "title": "Create New Shop",
      "nameLabel": "Shop Name"
    }
  }
}
```

```typescript
<DialogTitle>{t('createDialog.title')}</DialogTitle>
<Label>{t('createDialog.nameLabel')}</Label>
```

## Синхронизация типов

Когда вы изменяете Go backend:

```go
// shops/shops.go
type CreateShopParams struct {
    Name        string  `json:"name"`
    NewField    string  `json:"new_field"` // Добавили новое поле
}
```

Просто запустите:

```bash
cd frontend
pnpm run gen
```

TypeScript автоматически получит новые типы:

```typescript
// Теперь TypeScript знает о new_field
await encoreClient.shops.CreateShop({
  name: "Shop",
  new_field: "value" // ✅ Автодополнение работает!
})
```

## Environments

Encore client поддерживает разные окружения:

```typescript
import Client, { Local, Environment, PreviewEnv } from "@/lib/client"

// Локальная разработка
const client = new Client(Local) // http://localhost:4000

// Production
const client = new Client(Environment("prod"))

// Preview environment
const client = new Client(PreviewEnv(123)) // PR #123
```

## Миграция других страниц

Для миграции других страниц:

1. Импортируйте Encore client и типы
2. Замените fetch вызовы на client методы
3. Добавьте переводы в `messages/*.json`
4. Используйте `useTranslations` для i18n

### Пример миграции

**До:**
```typescript
const resp = await fetch("/api/products", {
  method: "POST",
  headers: {
    "Content-Type": "application/json",
    "Authorization": `Bearer ${token}`
  },
  body: JSON.stringify({ title, description })
})
```

**После:**
```typescript
const product = await encoreClient.products.CreateProduct({
  shop_id: shopId,
  title,
  description,
  slug: "",
  vendor: "",
  product_type: "",
  tags: [],
  image_ids: []
})
```

## Рекомендации

1. **Всегда регенерируйте клиент** после изменений в Go backend
2. **Используйте типы из client.ts** вместо дублирования интерфейсов
3. **Добавляйте переводы сразу** для всех новых строк UI
4. **Используйте namespace в переводах** (Dashboard, Products, etc.)

## Полезные команды

```bash
# Генерация Encore client
cd frontend && pnpm run gen

# Запуск Encore backend
encore run

# Запуск Next.js frontend
cd frontend && pnpm dev

# Просмотр Encore dashboard
# Откройте http://localhost:9400 когда encore run запущен
```

## Документация

- [Encore + Next.js](https://encore.dev/templates/nextjs)
- [Encore Client Generation](https://encore.dev/docs/develop/client-generation)
- [next-intl Documentation](https://next-intl.dev/docs/getting-started/app-router)
- [Encore Go Documentation](https://encore.dev/docs/go)
