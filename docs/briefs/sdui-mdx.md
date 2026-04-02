# Бриф: приложение sdui-mdx (витрина магазинов)

**sdui-mdx** -  отдельное Next.js-приложение, которое рендерит публичную витрину магазинов на основе MDX-тем. Темы (страницы и компоненты) и данные (магазин, товары) загружаются с Encore API; маршрутизация по пути определяет, какую MDX-страницу показать и какие данные подставить в scope.

---

## Назначение

- **Витрина по URL:** пользователь открывает `/{shop_id}/{locale}/` или `/{shop_id}/{locale}/products/:id` и т.д.; приложение по shop_id запрашивает тему магазина (GetShopThemeFull), по пути находит страницу (route + frontmatter data), подгружает данные (shop, products, product) и рендерит MDX с общими и кастомными компонентами.
- **Тема из бэкенда:** страницы и компоненты темы хранятся в БД (сервис shops); sdui-mdx не использует локальные MDX-файлы контента -  только API GetShopThemeFull. Frontmatter в mdx_body задаёт route и data (shop, products, product).
- **Визуал магазина:** layout по shop_id запрашивает GetTheme(shopId) и инжектирует CSS-переменные (цвета, шрифты, radius) и ссылки на Google Fonts, чтобы все компоненты (shadcn, Tailwind) использовали бренд магазина.
- **Режим редактора темы:** при `?theme_editor=1` (и опционально `?_t=timestamp` для сброса кэша) подключаются EditorBridge (подсветка блоков, клик → postMessage в iframe) и ThemePreviewMounted (postMessage theme-render-ok родителю). Компоненты и страницы оборачиваются в data-theme-editor-key для связи с дашбордом.

---

## Структура приложения

| Путь / модуль | Назначение |
|---------------|------------|
| **app/page.tsx** | Корневая страница (пустая заглушка). |
| **app/layout.tsx** | Корневой layout. |
| **app/[shop_id]/[locale]/layout.tsx** | Layout витрины: проверка locale (en/ru), noStore(); GetTheme(shopId) → buildThemeCss, buildFontLinks; инжект &lt;style&gt; и &lt;link&gt; шрифтов. generateMetadata -  title/description из GetShop(shopId). |
| **app/[shop_id]/[locale]/[[...pages]]/page.tsx** | Основная страница витрины: path из segments, getPageForPath(shop_id, path) → pageConfig (filename, data, params); getTranslations(shop_id, locale); сбор scope (shopId, locale, t, shop/products/product по dataKeys); getMdxBody(shop_id, filename); buildMdxComponents(scope, shop_id, isEditorMode, path); MDXRemote(source, components, scope). При theme_editor=1 -  EditorBridge и ThemePreviewMounted. revalidate 60; при _t -  noStore(). |
| **app/[shop_id]/[locale]/[[...pages]]/mdx-components.tsx** | buildMdxComponents: загрузка тел компонентов и ключей из темы (getMdxComponentBodies, getMdxComponentKeys); компиляция каждого фрагмента через compileMDX с общим scope и вложенными компонентами; обёртка ShopLayout с ThemeEditorPageProvider в editor mode; экспорт всех компонентов (Button, Card, product-*, cart, ThemeEditorSection и т.д.). |
| **app/.../error.tsx** | Error boundary. |
| **lib/mdx-pages.ts** | Реестр страниц из темы: loadThemeForShop(shopId) → GetShopThemeFull; parseFrontmatter(mdx_body) → route, data; getPageForPath(shopId, path) -  точное и паттерн-совпадение (/:id); getMdxBody(shopId, filename); getMdxComponentBodies, getMdxComponentKeys. CONTENT_DIR не используется -  контент только из API. |
| **lib/shop-api.ts** | Клиент Encore (client.ts): getShop, listProducts, getProduct; enrichProductsWithImageUrls (GetImageURL для листинга и вариантов); getShopCached, listProductsWithImagesCached, getProductCached (unstable_cache, revalidate 60); resolveProductScope (выбор варианта, картинки, productBaseUrl, mock images для no-product). |
| **lib/client.ts** | Сгенерированный Encore TypeScript client (shops, products, media, storefront, auth, ai). |
| **lib/translations.ts** | getTranslations(shopId, locale): сначала API GET /shops/:id/translations/:locale, при пустом -  YAML из content/mdx/locales (fallback). Возврат { t }. |
| **lib/cart-store.ts** | Клиентское состояние корзины (если используется в компонентах). |
| **lib/mdx-safelist.ts** | Список Tailwind-классов из MDX-шаблонов для safelist (контент в БД не сканируется сборкой). |
| **components/** | UI (button, card), product (gallery, variant-selector, option-selector, add-to-cart), product-card-context, cart-page, shop-layout, client-boundary, theme-editor-section, editor-bridge, theme-preview-mounted. |
| **middleware.ts** | Редирект /{shop_id} → /{shop_id}/en (один сегмент без locale). |
| **mdx-components.tsx** (корень) | Общие MDX-компоненты, если используются вне [[...pages]]. |

---

## Зависимости

- **Backend:** Encore API (ENCORE_API_URL, по умолчанию localhost:4000). Вызовы: shops.GetShop, shops.GetTheme, shops.GetShopThemeFull, shops.GetShopTranslations (GET по URL), products.ListShopProducts, products.GetShopProduct, media.GetImageURL.
- **Стек:** Next.js 16 (App Router), next-mdx-remote (RSC: MDXRemote, compileMDX), React 19, Tailwind v4, shadcn/ui, yaml (fallback локалей), Encore gen client.

---

## Маршрутизация и данные

- **URL:** `/{shop_id}/{locale}` или `/{shop_id}/{locale}/products/:id` и т.д. path = segments без shop_id и locale (например `/` или `/products/abc-123`).
- **Страницы темы:** из GetShopThemeFull(shopId).pages; у каждой страницы -  route (например `/`, `/products/:id`) и mdx_body с frontmatter `route:` и `data: [shop, products, product]`.
- **Сопоставление:** сначала точное совпадение path с route; затем паттерны с `:param` (более длинные первыми). Результат: filename (route), data (ключи для scope), params (например id для product).
- **Scope:** всегда shopId, locale, t, footerCopyright, cartLinkLabel, cartCountLabel, productsLinkLabel; при data shop -  getShopCached(shop_id)(); при data products -  listProductsWithImagesCached(shop_id)(); при data product -  getProductCached + resolveProductScope (variant из query, imageUrls, productBaseUrl). Данные передаются в MDXRemote options.scope и в компоненты.

---

## Компоненты MDX

- **Базовые (React):** Button, Card, Link, ClientBoundary, Section (ThemeEditorSection в editor mode).
- **Продукт:** ProductCardProvider, ProductGallery, VariantSelector, OptionList/OptionGroup/…, AddToCart и т.д.
- **Корзина:** CartProvider, CartEmpty, CartHasItems, CartItemList, CartTotal, CartBuyButton, CartLink.
- **Из темы (фрагменты):** имена по component_key (например shop/layout → ShopLayout). Тело каждого компонента -  MDX из темы, компилируется с sharedScope (t, shopId, locale) и вложенными компонентами. ShopLayout оборачивается в layout и получает shop, children, footerCopyright и т.д.
- **Режим редактора:** фрагменты и страница оборачиваются в div с data-theme-editor-key; EditorBridge подсвечивает элемент под курсором и отправляет postMessage; ThemePreviewMounted при монтировании шлёт theme-render-ok.

---

## Кэширование

- **Next:** revalidate 60 для страницы витрины; при searchParams._t -  noStore(). Layout темы -  noStore() чтобы тема обновлялась без кэша layout.
- **Данные:** getShopCached, listProductsWithImagesCached, getProductCached -  unstable_cache с revalidate 60 и ключами по shop_id/product_id.
- **Переводы:** в prod -  fetch с next: { revalidate: 30 }; в dev -  cache: 'no-store'.

---

## Потоки

1. **Открытие витрины:** пользователь заходит на /{shop_id} → middleware редирект на /{shop_id}/en → layout запрашивает GetTheme(shop_id), GetShop(shop_id) для metadata, инжектирует CSS и шрифты → page для path `/` вызывает getPageForPath(shop_id, '/'), getTranslations, getShopCached, listProductsWithImagesCached (если data включает products), getMdxBody(shop_id, '/'), buildMdxComponents → MDXRemote рендерит главную страницу темы с scope (shop, products, t, …).
2. **Страница товара:** path = /products/:id → getPageForPath возвращает data [shop, product], params { id }; getProductCached(shop_id, id), resolveProductScope (variant из query, imageUrls) → scope.product, selectedVariant, productBaseUrl; MDX рендерит шаблон продукта с ProductGallery, VariantSelector, AddToCart и т.д.
3. **Редактор темы (iframe):** дашборд открывает витрину с ?theme_editor=1&_t=…; EditorBridge и ThemePreviewMounted активны; клик по блоку → postMessage в parent; после успешного рендера ThemePreviewMounted шлёт theme-render-ok.

---

## Константы и окружение

- **LOCALES:** en, ru (layout notFound при другом locale).
- **CACHE_REVALIDATE:** 60 (shop-api).
- **LISTING_IMAGE_SIZE / IMAGE_SIZE:** 480 / 800 для GetImageURL.
- **ENCORE_API_URL:** базовый URL API (docker: http://app:8080, снаружи -  публичный URL).
- **MOCK_PRODUCT_IMAGE_PATHS:** для товара no-product без картинок (theme editor).

---

## Замечания

- Локальная папка content/mdx (и CONTENT_DIR в mdx-pages) не используется для страниц -  только loadThemeForShop → API. Fallback YAML для переводов -  content/mdx/locales.
- Порты: в docker-compose sdui-mdx на 3001; frontend на 3000. NEXT_PUBLIC_STOREFRONT_URL указывает на витрину для ссылок из дашборда.
- Генерация клиента: `encore gen client --output ./lib/client.ts --lang typescript --env local` (скрипт gen в package.json).
- Tailwind: классы из MDX в БД не попадают в сборку; lib/mdx-safelist.ts перечисляет классы из дефолтных шаблонов, файл не импортируется в рантайме -  только для сканера.

---

## Кратко

**sdui-mdx** -  Next.js-витрина магазинов: маршрут по shop_id и path, тема (страницы + компоненты MDX) и данные (shop, products, product) с Encore API, рендер через MDXRemote и кастомные компоненты (product, cart, layout), инжект темы (CSS-переменные и шрифты) из GetTheme, переводы из API или YAML. Режим theme_editor для дашборда (iframe + postMessage). Один публичный вход -  `/{shop_id}/{locale}/[[...path]]`.
