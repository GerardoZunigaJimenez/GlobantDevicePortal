# Participant calendar frontend

This is a Vite + Vanilla TypeScript application. It renders a participant calendar from the backend API without a calendar widget or UI framework.

## Run locally

Start the backend on port `8080`, then run the frontend from this directory:

```sh
npm install
npm run dev
```

The Vite development server proxies relative `/api/...` requests to `http://localhost:8080`. Open the URL printed by Vite; `/` redirects to `/participants/A1001` and defaults to the study reference month.

The backend response does not include its `asOf` date. Keep the frontend and backend reference dates aligned by setting `AS_OF=2026-10-21` for the backend and `VITE_AS_OF=2026-10-21` for Vite. The frontend defaults to `2026-10-21` when `VITE_AS_OF` is unset or invalid.

## Verify

```sh
npm test
npm run build
```