# Бриф: микросервис Products

Микросервис **products** в Shopi отвечает за каталог товаров магазина: CRUD товаров, опций (например Size, Color) с значениями, вариантов (вариант = комбинация option values + цена, SKU, остаток). Медиа привязываются по media_id (ссылка на сервис media). После создания и обновления товара публикуется событие ProductUpdated для RAG-индексации в ai. Публичные эндпоинты -  листинг и получение одного товара по shop_id для витрины (только status=active).

---

## Назначение

- **Товары (products):** создание (CreateProduct -  draft по умолчанию или active), получение по ID (auth), обновление (title, description, slug, status, vendor, product_type, tags, image_ids), удаление, список по shop_id с фильтром status и пагинацией (auth). Уникальный slug в рамках магазина (ensureUniqueProductSlug: при коллизии добавляется суффикс -uuid8). Статусы: draft, active, archived; только active отдаются на витрину.
- **Опции (product_options, product_option_values):** у товара -  опции с именем (Size, Color) и позицией; у каждой опции -  значения (S, M, L или Red, Blue) с position и опционально image_ids (свотчи). CRUD опций: CreateOption (productID, name, position, values[]), UpdateOption (name, position, values -  при обновлении values удаляются значения, не попавшие в список; удаление value может быть заблокировано, если вариант ссылается на него), DeleteOption.
- **Варианты (product_variants, variant_option_values, variant_media):** вариант привязан к товару и к набору option_value_id (одна комбинация, например Size:M + Color:Red); поля price, sku, barcode, inventory_quantity, weight, requires_shipping, is_taxable, position, image_ids. CRUD вариантов: CreateVariant (productID, option_value_ids, image_ids, …), UpdateVariant, DeleteVariant.
- **Медиа:** product_media (product_id, media_id, position) -  картинки товара; variant_media -  картинки варианта; option_value_media -  картинки значения опции (свотчи). ID медиа -  из сервиса media; products не валидирует существование файлов, только хранит ссылки.
- **Витрина (public):** ListShopProducts(shopID) -  активные товары с options и variants (лимит 50); GetShopProduct(shopID, productID) -  один активный товар с options, variants, image_ids. Специальный productID "no-product" (MockProductID): если в магазине нет товаров, возвращается mock-товар (Sample product, опция Size S/M/L, три варианта с ценами) для превью темы в редакторе.
- **События:** после успешного CreateProduct и UpdateProduct публикуется events.ProductUpdatedTopic (ProductID, ShopID, Title, Description, Tags, Vendor, ProductType) -  подписчик ai строит snippet, эмбедит и индексирует в product_chunks.

---

## Структура пакета (products/)

| Файл | Назначение |
|------|------------|
| **service.go** | Определение сервиса, БД `products`, initService. |
| **types.go** | ProductStatus (draft, active, archived), Product, ProductOption, ProductOptionValue, ProductVariant; поля JSON. |
| **products.go** | CreateProduct, GetProduct, UpdateProduct, DeleteProduct, ListProducts, ListShopProducts, GetShopProduct; listProductsInternal (общая выборка + product_media батчем); ensureUniqueProductSlug; mockProductForShop, mockVariant; productUpdatedEvent, публикация ProductUpdatedTopic; getProductByID. |
| **options.go** | CreateOption (productID, name, position, values с value и image_ids), UpdateOption (optionID, name, position, values -  upsert по value, удаление лишних значений), DeleteOption; getProductOptions, getOptionValues, getOptionValueImageIDs. |
| **variants.go** | CreateVariant (productID, option_value_ids, image_ids, price, sku, …), UpdateVariant, DeleteVariant; getVariantByID, getProductVariants, getVariantOptionValues, getVariantImageIDs. |
| **media_refs.go** | getProductImageIDs, getVariantImageIDs, getOptionValueImageIDs -  выборка media_id из product_media, variant_media, option_value_media по position. |
| **products_test.go** | Тесты. |
| **migrations/** | products, product_options, product_option_values, product_variants, variant_option_values, product_media, variant_media, option_value_media. |

---

## Зависимости

- **Encore:** сервис с БД `products`.
- **События:** encore.app/events -  ProductUpdatedTopic.Publish после CreateProduct и UpdateProduct.
- **Внешние вызовы:** products не вызывает другие сервисы; media_id хранятся как ссылки; разрешение URL и загрузка -  на стороне frontend и sdui-mdx (media.GetImageURL, GetImageBytes). Владелец магазина не проверяется внутри products -  все auth-эндпоинты требуют только аутентификации; привязка к shop_id и проверка прав владения магазином остаётся за вызывающим (frontend/ai).

---

## API (эндпоинты)

| Метод и путь | Доступ | Описание |
|--------------|--------|----------|
| POST `/products` | auth | Создание товара: shop_id, title, description, slug (опционально, иначе из title), vendor, product_type, tags, image_ids, status (draft/active). Slug уникален в рамках shop_id; после вставки -  ProductUpdatedTopic.Publish. |
| GET `/products/:productID` | auth | Товар по ID с options, variants, image_ids. |
| PUT `/products/:productID` | auth | Обновление title, description, slug, status, vendor, product_type, tags, image_ids (полная замена списка). При status=active и отсутствии published_at выставляется published_at. После коммита -  ProductUpdatedTopic.Publish. |
| DELETE `/products/:productID` | auth | Удаление товара (каскадно удаляются options, option values, variants, media-связи). |
| GET `/products` | auth | Список товаров: query shop_id, status (draft/active/archived), limit, offset. Ответ: products[], total. Для каждого товара подгружаются image_ids (product_media). |
| GET `/shops/:shopID/products` | public | Активные товары магазина (status=active), limit 50; для каждого -  options и variants. Для витрины и листинга. |
| GET `/shops/:shopID/products/:productID` | public | Один активный товар по shop_id и product_id; проверка shop_id и status=active; options, variants, image_ids. Если productID = "no-product" и в магазине нет товаров -  возвращается mock-товар для превью темы. |
| POST `/products/:productID/options` | auth | Создание опции: name, position, values[] (value, image_ids). |
| PUT `/options/:optionID` | auth | Обновление опции: name, position, values (полная замена; удаление значений, не входящих в список; при использовании в вариантах удаление value может вернуть FailedPrecondition). |
| DELETE `/options/:optionID` | auth | Удаление опции и её значений (каскад). |
| POST `/products/:productID/variants` | auth | Создание варианта: title, option_value_ids, image_ids, price, sku, barcode, inventory_quantity, weight, weight_unit, requires_shipping, is_taxable, position. |
| PUT `/variants/:variantID` | auth | Обновление варианта: все поля опционально, в т.ч. option_value_ids, image_ids (полная замена связей). |
| DELETE `/variants/:variantID` | auth | Удаление варианта. |

---

## Модели и БД

- **products:** id (UUID v7), shop_id, title, description, slug, status (enum draft/active/archived), vendor, product_type, tags (TEXT[]), created_at, updated_at, published_at; UNIQUE(shop_id, slug).
- **product_options:** id, product_id (FK → products CASCADE), name, position; UNIQUE(product_id, name).
- **product_option_values:** id, option_id (FK → product_options CASCADE), value, position; UNIQUE(option_id, value).
- **product_variants:** id, product_id (FK → products CASCADE), title, sku, barcode, price, compare_at_price, cost_per_item, inventory_quantity, weight, weight_unit, requires_shipping, is_taxable, position, created_at, updated_at.
- **variant_option_values:** (variant_id, option_value_id) PK; связь вариант ↔ значения опций.
- **product_media:** id, product_id, media_id, position -  порядок картинок товара.
- **variant_media:** (variant_id, media_id) + position -  картинки варианта.
- **option_value_media:** (option_value_id, media_id) + position -  картинки значения опции (свотчи).

В ответах API Product содержит Options (с вложенными Values и ImageIDs) и Variants (с OptionValues и ImageIDs); ImageIDs на уровне Product -  из product_media.

---

## События Pub/Sub

- **ProductUpdated:** ProductID, ShopID, Title, Description, Tags, Vendor, ProductType. Публикуется из products после CreateProduct и UpdateProduct. Подписчик ai: buildProductSnippet (title + description + tags + vendor + product_type), EmbedTexts, IndexProductChunk. Удаление товара событием не сопровождается (индексация остаётся до явной очистки или переиндексации по другим правилам).

---

## Потоки

1. **Создание товара:** CreateProduct → генерация id (uuid v7), slug из title или params, ensureUniqueProductSlug → вставка products + product_media → ProductUpdatedTopic.Publish. Далее пользователь может добавить опции (CreateOption), затем варианты (CreateVariant с option_value_ids).
2. **Редактирование:** UpdateProduct обновляет основные поля и при params.ImageIDs != nil заменяет все записи product_media. UpdateOption при params.Values пересобирает option values (совпадение по value -  обновление position/media; новые -  вставка; отсутствующие -  удаление, если не используются в вариантах). UpdateVariant обновляет поля варианта и при указании option_value_ids/image_ids полностью перезаписывает связи.
3. **Витрина:** sdui-mdx вызывает ListShopProducts(shopID) для каталога и GetShopProduct(shopID, productID) для страницы товара; frontend или sdui-mdx запрашивает media.GetImageURL для image_ids и подставляет URL в карточки и галерею. Для магазина без товаров при открытии страницы продукта с id "no-product" возвращается mock-товар.
4. **RAG:** ai по событию ProductUpdated получает payload, собирает текст из полей, эмбедит и пишет в product_chunks; при RAG-поиске по магазину возвращаются релевантные чанки товаров.

---

## Замечания

- Проверка владения магазином (shop_id принадлежит текущему пользователю) в products не выполняется -  её реализует вызывающая сторона (дашборд обычно запрашивает только свои магазины из shops.ListUserShops).
- Slug генерируется через github.com/gosimple/slug; при коллизии добавляется короткий UUID для уникальности в рамках shop_id.
- Mock-товар (MockProductID = "no-product") возвращается только для GET /shops/:shopID/products/no-product при нулевом количестве активных товаров в магазине; для листинга пустой массив возвращается без подмены.
- Удаление option value при UpdateOption может вернуть FailedPrecondition, если вариант ссылается на это значение (variant_option_values).

---

## Кратко

Микросервис **products** -  CRUD товаров, опций (с значениями и медиа) и вариантов (связь с option values, цена, остаток, медиа). Уникальный slug в рамках магазина; статусы draft/active/archived; публичные эндпоинты для витрины (ListShopProducts, GetShopProduct только active); mock-товар для превью при отсутствии товаров. Публикация ProductUpdated для RAG в ai. Медиа -  ссылки по media_id на сервис media; владение магазином не проверяется внутри сервиса.
