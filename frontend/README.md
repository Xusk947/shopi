This is a [Next.js](https://nextjs.org) project bootstrapped with [`create-next-app`](https://nextjs.org/docs/app/api-reference/cli/create-next-app).

## Настройка (как правильно всё настроить)

1. **Бэкенд (Encore)** должен быть запущен до фронта и до генерации клиента:
   ```bash
   encore run
   ```
   По умолчанию API: `http://localhost:4000`.

2. **Генерация TypeScript-клиента** (после изменений в Go API):
   ```bash
   gomake run gen-client
   ```
   Или из корня: `cd frontend && pnpm run gen`. Клиент пишется в `frontend/lib/client.ts`.

3. **Переменные окружения** (опционально, в `.env.local` или в окружении):
   - `NEXT_PUBLIC_API_URL` — базовый URL API (например `http://localhost:4000`). От него строится URL WebSocket для чата (`ws://...`). Должен совпадать с тем, что использует `Client` (например `Local` в `client.ts`).

4. **Плавающий чат** подключается к WebSocket `GET /ai/chat/ws`. Encore gen client не генерирует настоящий WebSocket для raw endpoint, поэтому используется свой модуль `lib/chat-ws.ts` (построение WS URL и типы событий). Метод `ai.ChatWS` в `client.ts` — это обычный GET (fetch), для стриминга он не подходит.

5. **Запуск фронта:**
   ```bash
   pnpm install
   pnpm dev
   ```
   Открыть [http://localhost:3000](http://localhost:3000). Чат — кнопка «Чат» внизу по центру.

## Getting Started

First, run the development server:

```bash
npm run dev
# or
yarn dev
# or
pnpm dev
# or
bun dev
```

Open [http://localhost:3000](http://localhost:3000) with your browser to see the result.

You can start editing the page by modifying `app/page.tsx`. The page auto-updates as you edit the file.

This project uses [`next/font`](https://nextjs.org/docs/app/building-your-application/optimizing/fonts) to automatically optimize and load [Geist](https://vercel.com/font), a new font family for Vercel.

## Learn More

To learn more about Next.js, take a look at the following resources:

- [Next.js Documentation](https://nextjs.org/docs) - learn about Next.js features and API.
- [Learn Next.js](https://nextjs.org/learn) - an interactive Next.js tutorial.

You can check out [the Next.js GitHub repository](https://github.com/vercel/next.js) - your feedback and contributions are welcome!

## Deploy on Vercel

The easiest way to deploy your Next.js app is to use the [Vercel Platform](https://vercel.com/new?utm_medium=default-template&filter=next.js&utm_source=create-next-app&utm_campaign=create-next-app-readme) from the creators of Next.js.

Check out our [Next.js deployment documentation](https://nextjs.org/docs/app/building-your-application/deploying) for more details.
