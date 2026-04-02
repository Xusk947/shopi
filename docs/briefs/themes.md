# Бриф: каталог тем на диске (themes/)

Каталог **themes/** -  это хранилище исходников тем витрины на файловой системе. Это не микросервис и не часть Encore-приложения: обычные папки с MDX и YAML, которые бэкенд (сервис **shops**) читает при импорте и обновлении темы (RefreshThemeFromDisk, EnsureDefaultThemes, ImportTheme). Витрина **sdui-mdx** контент с диска не читает -  только из БД через API GetShopThemeFull; каталог themes/ служит шаблоном для первоначальной загрузки и для сброса темы «из репозитория».

---

## Назначение

- **Шаблоны тем:** каждая тема -  подпапка `themes/{name}/` (например `nike`). Внутри: страницы (pages/*.mdx), компоненты (components/**/*.mdx), локали (locales/*.yaml). Имя папки совпадает с полем `themes.name` в БД.
- **Импорт в БД:** сервис shops при вызове loadThemeFromDisk(themeName) ищет папку `themes/{themeName}/` относительно рабочей директории процесса; читает pages и components, парсит frontmatter для route; для локалей -  importThemeTranslationsFromDisk (YAML → плоские ключи в theme_translations). Результат записывается в таблицы themes, theme_pages, theme_components, theme_translations (при refresh -  старые страницы/компоненты/переводы темы удаляются и вставляются заново).
- **Дефолтная тема:** при первом обращении к темам (ListThemes, CloneThemeForShop) вызывается EnsureDefaultThemes; если темы "nike" нет в БД -  выполняется refreshThemeFromDisk("nike"), т.е. загрузка из themes/nike/.
- **Сброс темы магазина:** ResetShopToTheme(shopID, "nike") при наличии папки themes/nike/ обновляет шаблон "nike" с диска, затем перезаписывает тему магазина (shop-{id}) страницами и компонентами из этого шаблона.

---

## Структура каталога themes/

```
themes/
  {name}/                    # например nike
    README.md                # опционально, для разработчиков
    pages/
      *.mdx                  # одна страница -  один файл; route из frontmatter или "/" + имя без .mdx
    components/
      **/*.mdx               # вложенность сохраняется; component_key = путь относительно components/ без .mdx
    locales/
      *.yaml                 # один файл на локаль (en.yaml, ru.yaml); ключи -  вложенные, в БД flatten в dot-keys
```

---

## Конвенции

- **Страницы (pages/):** файлы только с суффиксом `.mdx`; подпапки при обходе игнорируются. Маршрут страницы берётся из frontmatter `route: ...` (например `route: /`, `route: /products/:id`); если не указан -  используется `"/" + имя_файла_без_mdx` (например index → `/`, cart → `/cart`).
- **Frontmatter страницы:** обязателен блок `--- ... ---`. Рекомендуемые поля:
  - `route` -  путь витрины (точный или с параметром, например `/products/:id`).
  - `data: [shop]` или `data: [shop, products]` / `data: [shop, product]` -  какие данные подставлять в scope при рендере (sdui-mdx по ним запрашивает shop, listProducts, getProduct).
- **Компоненты (components/):** обход через filepath.WalkDir; учитываются только файлы `.mdx`. Ключ компонента в БД -  относительный путь от components/ с слэшами, без расширения (например `shop/header`, `product/image`, `product/add-to-cart-block`). Frontmatter у компонентов не обязателен; при импорте сохраняется весь mdx_body.
- **Локали (locales/):** файлы `.yaml` или `.yml`; имя файла без расширения = код локали (en, ru). Содержимое -  вложенный словарь (product.back, shop.products, landing.tagline и т.д.). При импорте YAML парсится и рекурсивно «уплощается» в ключи с точкой; пары (theme_id, locale, key, value) пишутся в theme_translations. В MDX строки подставляются через t('landing.tagline') и т.п., витрина запрашивает GetShopTranslations(shopId, locale).

---

## Тема nike (встроенная)

- **Страницы:** index.mdx (route: /), cart.mdx (/cart), products.mdx (/products), product.mdx (/products/:id).
- **Компоненты:** shop/layout.mdx, shop/header.mdx, shop/footer.mdx, shop/product-card.mdx, shop/product-card-add-to-cart.mdx; product/image.mdx, product/title.mdx, product/description.mdx, product/price.mdx, product/options.mdx, product/add-to-cart-block.mdx, product/details.mdx, product/vendor.mdx, product/meta.mdx.
- **Локали:** en.yaml, ru.yaml -  строки для витрины (product.back, cart.title, landing.tagline, footer.copyright и др.).
- Стиль: тёмный хедер, светлый контент, минимализм; визуальные дефолты (цвета, шрифты) задаются в коде shops (defaultTheme) и в таблице shop_themes при создании магазина.

---

## Кто и как использует

- **shops (Go):** loadThemeFromDisk(themeName) -  чтение themes/{themeName}/pages/*.mdx и components/**/*.mdx; parseRouteFromFrontmatter для route; component_key = filepath.ToSlash(rel) без .mdx. importThemeTranslationsFromDisk(themeID, themeDir) -  чтение themeDir/locales/*.yaml, flattenYaml, INSERT в theme_translations. Вызывается из refreshThemeFromDisk, EnsureDefaultThemes, ImportTheme (при указании source из диска).
- **sdui-mdx:** не обращается к themes/ напрямую; получает страницы и компоненты через API GetShopThemeFull и GetShopTranslations. Исходники на диске нужны только для наполнения БД при деплое или сбросе темы.

---

## Добавление новой темы

1. Создать папку `themes/{name}/` с подпапками pages/, components/, locales/.
2. Положить MDX и YAML по конвенциям выше.
3. Запустить бэкенд и выполнить импорт: POST `/admin/themes/import` с телом `{ "name": "<name>" }` или (если реализовано) скрипт, вызывающий этот эндпоинт. Либо вызвать POST `/admin/refresh-theme-from-disk` с именем темы после добавления папки.
4. Для магазинов привязать тему через PUT `/shops/:shopID/theme-name` с `{ "theme_name": "<name>" }` или использовать клон при создании магазина (тема "nike" клонируется в "shop-{id}").

---

## Кратко

**themes/** -  каталог исходников тем на диске: `themes/{name}/pages/*.mdx`, `components/**/*.mdx`, `locales/*.yaml`. Сервис shops читает его при импорте и refresh темы; route страницы -  из frontmatter или из имени файла; component_key -  путь относительно components/ без .mdx; локали -  YAML с вложенными ключами, в БД хранятся с точкой. Встроенная тема -  nike; витрина sdui-mdx контент берёт только из API, не с диска.
