# Бриф: приложение Frontend (дашборд Shopi)

**Frontend** -  Next.js-приложение дашборда Shopi: вход/регистрация, управление магазинами, товарами, темой и настройками; плавающий чат с AI; страница создания магазина через AI (create-shop). Все вызовы к Encore API идут через server actions (типизированный прокси `api`), кроме WebSocket чата и стрима create-shop.

---

## Назначение

- **Вход и сессии:** страница `/{locale}` -  форма входа/регистрации (AuthForm); после успешного auth -  редирект в dashboard. Сессия хранится в localStorage и в cookie `encore_token`; при загрузке приложения SessionProvider восстанавливает сессию через api.auth.Me().
- **Дашборд:** после входа -  список магазинов пользователя (ShopDataProvider); при наличии магазинов -  редирект в первый `/{locale}/dashboard/{shopId}`; иначе -  экран создания магазина вручную (диалог) или переход на create-shop. Внутри дашборда -  сайдбар (Sidebar), переключение магазинов (TeamSwitcher), навигация: Products, Theme, Settings, ссылка на витрину (View store).
- **Товары:** список товаров магазина (products/page), создание/редактирование/удаление; страница редактирования продукта (products/[productId]/edit) -  основная информация, теги, опции, варианты, медиа; автосохранение; при изменениях через чат -  подписка на событие chat-entity-updated и перезагрузка продукта.
- **Тема:** редактор темы (theme/page) -  три колонки: сайдбар (страницы + компоненты), iframe с витриной (sdui-mdx), инспектор (визуальные настройки, MDX страниц/компонентов). Данные через server actions (getThemeEditorData, getFirstProductId); обновления -  updateThemeVisual, updateThemePage, updateThemeComponent; отчёт об ошибке рендера -  reportThemeRenderError (для AI). Связь с iframe по postMessage (theme-editor-hover, theme-editor-click, theme-render-error, theme-render-ok).
- **Настройки магазина:** имя, описание; после сохранения -  событие shop-updated для обновления ShopDataProvider.
- **Плавающий чат:** кнопка «Chat» в углу; при открытии -  список чатов по shop_id (WebSocket list_chats/load_chat), ввод сообщения и картинок (image_ids через media upload), отправка send_message; стрим text_chunk, agent_step, tool_start, tool_result, done/error; отображение блоков (CreateShopAssistantContent, карточки инструментов). Контекст страницы (theme_editor/product_editor) передаётся в send_message (page_context). Чат доступен только в контексте магазина (shopId из pathname).
- **Создание магазина через AI:** страница create-shop -  диалог с AI: ввод описания и картинок, стрим POST /ai/create-shop/stream (клиент с Bearer токеном); парсинг кодов статусов и блоков (CreateShopAssistantContent); в конце -  shop_id и name, редирект в дашборд нового магазина. Загрузка картинок -  через api.media (uploadUrl + complete), при отсутствии магазина используется shop_id первого магазина пользователя или pending-create-shop.

---

## Структура приложения

| Путь / модуль | Назначение |
|---------------|------------|
| **app/layout.tsx** | Корневой layout -  просто children. |
| **app/[locale]/layout.tsx** | Layout по локали: next-intl (getMessages), SessionProvider, Toaster, FloatingChat. Проверка locale (en/ru), notFound при неверном. |
| **app/[locale]/page.tsx** | Главная: если сессия есть -  редирект в dashboard; иначе форма входа (AuthForm). |
| **app/[locale]/dashboard/layout.tsx** | ShopDataProvider, Sidebar, main. |
| **app/[locale]/dashboard/page.tsx** | Список магазинов: при наличии -  редирект в первый; иначе UI создания магазина (диалог Create shop). |
| **app/[locale]/dashboard/[shopId]/page.tsx** | Редирект в products. |
| **app/[locale]/dashboard/[shopId]/products/page.tsx** | Список товаров (api.products.ListProducts), поиск, удаление, переход в редактирование. Header с кнопкой создания товара. |
| **app/[locale]/dashboard/[shopId]/products/[productId]/edit/page.tsx** | Редактирование продукта: форма (ProductBasicInfo, ProductTags, ProductOptions, ProductVariants, ImageUpload), автосохранение (useAutoSave), диспатч chat-context-update (product_editor) и подписка на chat-entity-updated. |
| **app/[locale]/dashboard/[shopId]/theme/page.tsx** | RSC: getThemeEditorData, getFirstProductId; при ошибке auth -  redirect; иначе ThemeEditorLayout. |
| **app/[locale]/dashboard/[shopId]/theme/theme-editor-layout.tsx** | Клиент: три колонки (ThemeEditorSidebar, ThemeEditorPreview iframe, ThemeEditorInspector), состояние выбора, MDX-модалка, reportThemeRenderError, подписка на chat-entity-updated (theme). |
| **app/[locale]/dashboard/[shopId]/theme/actions.ts** | Server actions: getThemeEditorData, getFirstProductId, updateThemeVisual, updateThemePage, updateThemeComponent, listTranslations, upsertTranslation, reportThemeRenderError. |
| **app/[locale]/dashboard/[shopId]/settings/page.tsx** | Настройки магазина (имя, описание), сохранение через api.shops.UpdateShop, событие shop-updated. |
| **app/[locale]/create-shop/page.tsx** | Создание магазина через AI: локальный стейт сообщений, стрим через Client (getApiBaseUrl, Bearer) на POST /ai/create-shop/stream, загрузка картинок через api.media, отображение CreateShopAssistantContent; по завершении -  редирект в dashboard нового shop_id. |
| **components/floating-chat/** | FloatingChat, useChat (WebSocket, list_chats, load_chat, send_message, стрим), MessageList, ChatInput, ChatSidebar, chat-blocks (CreateShopAssistantContent, карточки инструментов), storage (localStorage по shopId), types. |
| **components/dashboard/sidebar.tsx** | Сайдбар: TeamSwitcher, ссылка на витрину (NEXT_PUBLIC_STOREFRONT_URL), пункты Products, Theme, Settings; без shopId -  Shops, Create with AI. |
| **components/dashboard/team-switcher.tsx** | Переключение активного магазина. |
| **components/auth-form.tsx** | Форма входа/регистрации (email, password, name при register), authClient.signIn/signUp.email, редирект в dashboard. |
| **components/image-upload.tsx** | Загрузка изображений: CreateUploadURL → PUT на presigned URL → CompleteUpload, ImageGallery; используется в редактировании продукта и вариантов. |
| **lib/api.ts** | Прокси с интерфейсом Client: каждый вызов → callApi(service, method, args). Все запросы идут на сервер (server action). |
| **lib/api-server.ts** | callApi(service, method, args): для auth Login/Register -  клиент без токена; иначе getClient() (cookie); вызов svc[method](...args); 401 → Error('Unauthorized'). |
| **lib/api-base-url.ts** | getApiBaseUrl(): API_URL (server) / NEXT_PUBLIC_API_URL (browser) / Local. |
| **lib/client.ts** | Сгенерированный Encore TypeScript client (auth, shops, products, media, chatbot, ai, storefront). |
| **lib/auth-client.ts** | authClient.useSession, signUp.email, signIn.email, signOut (api.auth.Logout, clearAuthCookie, setStoredSession, редирект). |
| **lib/auth-server.ts** | getAuth() -  чтение cookie encore_token; getClient() -  Client с этим токеном. |
| **lib/auth-storage.ts** | getStoredSession, setStoredSession, setAuthCookie, clearAuthCookie (SESSION_KEY в localStorage). |
| **lib/auth-constants.ts** | AUTH_COOKIE_NAME, AUTH_COOKIE_MAX_AGE_DAYS. |
| **lib/session-context.tsx** | SessionProvider, useSession, getSessionSetterRef; при монтировании -  восстановление сессии из localStorage и api.auth.Me(), запись cookie. |
| **lib/shop-data-context.tsx** | ShopDataProvider, useShopData: список магазинов (api.shops.ListUserShops), activeShop по shopId, редирект при одном магазине; подписка на shop-updated. |
| **lib/chat-ws.ts** | getApiBase(), getChatWsUrl(), getChatImageUrl(), getCdnImageUrl(); типы конвертов и payload (ListChatsPayload, SendMessagePayload, HistoryMessage, TextChunkPayload и т.д.), sendEnvelope, parseServerEnvelope. |
| **lib/component-renderer.tsx** | Реестр SDUI-компонентов (Hero, ProductCard, ProductGrid и т.д.) для рендера с API; используется при необходимости. |
| **i18n/routing.ts** | next-intl: locales en/ru, defaultLocale en; Link, redirect, usePathname, useRouter. |
| **i18n/request.ts** | getRequestConfig: загрузка messages из messages/{locale}.json. |
| **middleware.ts** | next-intl middleware (proxy.ts не используется в основном flow; в корне может быть middleware.ts для locale). |

---

## Зависимости

- **Backend:** Encore API (NEXT_PUBLIC_API_URL / API_URL, по умолчанию localhost:4000). Вызовы идут через server action callApi с cookie auth; для create-shop stream -  прямой Client с Bearer на getApiBaseUrl(). WebSocket -  getChatWsUrl() (chatbot/ws).
- **Витрина:** NEXT_PUBLIC_STOREFRONT_URL (sdui-mdx, по умолчанию localhost:3001) для ссылки «View store» в сайдбаре.
- **Стек:** Next.js 16 (App Router), next-intl, React 19, Tailwind v4, Radix UI, lucide-react, sonner, react-hook-form, zod, zustand, react-resizable-panels, CodeMirror (редактор MDX в теме), dnd-kit (сортировка).

---

## Маршрутизация и локали

- **Локали:** en, ru (routing.locales). Все маршруты под `[locale]`.
- **Публичные:** `/{locale}` -  лендинг/вход.
- **Защищённые (проверка session в компонентах):** `/{locale}/dashboard`, `/{locale}/dashboard/{shopId}`, products, theme, settings, create-shop. При отсутствии сессии -  редирект на `/{locale}`.
- **shopId:** из useParams; ShopDataProvider подгружает список магазинов и выставляет activeShop; при несуществующем shopId после загрузки -  toast и редирект в dashboard.

---

## API и авторизация

- **В браузере:** все вызовы к Encore (кроме create-shop stream) идут через `api` -  прокси к callApi. Токен не передаётся явно с клиента: callApi выполняется на сервере, getClient() читает cookie `encore_token`.
- **Cookie:** выставляется при логине и при восстановлении сессии (setAuthCookie); имя -  AUTH_COOKIE_NAME, max-age 7 дней.
- **Create-shop stream:** на клиенте создаётся `new Client(getApiBaseUrl(), { auth: () => sessionTokenRef.current })`, запрос POST /ai/create-shop/stream с телом и Bearer -  чтобы стрим шёл с контекстом пользователя (если понадобится в будущем).
- **WebSocket:** подключение к getChatWsUrl(); cookie encore_token отправляется браузером автоматически (same-origin); chatbot проверяет токен через auth.ValidateToken.

---

## Потоки

1. **Вход:** пользователь на `/{locale}` → AuthForm (email/password) → api.auth.Login → setStoredSession, setAuthCookie, getSessionSetterRef().current(session) → router.push dashboard. При загрузке приложения SessionProvider вызывает api.auth.Me() с сохранённым токеном и обновляет контекст.
2. **Дашборд:** ShopDataProvider запрашивает api.shops.ListUserShops(); при одном магазине -  router.push в dashboard/{shopId}; иначе -  экран с кнопкой создания магазина. Sidebar показывает список магазинов и пункты Theme, Products, Settings.
3. **Чат:** открытие FloatingChat → useChat(shopId) подключает WebSocket, при необходимости list_chats → выбор/создание чата, load_chat → history; send_message → конверт с content, shop_id, image_ids, page_context → chatbot сохраняет сообщение и дергает internal/chat/stream → события стрима пересылаются в WS → клиент обновляет streamingContent, toolCalls, agentSteps и в конце добавляет сообщение ассистента с tool_calls.
4. **Create-shop:** ввод текста и картинок → загрузка картинок через api.media (uploadUrl + complete) для первого магазина или pending-create-shop → POST /ai/create-shop/stream с query, history, image_ids через streamClient → парсинг SSE data (коды статусов), event done → shop_id, name → редирект в dashboard/{shop_id}.
5. **Редактор темы:** theme/page загружает getThemeEditorData (GetShopThemeFull, GetTheme, ListThemes), ThemeEditorLayout рендерит iframe с STOREFRONT_URL и query theme_editor=1&_t=; клик по блоку в iframe → postMessage theme-editor-click → выбор в инспекторе, редактирование MDX/визуала → updateThemePage/updateThemeComponent/updateThemeVisual → при необходимости reload iframe; при ошибке рендера в iframe -  reportThemeRenderError для AI.

---

## События (window)

- **shop-updated:** после сохранения настроек магазина; ShopDataProvider подписан и обновляет список магазинов.
- **chat-entity-updated:** detail { entity, id }; product edit page и theme layout подписаны, чтобы перезагрузить данные после изменений через чат (product/theme).
- **chat-context-update:** detail { type, product_id }; страница редактирования продукта диспатчит для передачи page_context в чат (product_editor, product_id).

---

## Константы и окружение

- **AUTH_COOKIE_NAME:** encore_token. **AUTH_COOKIE_MAX_AGE_DAYS:** 7.
- **NEXT_PUBLIC_API_URL** -  базовый URL API в браузере; **API_URL** -  на сервере (в Docker может быть http://app:8080).
- **NEXT_PUBLIC_STOREFRONT_URL** -  ссылка на витрину (sdui-mdx).
- **Local** (client.ts) -  http://localhost:4000.
- **MAX_CHAT_IMAGES, MAX_TITLE_LEN** (floating-chat/storage).

---

## Замечания

- Отдельная страница create-shop использует прямой Client для стрима, так как server action не может стримить SSE в ответ браузеру; остальные вызовы -  через api (server).
- Редактор темы и редактирование продукта обновляются при событиях chat-entity-updated, чтобы отображать изменения, сделанные AI в чате.
- Генерация клиента: `encore gen client --output ./lib/client.ts --lang typescript --env local` (скрипт gen в package.json). После изменений Go API нужно перегенерировать.
- next.config: reactCompiler true, images.remotePatterns для localhost:4000/cdn. Локали и middleware -  next-intl.

---

## Кратко

**Frontend** -  Next.js-дашборд Shopi: локализованные маршруты (en/ru), вход через auth API и cookie, дашборд с ShopDataProvider и сайдбаром, управление товарами (список, редактирование с опциями/вариантами/медиа), редактор темы (iframe витрины + инспектор MDX/визуала), настройки магазина, плавающий чат по WebSocket (chatbot) с контекстом магазина и page_context, страница создания магазина через AI (стрим create-shop). Все запросы к Encore -  через server action и cookie, кроме WebSocket и стрима create-shop.
