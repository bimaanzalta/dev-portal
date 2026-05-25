# Dev Portal — Production Deployment Guide

Panduan ini menjelaskan cara deploy **Dev Portal** ke server Ubuntu/Debian menggunakan Apache sebagai reverse proxy, systemd untuk process management, dan Certbot untuk SSL.

---

## Daftar Isi

1. [Kebutuhan Server](#1-kebutuhan-server)
2. [Persiapan Server](#2-persiapan-server)
3. [Setup MySQL](#3-setup-mysql)
4. [Deploy Backend (Go)](#4-deploy-backend-go)
5. [Deploy Frontend (Next.js)](#5-deploy-frontend-nextjs)
6. [Konfigurasi Apache](#6-konfigurasi-apache)
7. [SSL dengan Certbot](#7-ssl-dengan-certbot)
8. [Verifikasi Deployment](#8-verifikasi-deployment)
9. [Update / Redeploy](#9-update--redeploy)
10. [Troubleshooting](#10-troubleshooting)

---

## 1. Kebutuhan Server

| Komponen | Versi minimum |
|---|---|
| Ubuntu / Debian | Ubuntu 22.04 LTS |
| Go | 1.22+ |
| Node.js | 20+ (LTS) |
| MySQL | 8.0+ |
| Apache | 2.4+ |
| Certbot | latest |

**Spesifikasi server minimum:**

- CPU: 2 vCPU
- RAM: 2 GB
- Disk: 20 GB SSD
- Domain yang sudah diarahkan ke IP server (A record)

---

## 2. Persiapan Server

### 2.1 Update sistem

```bash
sudo apt update && sudo apt upgrade -y
```

### 2.2 Install Go

```bash
# Download Go (cek versi terbaru di https://go.dev/dl/)
wget https://go.dev/dl/go1.22.0.linux-amd64.tar.gz
sudo tar -C /usr/local -xzf go1.22.0.linux-amd64.tar.gz

# Tambahkan ke PATH
echo 'export PATH=$PATH:/usr/local/go/bin' >> ~/.bashrc
source ~/.bashrc

# Verifikasi
go version
```

### 2.3 Install Node.js

```bash
# Gunakan NodeSource untuk Node.js 20 LTS
curl -fsSL https://deb.nodesource.com/setup_20.x | sudo -E bash -
sudo apt install -y nodejs

# Verifikasi
node -v
npm -v
```

### 2.4 Install Apache

```bash
sudo apt install -y apache2

# Enable modul yang diperlukan
sudo a2enmod proxy proxy_http proxy_wstunnel headers rewrite ssl

sudo systemctl restart apache2
sudo systemctl enable apache2
```

### 2.5 Install MySQL

```bash
sudo apt install -y mysql-server

# Jalankan setup keamanan awal
sudo mysql_secure_installation

sudo systemctl enable mysql
```

### 2.6 Buat direktori aplikasi

```bash
sudo mkdir -p /opt/dev-portal/backend
sudo mkdir -p /opt/dev-portal/frontend

# Berikan kepemilikan ke user deploy (atau www-data)
sudo chown -R www-data:www-data /opt/dev-portal
```

---

## 3. Setup MySQL

### 3.1 Buat database dan user

```bash
sudo mysql -u root -p
```

```sql
CREATE DATABASE dev_portal CHARACTER SET utf8mb4 COLLATE utf8mb4_unicode_ci;

CREATE USER 'dev_portal'@'localhost' IDENTIFIED BY 'GANTI_PASSWORD_INI';
GRANT ALL PRIVILEGES ON dev_portal.* TO 'dev_portal'@'localhost';
FLUSH PRIVILEGES;

EXIT;
```

### 3.2 Verifikasi koneksi

```bash
mysql -u dev_portal -p dev_portal
# Harus bisa masuk tanpa error
EXIT;
```

---

## 4. Deploy Backend (Go)

### 4.1 Clone repository (atau transfer file)

```bash
# Jika menggunakan git
cd /tmp
git clone https://github.com/your-org/dev-portal.git
cd dev-portal
```

### 4.2 Build binary

```bash
cd backend

# Build untuk Linux x86_64
CGO_ENABLED=0 GOOS=linux GOARCH=amd64 go build -o dev-portal-api cmd/api/main.go

# Verifikasi binary terbentuk
ls -lh dev-portal-api
```

### 4.3 Salin file ke server

```bash
# Salin binary
sudo cp dev-portal-api /opt/dev-portal/backend/

# Buat direktori uploads
sudo mkdir -p /opt/dev-portal/backend/uploads
sudo chown -R www-data:www-data /opt/dev-portal/backend
```

### 4.4 Buat file .env backend

```bash
sudo nano /opt/dev-portal/backend/.env
```

Isi dengan:

```env
APP_ENV=production
APP_PORT=8080
APP_URL=https://your-domain.com
FRONTEND_URL=https://your-domain.com

DB_HOST=127.0.0.1
DB_PORT=3306
DB_USER=dev_portal
DB_PASSWORD=GANTI_PASSWORD_INI
DB_NAME=dev_portal

JWT_SECRET=GANTI_DENGAN_STRING_ACAK_PANJANG
COOKIE_DOMAIN=your-domain.com

GITHUB_CLIENT_ID=isi_dari_github_oauth_app
GITHUB_CLIENT_SECRET=isi_dari_github_oauth_app
GITHUB_CALLBACK_URL=https://your-domain.com/api/auth/github/callback

DISCORD_GLOBAL_WEBHOOK_URL=https://discord.com/api/webhooks/...

UPLOAD_DIR=/opt/dev-portal/backend/uploads
UPLOAD_MAX_SIZE_MB=10
MAX_TICKET_ATTACHMENTS=5
```

> **Penting:** Pastikan `JWT_SECRET` di-generate secara acak dan tidak pernah diekspos. Gunakan:
> ```bash
> openssl rand -hex 32
> ```

Amankan file .env:

```bash
sudo chmod 640 /opt/dev-portal/backend/.env
sudo chown www-data:www-data /opt/dev-portal/backend/.env
```

### 4.5 Jalankan migrasi database

Jalankan binary sekali untuk trigger auto-migration:

```bash
sudo -u www-data /opt/dev-portal/backend/dev-portal-api &
sleep 3
kill %1
```

Atau jalankan seed script jika ini fresh install:

```bash
cd /tmp/dev-portal/backend
APP_ENV=production go run scripts/seed.go
```

### 4.6 Setup systemd service backend

```bash
sudo cp /tmp/dev-portal/docs/deployment/backend-systemd.service \
    /etc/systemd/system/dev-portal-api.service

sudo systemctl daemon-reload
sudo systemctl enable dev-portal-api
sudo systemctl start dev-portal-api

# Cek status
sudo systemctl status dev-portal-api
```

Cek log backend:

```bash
sudo journalctl -u dev-portal-api -f
```

### 4.7 Verifikasi backend berjalan

```bash
curl http://127.0.0.1:8080/api/health
# Harus return: {"status":"ok"}
```

---

## 5. Deploy Frontend (Next.js)

### 5.1 Install dependencies dan build

```bash
cd /tmp/dev-portal/frontend

# Install dependencies
npm ci --omit=dev

# Buat .env untuk production
cat > .env << 'EOF'
NEXT_PUBLIC_API_URL=https://your-domain.com/api
NEXT_PUBLIC_APP_URL=https://your-domain.com
EOF

# Build Next.js
npm run build
```

### 5.2 Salin file ke server

```bash
# Salin semua file frontend ke /opt/dev-portal/frontend
sudo rsync -av \
    --exclude='.git' \
    --exclude='node_modules/.cache' \
    /tmp/dev-portal/frontend/ \
    /opt/dev-portal/frontend/

sudo chown -R www-data:www-data /opt/dev-portal/frontend
```

### 5.3 Buat .env frontend di server

```bash
sudo nano /opt/dev-portal/frontend/.env
```

```env
NEXT_PUBLIC_API_URL=https://your-domain.com/api
NEXT_PUBLIC_APP_URL=https://your-domain.com
NODE_ENV=production
```

### 5.4 Setup systemd service frontend

```bash
sudo cp /tmp/dev-portal/docs/deployment/frontend-systemd.service \
    /etc/systemd/system/dev-portal-frontend.service

sudo systemctl daemon-reload
sudo systemctl enable dev-portal-frontend
sudo systemctl start dev-portal-frontend

# Cek status
sudo systemctl status dev-portal-frontend
```

Cek log frontend:

```bash
sudo journalctl -u dev-portal-frontend -f
```

### 5.5 Verifikasi frontend berjalan

```bash
curl -s -o /dev/null -w "%{http_code}" http://127.0.0.1:3000
# Harus return: 200
```

---

## 6. Konfigurasi Apache

### 6.1 Salin konfigurasi virtual host

```bash
sudo cp /tmp/dev-portal/docs/deployment/apache-vhost.conf \
    /etc/apache2/sites-available/dev-portal.conf
```

### 6.2 Edit domain

```bash
sudo nano /etc/apache2/sites-available/dev-portal.conf
```

Ganti semua `your-domain.com` dengan domain aktual.

### 6.3 Aktifkan site (HTTP dulu sebelum SSL)

Untuk sementara, comment blok HTTPS dan buat versi HTTP saja dulu:

```bash
sudo nano /etc/apache2/sites-available/dev-portal-http.conf
```

```apache
<VirtualHost *:80>
    ServerName your-domain.com

    ProxyPreserveHost On
    ProxyPass /api http://127.0.0.1:8080/api
    ProxyPassReverse /api http://127.0.0.1:8080/api

    ProxyPass / http://127.0.0.1:3000/
    ProxyPassReverse / http://127.0.0.1:3000/

    ErrorLog ${APACHE_LOG_DIR}/dev-portal-error.log
    CustomLog ${APACHE_LOG_DIR}/dev-portal-access.log combined
</VirtualHost>
```

```bash
sudo a2ensite dev-portal-http
sudo a2dissite 000-default
sudo apache2ctl configtest
sudo systemctl reload apache2
```

---

## 7. SSL dengan Certbot

### 7.1 Install Certbot

```bash
sudo apt install -y certbot python3-certbot-apache
```

### 7.2 Request SSL certificate

```bash
sudo certbot --apache -d your-domain.com -d www.your-domain.com
```

Certbot akan otomatis:
- Request certificate dari Let's Encrypt
- Modifikasi konfigurasi Apache untuk SSL
- Setup auto-renewal

### 7.3 Pasang konfigurasi lengkap

Setelah certificate tersedia, aktifkan konfigurasi lengkap dengan HTTPS dan security headers:

```bash
# Disable config HTTP sementara
sudo a2dissite dev-portal-http

# Aktifkan config lengkap
sudo a2ensite dev-portal
sudo apache2ctl configtest
sudo systemctl reload apache2
```

### 7.4 Verifikasi auto-renewal

```bash
sudo certbot renew --dry-run
```

---

## 8. Verifikasi Deployment

Lakukan pengecekan berikut setelah semua service berjalan:

```bash
# 1. Backend health check
curl https://your-domain.com/api/health

# 2. Frontend bisa diakses
curl -s -o /dev/null -w "%{http_code}" https://your-domain.com

# 3. Status semua service
sudo systemctl status dev-portal-api dev-portal-frontend apache2 mysql

# 4. Cek SSL
curl -vI https://your-domain.com 2>&1 | grep -E "SSL|TLS|certificate"
```

**Checklist deployment:**

- [ ] MySQL berjalan dan database `dev_portal` ada
- [ ] Backend berjalan di port 8080 (`curl http://127.0.0.1:8080/api/health`)
- [ ] Frontend berjalan di port 3000
- [ ] Apache proxy `/api` ke backend dengan benar
- [ ] Apache proxy `/` ke frontend dengan benar
- [ ] HTTPS aktif dengan sertifikat valid
- [ ] Security headers terpasang
- [ ] GitHub OAuth callback URL sesuai domain production
- [ ] Seed data tersedia (roles, super admin user)

---

## 9. Update / Redeploy

### Update backend

```bash
# Build binary baru di mesin lokal atau CI
CGO_ENABLED=0 GOOS=linux GOARCH=amd64 go build -o dev-portal-api cmd/api/main.go

# Transfer ke server
scp dev-portal-api user@your-server:/tmp/dev-portal-api

# Di server: stop, replace, start
sudo systemctl stop dev-portal-api
sudo cp /tmp/dev-portal-api /opt/dev-portal/backend/dev-portal-api
sudo chown www-data:www-data /opt/dev-portal/backend/dev-portal-api
sudo chmod +x /opt/dev-portal/backend/dev-portal-api
sudo systemctl start dev-portal-api

# Verifikasi
sudo systemctl status dev-portal-api
curl http://127.0.0.1:8080/api/health
```

### Update frontend

```bash
# Build di lokal
npm run build

# Transfer ke server
rsync -av --delete \
    --exclude='.git' \
    --exclude='node_modules/.cache' \
    ./ user@your-server:/tmp/frontend-new/

# Di server: stop, replace, start
sudo systemctl stop dev-portal-frontend

sudo rsync -av --delete \
    --exclude='.env' \
    /tmp/frontend-new/ \
    /opt/dev-portal/frontend/

sudo chown -R www-data:www-data /opt/dev-portal/frontend
sudo systemctl start dev-portal-frontend

# Verifikasi
sudo systemctl status dev-portal-frontend
```

---

## 10. Troubleshooting

### Backend tidak start

```bash
# Lihat log detail
sudo journalctl -u dev-portal-api -n 50 --no-pager

# Cek apakah port sudah terpakai
sudo ss -tlnp | grep 8080

# Coba jalankan manual untuk lihat error
sudo -u www-data /opt/dev-portal/backend/dev-portal-api
```

**Masalah umum:**
- `.env` tidak ada atau syntax salah
- Port 8080 sudah dipakai proses lain
- Koneksi MySQL gagal (salah password atau DB tidak ada)
- File binary tidak executable (`chmod +x dev-portal-api`)

### Frontend tidak start

```bash
sudo journalctl -u dev-portal-frontend -n 50 --no-pager

# Cek apakah port sudah terpakai
sudo ss -tlnp | grep 3000

# Coba manual
sudo -u www-data node /opt/dev-portal/frontend/node_modules/.bin/next start -p 3000
```

**Masalah umum:**
- Build belum dilakukan (`npm run build`)
- `node_modules` tidak ada (jalankan `npm ci`)
- Port 3000 sudah terpakai

### Apache proxy tidak bekerja

```bash
# Cek syntax konfigurasi
sudo apache2ctl configtest

# Cek error log Apache
sudo tail -50 /var/log/apache2/dev-portal-error.log

# Pastikan modul aktif
apache2ctl -M | grep -E "proxy|rewrite|headers|ssl"
```

**Masalah umum:**
- Modul proxy belum di-enable (`sudo a2enmod proxy proxy_http`)
- Backend atau frontend belum berjalan saat Apache di-restart
- Urutan ProxyPass salah (pastikan `/api` sebelum `/`)

### GitHub OAuth gagal

1. Pastikan `GITHUB_CALLBACK_URL` di `.env` backend sama persis dengan URL yang didaftarkan di GitHub OAuth App.
2. URL harus HTTPS di production.
3. Pastikan `COOKIE_DOMAIN` sesuai domain aktual.

### File upload gagal

```bash
# Cek permission direktori uploads
ls -la /opt/dev-portal/backend/uploads

# Perbaiki jika perlu
sudo chown -R www-data:www-data /opt/dev-portal/backend/uploads
sudo chmod 755 /opt/dev-portal/backend/uploads
```

### Cek semua service sekaligus

```bash
sudo systemctl status mysql dev-portal-api dev-portal-frontend apache2
```

---

## Referensi File Deployment

| File | Tujuan |
|---|---|
| `docs/deployment/backend-systemd.service` | Systemd unit untuk Go backend |
| `docs/deployment/frontend-systemd.service` | Systemd unit untuk Next.js frontend |
| `docs/deployment/apache-vhost.conf` | Konfigurasi Apache VirtualHost |
