# Dev Portal

Internal development portal for project ticketing and maintenance.

## Tech Stack

- **Backend:** Go, Gin, GORM, MySQL
- **Frontend:** Next.js 16, TypeScript, Tailwind CSS, shadcn/ui, TanStack Query
- **Auth:** GitHub OAuth
- **Notifications:** Discord Webhooks
- **Deployment:** Apache reverse proxy, systemd

## Local Development Setup

### Prerequisites

- Go 1.22+
- Node.js 20+
- MySQL 8+

### MySQL Setup

```sql
CREATE DATABASE dev_portal CHARACTER SET utf8mb4 COLLATE utf8mb4_unicode_ci;
CREATE USER 'dev_portal'@'localhost' IDENTIFIED BY 'password';
GRANT ALL PRIVILEGES ON dev_portal.* TO 'dev_portal'@'localhost';
FLUSH PRIVILEGES;
```

### Backend Setup

```bash
cd backend
cp .env.example .env
# Edit .env with your database credentials and GitHub OAuth keys

# Install dependencies
go mod tidy

# Run migrations and seed data
go run scripts/seed.go

# Start the server
go run cmd/api/main.go
```

Backend runs on http://localhost:8080

### Frontend Setup

```bash
cd frontend
cp .env.example .env.local

# Install dependencies
npm install

# Start development server
npm run dev
```

Frontend runs on http://localhost:3000

### GitHub OAuth Setup

1. Go to GitHub > Settings > Developer settings > OAuth Apps
2. Create a new OAuth App:
   - Application name: Dev Portal (Local)
   - Homepage URL: http://localhost:3000
   - Authorization callback URL: http://localhost:8080/api/auth/github/callback
3. Copy Client ID and Client Secret to `backend/.env`

### Discord Webhook Setup

1. In Discord, go to Server Settings > Integrations > Webhooks
2. Create a new webhook and copy the URL
3. Add it to `backend/.env` as `DISCORD_GLOBAL_WEBHOOK_URL`
4. Or configure project-specific webhooks via Settings > Discord in the portal

## Production Deployment

### Build Backend

```bash
cd backend
go build -o dev-portal-api cmd/api/main.go
```

### Run Backend with systemd

```bash
sudo cp docs/deployment/backend-systemd.service /etc/systemd/system/dev-portal-api.service
sudo systemctl daemon-reload
sudo systemctl enable dev-portal-api
sudo systemctl start dev-portal-api
```

### Build Frontend

```bash
cd frontend
npm run build
```

### Run Frontend with systemd

```bash
sudo cp docs/deployment/frontend-systemd.service /etc/systemd/system/dev-portal-frontend.service
sudo systemctl daemon-reload
sudo systemctl enable dev-portal-frontend
sudo systemctl start dev-portal-frontend
```

### Apache Reverse Proxy Setup

Required Apache modules:

```bash
sudo a2enmod proxy proxy_http headers rewrite ssl
```

Install config:

```bash
sudo cp docs/deployment/apache-vhost.conf /etc/apache2/sites-available/dev-portal.conf
sudo a2ensite dev-portal
sudo systemctl reload apache2
```

### HTTPS with Certbot

```bash
sudo apt install certbot python3-certbot-apache
sudo certbot --apache -d your-domain.com
```

### Production Environment

Backend `.env`:
```
APP_ENV=production
APP_PORT=8080
APP_URL=https://your-domain.com
FRONTEND_URL=https://your-domain.com
COOKIE_DOMAIN=your-domain.com
```

Frontend `.env`:
```
NEXT_PUBLIC_API_URL=https://your-domain.com/api
NEXT_PUBLIC_APP_URL=https://your-domain.com
```

## Architecture

```
dev-portal/
├── backend/          # Go REST API
│   ├── cmd/api/      # Entry point
│   ├── internal/
│   │   ├── config/       # Configuration
│   │   ├── database/     # DB connection & migrations
│   │   ├── middleware/   # Auth, RBAC, CORS
│   │   ├── modules/      # Feature modules
│   │   └── pkg/          # Shared utilities
│   └── scripts/      # Seed script
├── frontend/         # Next.js App
│   ├── app/          # Route pages
│   ├── components/   # UI components
│   ├── features/     # Feature logic
│   ├── lib/          # Utilities
│   └── types/        # TypeScript types
└── docs/             # Deployment docs
```

## Roles

| Role | Permissions |
|------|-------------|
| Super Admin | Full access |
| Lead Developer | Manage projects, triage/assign tickets, approve users, view reports |
| Project Manager | Triage/assign tickets, set priority/due dates, monitor progress |
| Reporter | Create tickets, view own tickets, comment |
| Client | Create tickets, view own tickets, comment |
| Developer | View assigned tickets, update status, add worklogs/comments |
