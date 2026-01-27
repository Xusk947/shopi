# Image Upload & CDN Guide

## Архитектура системы загрузки изображений

Ваша система использует **трехэтапный процесс загрузки** с автоматической обработкой и CDN доставкой.

### 🏗️ Компоненты системы

1. **Media Service (Go Backend)** - управление загрузкой и обработкой
2. **Object Storage (S3-compatible)** - хранение оригиналов и кэша
3. **CDN** - быстрая доставка изображений
4. **Frontend Components** - UI для загрузки

---

## 📤 Процесс загрузки изображения

### Шаг 1: Получение Presigned URL

```typescript
// Frontend запрашивает URL для загрузки
const uploadUrlResponse = await encoreClient.media.CreateUploadURL({
  shop_id: shopId,
  filename: file.name,
  mime_type: file.type,
  file_size: file.size
})
```

**Backend создает:**
- Presigned URL (действителен 15 минут)
- Upload Session в БД
- Storage Key: `{shopId}/{sessionId}/{filename}`

### Шаг 2: Прямая загрузка в S3

```typescript
// Frontend загружает файл напрямую в S3
await fetch(uploadUrlResponse.upload_url, {
  method: 'PUT',
  body: file,
  headers: { 'Content-Type': file.type }
})
```

**Преимущества:**
- ✅ Не нагружает backend
- ✅ Быстрая загрузка
- ✅ Масштабируемость

### Шаг 3: Завершение и обработка

```typescript
// Frontend сообщает о завершении загрузки
const completeResponse = await encoreClient.media.CompleteUpload({
  session_id: uploadUrlResponse.session_id,
  alt_text: file.name
})
```

**Backend обрабатывает:**
1. Проверяет наличие файла в S3
2. Извлекает метаданные (размеры, MIME type)
3. Создает WebP версию (если это изображение)
4. Сохраняет в БД
5. Обновляет storage usage

---

## 🖼️ CDN и доставка изображений

### Публичный CDN URL

```typescript
// Оригинальное изображение или WebP
const url = media.url // Автоматически из MediaCache bucket
```

### Трансформации изображений

```typescript
// Получить URL с трансформацией
const response = await encoreClient.media.GetImageURL(mediaId, {
  Width: 800,
  Height: 600,
  Fit: "cover" // cover, contain, fill
})
```

### Прямой CDN endpoint

```
GET /cdn/{mediaId}?w=800&h=600&fit=cover
```

**Кэширование:**
- Трансформированные версии сохраняются в `media-cache` bucket
- При повторном запросе возвращается из кэша
- Автоматическая генерация при первом запросе

---

## 💾 Структура хранилища

### Buckets

```go
// Приватный bucket для оригиналов
var MediaOriginals = objects.NewBucket("media-originals", objects.BucketConfig{
    Versioned: false,
})

// Публичный bucket для CDN
var MediaCache = objects.NewBucket("media-cache", objects.BucketConfig{
    Public: true,
})
```

### Storage Key Format

```
Оригиналы:  {shopId}/{sessionId}/{filename}
WebP:       {shopId}/{mediaId}/webp/{filename}.webp
Кэш:        {shopId}/{mediaId}/transform/{width}x{height}_{fit}.webp
```

---

## 🎨 Frontend компоненты

### ImageUpload Component

```tsx
import { ImageUpload } from "@/components/image-upload"

<ImageUpload
  shopId={shopId}
  token={session.token}
  onUploadComplete={(media) => {
    console.log('Uploaded:', media)
  }}
  maxSizeMB={20}
/>
```

**Функции:**
- Валидация типа файла (только изображения)
- Валидация размера (по умолчанию 20MB)
- Прогресс загрузки
- Обработка ошибок

### ImageGallery Component

```tsx
import { ImageGallery } from "@/components/image-upload"

<ImageGallery
  images={images}
  onRemove={(mediaId) => {
    console.log('Remove:', mediaId)
  }}
/>
```

**Функции:**
- Адаптивная сетка (2-4 колонки)
- Hover эффекты
- Кнопка удаления
- Отображение метаданных

---

## 📊 Лимиты и квоты

### По умолчанию для магазина

```go
DefaultMaxFileSize   = 20MB   // Максимальный размер файла
DefaultMaxStorage    = 2GB    // Общий лимит хранилища
```

### Проверка использования

```typescript
const usage = await encoreClient.media.GetStorageUsage(shopId)

console.log({
  used: usage.used_storage_bytes,
  max: usage.max_storage_bytes,
  percent: (usage.used_storage_bytes / usage.max_storage_bytes) * 100
})
```

### Обновление лимитов

```typescript
await encoreClient.media.UpdateStorageLimits(shopId, {
  max_file_size_bytes: 50 * 1024 * 1024,  // 50MB
  max_storage_bytes: 10 * 1024 * 1024 * 1024  // 10GB
})
```

---

## 🔄 Использование в продуктах

### Загрузка изображений для продукта

```typescript
// 1. Пользователь загружает изображение
const handleImageUpload = (media: MediaFile) => {
  setImages(prev => [...prev, media])
}

// 2. При сохранении продукта передаем ID изображений
await encoreClient.products.UpdateProduct(productId, {
  title: "Product",
  // ... другие поля
  image_ids: images.map(img => img.id)
})
```

### Загрузка изображений продукта

```typescript
// 1. Получаем продукт
const product = await encoreClient.products.GetProduct(productId)

// 2. Загружаем изображения по ID
const imagePromises = product.image_ids.map(id => 
  encoreClient.media.GetMedia(id)
)
const images = await Promise.all(imagePromises)

// 3. Отображаем
images.forEach(img => {
  console.log(img.url) // CDN URL готов к использованию
})
```

---

## 🚀 Оптимизация производительности

### Автоматическая WebP конвертация

Backend автоматически создает WebP версии для лучшего сжатия:

```go
// В processAndSaveMedia()
if isImage(mimeType) {
    webpKey := generateWebPKey(shopID, mediaID, filename)
    // Конвертация и сохранение WebP
}
```

### Ленивая загрузка трансформаций

Трансформированные версии создаются только при первом запросе:

```go
func getOrCreateTransformedImage(ctx, media, params) {
    // Проверяем кэш
    cached := checkCache(params)
    if cached != nil {
        return cached.url
    }
    
    // Создаем и кэшируем
    transformed := transform(media, params)
    saveToCache(transformed)
    return transformed.url
}
```

### Рекомендации

1. **Используйте трансформации** вместо загрузки оригиналов
2. **Указывайте размеры** для thumbnails и превью
3. **WebP автоматически** используется когда доступен
4. **CDN кэширует** все публичные изображения

---

## 🔒 Безопасность

### Presigned URLs

- Действительны только 15 минут
- Привязаны к конкретному storage key
- Не требуют авторизации для загрузки

### Проверка владения

```go
// Backend проверяет что магазин принадлежит пользователю
func (s *Service) CreateUploadURL(ctx, params) {
    userID, _ := auth.UserID()
    // Проверка прав доступа к shopID
}
```

### Публичный доступ

- `media-originals` - приватный
- `media-cache` - публичный (только для CDN)

---

## 📝 Примеры использования

### Полный цикл загрузки

```typescript
async function uploadProductImage(file: File, shopId: string, productId: string) {
  // 1. Получить presigned URL
  const { upload_url, session_id } = await encoreClient.media.CreateUploadURL({
    shop_id: shopId,
    filename: file.name,
    mime_type: file.type,
    file_size: file.size
  })
  
  // 2. Загрузить в S3
  await fetch(upload_url, {
    method: 'PUT',
    body: file,
    headers: { 'Content-Type': file.type }
  })
  
  // 3. Завершить обработку
  const { media } = await encoreClient.media.CompleteUpload({
    session_id,
    alt_text: file.name
  })
  
  // 4. Добавить к продукту
  const product = await encoreClient.products.GetProduct(productId)
  await encoreClient.products.UpdateProduct(productId, {
    ...product,
    image_ids: [...product.image_ids, media.id]
  })
  
  return media
}
```

### Отображение с трансформацией

```tsx
function ProductImage({ mediaId }: { mediaId: string }) {
  return (
    <img
      src={`/cdn/${mediaId}?w=400&h=400&fit=cover`}
      alt="Product"
      loading="lazy"
    />
  )
}
```

### Удаление изображения

```typescript
async function removeProductImage(productId: string, mediaId: string) {
  // 1. Удалить из media service
  await encoreClient.media.DeleteMedia(mediaId)
  
  // 2. Обновить продукт
  const product = await encoreClient.products.GetProduct(productId)
  await encoreClient.products.UpdateProduct(productId, {
    ...product,
    image_ids: product.image_ids.filter(id => id !== mediaId)
  })
}
```

---

## 🐛 Отладка

### Проверка upload session

```sql
SELECT * FROM upload_sessions WHERE shop_id = 'shop-id';
```

### Проверка media files

```sql
SELECT id, original_filename, file_size_bytes, storage_key 
FROM media_files 
WHERE shop_id = 'shop-id';
```

### Проверка кэша

```sql
SELECT media_id, transform_params, storage_key 
FROM media_cache 
WHERE media_id = 'media-id';
```

### Логи Encore

```bash
# Смотрите логи media service
encore run
# Ищите ошибки в upload/processing
```

---

## 🎯 Следующие шаги

1. **Настроить CDN** - подключить CloudFront/CloudFlare для production
2. **Добавить image optimization** - автоматическое изменение размера
3. **Реализовать drag & drop** - улучшить UX загрузки
4. **Добавить crop/edit** - редактирование перед загрузкой
5. **Мультизагрузка** - загрузка нескольких файлов сразу

---

## 📚 API Reference

### Media Service Endpoints

```
POST   /media/upload-url          - Создать presigned URL
POST   /media/complete-upload     - Завершить загрузку
GET    /media/files/:mediaID      - Получить метаданные
GET    /media/files/:mediaID/url  - Получить CDN URL с трансформацией
GET    /cdn/:mediaID              - Прямой CDN endpoint
DELETE /media/files/:mediaID      - Удалить изображение
GET    /media                     - Список изображений магазина
GET    /media/storage/:shopID     - Использование хранилища
PUT    /media/storage/:shopID     - Обновить лимиты
```

### TypeScript Types

```typescript
interface MediaFile {
  id: string
  shop_id: string
  original_filename: string
  mime_type: string
  file_size_bytes: number
  width?: number
  height?: number
  storage_key: string
  webp_storage_key?: string
  alt_text?: string
  created_at: string
  updated_at: string
  url?: string
}

interface CreateUploadURLResponse {
  upload_url: string
  session_id: string
  expires_at: string
}

interface CompleteUploadResponse {
  media: MediaFile
}
```
