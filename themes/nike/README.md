# Theme: Nike

Тема витрины в стиле Nike (тёмный хедер, светлый контент, минимализм). Вся разметка и логика страниц -  в MDX.

## Структура

- **pages/** -  страницы витрины (route задаётся во frontmatter):
  - `index.mdx` → `/`
  - `cart.mdx` → `/cart`
  - `products.mdx` → `/products`
  - `product.mdx` → `/products/:id`
- **components/** -  фрагменты MDX (ключ = путь относительно `components/`):
  - `shop/header.mdx`, `shop/footer.mdx`, `shop/layout.mdx`, `shop/product-card.mdx`
  - `product/image.mdx`, `product/details.mdx`, `product/add-to-cart-block.mdx`, и др.

## Импорт в БД

Тема дублируется в базу Encore, чтобы пользователь мог менять или добавлять страницы (например, добавить `/about`).

1. Применить миграции бэкенда (таблицы `themes`, `theme_pages`, `theme_components`, колонка `shops.theme_id`).
2. Запустить бэкенд и выполнить импорт (нужен токен авторизации):

```bash
node scripts/import-theme-nike.js http://localhost:4000 <AUTH_TOKEN>
```

После импорта:

- **GET** `/themes/nike/full` -  отдаёт тему со всеми страницами и компонентами (для рендера витрины).
- **PUT** `/shops/:shopID/theme-name` -  привязать магазин к теме: `{ "theme_name": "nike" }`.
- **POST** `/themes/nike/pages` -  добавить страницу (например, About): `{ "route": "/about", "name": "about", "mdx_body": "---\nroute: /about\ndata: [shop]\n---\n<ShopLayout>...</ShopLayout>" }`.
- **PUT** `/themes/nike/pages` -  изменить страницу: `{ "route": "/about", "mdx_body": "..." }`.
- **POST** `/themes/nike/components` -  добавить компонент.
- **PUT** `/themes/nike/components` -  изменить компонент: `{ "component_key": "shop/header", "mdx_body": "..." }`.
