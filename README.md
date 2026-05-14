# Todo Fullstack (Go + PostgreSQL + React + Ant Design + TypeScript)

🌐 **Сайт (GitHub Pages):** https://alexpoland1983.github.io/Helptest/

Полноценный простой todo-лист в одном репозитории:
- Backend: Go + PostgreSQL
- Frontend: React + TypeScript + Ant Design
- Инфраструктура: Docker Compose
- CI: GitHub Actions

## Структура проекта

- `backend` - REST API на Go
- `frontend` - клиент на React + TS + Antd
- `docker-compose.yml` - локальный запуск всех сервисов
- `.github/workflows/ci.yml` - сборка и проверки в GitHub Actions

## Быстрый запуск через Docker Compose

```bash
docker compose up --build
```

После старта:
- Frontend: http://localhost:3000
- Backend API: http://localhost:8080
- Health: http://localhost:8080/api/health

## Локальный запуск без Docker

### 1) PostgreSQL

Нужна БД PostgreSQL с параметрами подключения в `DATABASE_URL`, например:

```bash
export DATABASE_URL='postgres://postgres:postgres@localhost:5432/todo_db?sslmode=disable'
```

### 2) Backend

```bash
cd backend
go mod download
PORT=8080 FRONTEND_ORIGIN=http://localhost:5173 go run ./cmd/server
```

### 3) Frontend

```bash
cd frontend
npm install
VITE_API_URL=http://localhost:8080 npm run dev
```

## GitHub Actions

CI запускается на `push` и `pull_request` в ветку `main`:
- Backend: `go build`, `go test`
- Frontend: `npm install`, `npm run build`

## GitHub Pages

Фронтенд автоматически деплоится на GitHub Pages при каждом push в `main`.

После первого успешного запуска `GitHub Pages` workflow сайт будет доступен по адресу:

➡️ **https://alexpoland1983.github.io/Helptest/**

### Полная настройка: чтобы работал frontend на Pages + backend API

Важно: GitHub Pages хостит только frontend (статические файлы). Backend и PostgreSQL должны работать отдельно (у вас уже есть деплой через `.github/workflows/deploy.yml` на VPS).

1. Включите Pages в репозитории:
  - GitHub → Settings → Pages
  - Source: **GitHub Actions**

2. Добавьте secrets в GitHub:
  - GitHub → Settings → Secrets and variables → Actions → New repository secret
  - `PAGES_API_URL` = публичный URL backend API, например `http://YOUR_VPS_IP:8080`
  - Альтернатива: если `PAGES_API_URL` не задан, workflow возьмет `PROD_API_URL`

3. Для backend CORS задайте правильный origin:
  - `PROD_FRONTEND_ORIGIN` = `https://alexpoland1983.github.io`
  - Это важно: указывать нужно именно origin без `/Helptest/`

4. Убедитесь, что backend доступен извне:
  - Health должен открываться: `http://YOUR_VPS_IP:8080/api/health`
  - Если не открывается, проверьте firewall/security group для порта `8080`

5. Запустите workflows:
  - push в `main` (или вручную Run workflow)
  - должен пройти `Deploy` (backend)
  - должен пройти `GitHub Pages` (frontend)

6. Проверьте итог:
  - сайт: `https://alexpoland1983.github.io/Helptest/`
  - в браузере создайте todo: запросы должны идти на `PAGES_API_URL`

### Быстрый чек-лист проблем

- Открывается README вместо приложения:
  Pages Source не на GitHub Actions.
- Открывается frontend, но список не грузится:
  неверный `PAGES_API_URL` или backend недоступен по сети.
- Ошибка CORS в DevTools:
  неправильный `PROD_FRONTEND_ORIGIN`.

## Автодеплой (CD)

Добавлен workflow автодеплоя: `.github/workflows/deploy.yml`.

Что делает деплой на каждый `push` в `main`:
- собирает и пушит Docker-образы backend/frontend в GHCR;
- копирует `deploy/docker-compose.prod.yml` на сервер;
- подключается по SSH к VPS и выполняет `docker compose pull && docker compose up -d`.

### Где ссылка на сайт после деплоя

Ссылка на frontend берется из ваших настроек сервера и secrets:
- если есть домен и reverse proxy, используйте домен из `PROD_FRONTEND_ORIGIN` (например, `https://todo.example.com`);
- если домен не настроен, frontend доступен напрямую по адресу `http://<VPS_HOST>` (порт `80`).

API backend в базовой конфигурации доступен по адресу `http://<VPS_HOST>:8080`.

### Какие GitHub Secrets нужно создать

- `VPS_HOST` - IP/домен сервера
- `VPS_USER` - SSH-пользователь
- `VPS_SSH_KEY` - приватный SSH-ключ (PEM)
- `VPS_PORT` - порт SSH (обычно `22`)
- `GHCR_USERNAME` - GitHub username с доступом к пакетам
- `GHCR_TOKEN` - GitHub token с `read:packages`
- `PROD_DB_PASSWORD` - пароль PostgreSQL для прода
- `PROD_FRONTEND_ORIGIN` - origin фронтенда для CORS (например, `https://todo.example.com`)
- `PROD_API_URL` - публичный URL backend API для сборки фронтенда (например, `https://api.todo.example.com`)

### Подготовка сервера

На VPS должны быть установлены Docker и Docker Compose Plugin.

После первого успешного workflow приложение будет доступно на портах:
- `80` (frontend)
- `8080` (backend API)

При необходимости добавьте Nginx/Caddy как reverse proxy и SSL (Let's Encrypt).
