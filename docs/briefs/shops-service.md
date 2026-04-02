# Бриф: микросервис Shops

Микросервис **shops** в Shopi отвечает за магазины пользователей, визуальные настройки витрины (shop_themes) и именованные темы с MDX-контентом (страницы, компоненты, переводы). Витрина (sdui-mdx) и дашборд получают данные магазина и темы через этот сервис; при изменении страниц/компонентов темы публикуются события Pub/Sub для RAG-индексации в ai.

---

## Назначение

- **Магазины (shops):** создание (CreateShop с клонированием темы "nike" и записью shop_themes), получение по ID (public), обновление имени/описания/лого (auth, только владелец), список магазинов пользователя (ListUserShops). У каждого магазина -  theme_id (ссылка на запись в themes); при создании создаётся клон темы с именем "shop-{shopID}", чтобы правки не задевали другие магазины.
- **Визуал витрины (shop_themes):** одна запись на магазин (цвета, шрифты, header_style, border_radius). GetTheme(shopID) -  public; UpdateTheme(shopID, params) -  auth, владелец. Используется sdui-mdx для инжекта CSS-переменных.
- **Именованные темы (themes + theme_pages + theme_components):** шаблоны вроде "nike" и клоны "shop-{id}". Импорт из папки themes/{name}/ (pages/*.mdx, components/**/*.mdx, locales/*.yaml), создание/обновление по API; список шаблонов (ListThemes, без shop-*); полный снимок по имени (GetThemeFull) и для магазина (GetShopThemeFull -  активная тема по shop_id, fallback "nike"). CRUD страниц и компонентов (Add/UpdateThemePage, Add/UpdateThemeComponent) с публикацией событий theme-page-updated, theme-component-updated для каждого shop_id, использующего эту theme_id.
- **Переводы (theme_translations):** ключ-значение по theme_id и locale. GetShopTranslations(shopID, locale) -  public, для витрины; ListThemeTranslations, UpsertThemeTranslation -  auth, для дашборда. Импорт из themes/{name}/locales/*.yaml при refresh/import.
- **Ошибка рендера темы:** ReportThemeRenderError (auth) сохраняет last_theme_error в shops; GetThemeRenderError (public) отдаёт его -  design-theme flow в ai подставляет сообщение в промпт, чтобы ИИ мог исправить MDX.
- **Сброс и обновление темы:** ResetShopToTheme(shopID, theme_name) -  перезапись темы магазина из шаблона (с предварительным refresh с диска при наличии); RefreshThemeFromDisk(theme_name) -  перечитывание themes/{name}/ и перезапись шаблона в БД. EnsureDefaultThemes создаёт "nike" из диска при первом обращении, если темы ещё нет.

---

## Структура пакета (shops/)

| Файл | Назначение |
|------|------------|
| **service.go** | Определение сервиса, БД `shops`, глобальный svc. |
| **shops.go** | CreateShop (auth), GetShop (public), UpdateShop (auth), ListUserShops (auth), ensureUniqueShopSlug; ReportThemeRenderError (auth), GetThemeRenderError (public). При CreateShop -  CloneThemeForShop("nike", shopID), запись shop_themes с themeWithDefaults. |
| **theme.go** | Тип Theme (shop_id, цвета, шрифты, header_style, border_radius), defaultTheme, GetTheme(shopID) (public), UpdateTheme(shopID, params) (auth), applyThemeParams, themeWithDefaults. |
| **theme_mdx.go** | Типы ThemeRecord, ThemePage, ThemeComponent, ThemeFull, ImportThemeParams и др. ImportTheme (admin/themes/import), importThemeInternal, CloneThemeForShop, ResetShopToTheme, RefreshThemeFromDisk, refreshThemeFromDisk, loadThemeFromDisk (themes/{name}/pages, components), EnsureDefaultThemes, parseRouteFromFrontmatter, ensureRouteFrontmatter; GetThemeFull(name), GetShopThemeFull(shopID), activeThemeNameForShop, ListThemes; GetShopThemeName, SetShopTheme (theme-name); AddThemePage, UpdateThemePage, AddThemeComponent, UpdateThemeComponent; publishThemePageUpdated, publishThemeComponentUpdated (events); GetShopIDsByThemeID (private). |
| **theme_mdx_getters.go** | GetThemePage(ctx, name, route), GetThemeComponent(ctx, name, componentKey) -  standalone для вызова из других сервисов (ai tools). |
| **theme_translations.go** | importThemeTranslationsFromDisk (themes/{name}/locales/*.yaml), GetShopTranslations(shopID, locale) (public), ListThemeTranslations(name, locale), UpsertThemeTranslation(name, locale, params) (auth). flattenYaml, toStrMap. |
| **shops_test.go** | Тесты. |
| **migrations/** | shops, shop_themes, themes, theme_pages, theme_components, theme_translations, last_theme_error. |

---

## Зависимости

- **Encore:** сервис с БД `shops`.
- **События:** encore.app/events -  ThemePageUpdatedTopic, ThemeComponentUpdatedTopic. Публикация при Add/UpdateThemePage и Add/UpdateThemeComponent (по всем shop_id с данной theme_id).
- **Внешние вызовы:** сервис shops не вызывает другие сервисы; его вызывают frontend, sdui-mdx, ai (tools get_theme_page, get_theme_component, update_theme и т.д.), products (при необходимости).

---

## API (эндпоинты)

| Метод и путь | Доступ | Описание |
|--------------|--------|----------|
| POST `/shops` | auth | Создание магазина (name, slug/auto, description, logo_url); клон темы "nike" (CloneThemeForShop), запись shop_themes; возврат shop. |
| GET `/shops/:shopID` | public | Магазин по ID. |
| PUT `/shops/:shopID` | auth | Обновление name, description, logo_url (только владелец). |
| GET `/user/shops` | auth | Список магазинов текущего пользователя. |
| GET `/shops/:shopID/theme` | public | Визуал темы (shop_themes или default). |
| PUT `/shops/:shopID/theme` | auth | Обновление визуала (владелец). |
| POST `/shops/:shopID/theme-render-error` | auth | Сохранение last_theme_error (владелец). |
| GET `/shops/:shopID/theme-render-error` | public | Последняя ошибка рендера (для ai). |
| GET `/shops/:shopID/translations/:locale` | public | Переводы активной темы магазина (key-value). |
| GET `/shops/:shopID/theme-full` | public | ThemeFull для активной темы (theme + pages + components); fallback "nike". |
| GET `/shops/:shopID/theme-name` | auth | Имя активной темы (владелец). |
| PUT `/shops/:shopID/theme-name` | auth | Привязка темы по имени (владелец). |
| POST `/shops/:shopID/reset-theme` | auth | Перезапись темы магазина из шаблона (theme_name); при наличии -  refresh с диска. |
| POST `/admin/themes/import` | auth | Импорт темы по имени (pages, components, visual). |
| POST `/admin/refresh-theme-from-disk` | auth | Перечитывание themes/{theme_name}/ с диска. |
| GET `/themes/:name/full` | public | ThemeFull по имени темы. |
| GET `/themes` | public | Список шаблонов (без shop-*); при необходимости EnsureDefaultThemes. |
| POST `/themes/:name/pages` | auth | Добавление страницы (route, name, mdx_body). |
| PUT `/themes/:name/pages` | auth | Обновление страницы (route, name, mdx_body); upsert по (theme_id, route). |
| POST `/themes/:name/components` | auth | Добавление компонента (component_key, mdx_body). |
| PUT `/themes/:name/components` | auth | Обновление компонента (component_key, mdx_body). |
| GET `/themes/:name/translations/:locale` | auth | Список переводов (items). |
| PUT `/themes/:name/translations/:locale` | auth | Upsert одного перевода (key, value). |
| -  | private | GetShopIDsByThemeID(theme_id) -  список shop_id для RAG. |

---

## Модели и БД

- **shops:** id, user_id, name, slug (unique), description, logo_url, theme_id (FK → themes), is_active, last_theme_error, created_at, updated_at.
- **shop_themes:** shop_id (PK, FK → shops), primary_color, background_color, accent_color, text_color, text_muted_color, font_heading, font_body, header_style, border_radius, created_at, updated_at.
- **themes:** id, name (unique), те же визуальные поля, created_at, updated_at. Имена: "nike" (шаблон), "shop-{shopID}" (клон под магазин).
- **theme_pages:** id, theme_id, route, name, mdx_body, created_at, updated_at; UNIQUE(theme_id, route).
- **theme_components:** id, theme_id, component_key, mdx_body, created_at, updated_at; UNIQUE(theme_id, component_key).
- **theme_translations:** (theme_id, locale, key) PK, value, created_at, updated_at.

Логика активной темы: GetShopThemeFull и GetTheme(shopID) для витрины -  по shop.theme_id достаётся тема (визуал из shop_themes для отображения; контент pages/components из themes). Если theme_id NULL -  используется имя "nike" (GetThemeFull("nike")).

---

## События Pub/Sub

- **ThemePageUpdated:** ShopID, ThemeID, Route, Snippet (mdx_body). Публикуется при AddThemePage и UpdateThemePage для каждого shop_id с theme_id = themeID. Подписчик ai -  embed + index theme_chunks.
- **ThemeComponentUpdated:** ShopID, ThemeID, ComponentKey, Snippet. Публикуется при Add/UpdateThemeComponent аналогично. Подписчик ai -  embed + index theme_chunks.

---

## Импорт и диск

- **themes/{name}/:** pages/*.mdx (route из frontmatter или /filename), components/**/*.mdx (component_key = относительный путь без .mdx), locales/*.yaml (плоский ключ через точку в theme_translations).
- **RefreshThemeFromDisk(themeName):** loadThemeFromDisk → importThemeInternal (перезапись themes, theme_pages, theme_components) → importThemeTranslationsFromDisk. При повторном импорте существующей темы -  удаление старых pages/components/translations и вставка новых.
- **EnsureDefaultThemes:** при отсутствии темы "nike" -  refreshThemeFromDisk("nike"). Вызывается из ListThemes и CloneThemeForShop.

---

## Потоки

1. **Создание магазина:** CreateShop → клон "nike" (CloneThemeForShop) → имя "shop-{shopID}", запись в themes, копирование theme_pages, theme_components, theme_translations → shops.theme_id = newID, вставка shop_themes с дефолтами.
2. **Витрина:** sdui-mdx запрашивает GetShopThemeFull(shopID) → activeThemeNameForShop (по theme_id или "nike") → GetThemeFull(name) → ThemeFull; GetShopTranslations(shopID, locale); GetTheme(shopID) для CSS (из shop_themes).
3. **Редактор темы в дашборде:** работа с темой магазина (имя "shop-{id}"); UpdateThemePage/UpdateThemeComponent по имени темы → publishThemePageUpdated/publishThemeComponentUpdated → ai индексирует чанки. ReportThemeRenderError при ошибке в iframe; design-theme flow читает GetThemeRenderError и подставляет в промпт.
4. **Сброс темы:** ResetShopToTheme(shopID, "nike") → refresh "nike" с диска (если есть) → GetThemeFull("nike") → удаление pages/components у shop-темы, вставка из full, UpdateTheme визуала.

---

## Замечания

- Владелец магазина проверяется по shops.user_id == auth.UID() для UpdateShop, UpdateTheme, ReportThemeRenderError, GetShopThemeName, SetShopTheme, ResetShopToTheme.
- Theme name в URL (themes/:name) -  это themes.name (например "nike" или "shop-{uuid}"); для магазина активная тема определяется по shops.theme_id → themes.name.
- GetTheme(shopID) возвращает визуал из shop_themes; контент (pages/components) для витрины берётся из ThemeFull по имени активной темы (т.е. из themes/theme_pages/theme_components). Визуальные дефолты (theme.go) -  Nike-стиль.

---

## Кратко

Микросервис **shops** -  CRUD магазинов, визуал витрины (shop_themes), именованные темы с MDX (themes, theme_pages, theme_components, theme_translations), клонирование темы под магазин при создании, импорт/обновление из папки themes/{name}/, публикация theme-page/component-updated для RAG, хранение и отдача последней ошибки рендера темы для AI. БД shops; публичные эндпоинты для витрины (GetShop, GetTheme, GetShopThemeFull, GetShopTranslations, GetThemeRenderError).
