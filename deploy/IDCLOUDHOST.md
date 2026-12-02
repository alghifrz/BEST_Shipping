# Deploy staging — IDCloudHost (by IP dulu)

Target: Cloud VPS Ubuntu + Docker Compose. **Tanpa domain**: akses `http://IP_VPS`.

## 1. Beli VPS

| Item | Saran |
| --- | --- |
| OS | Ubuntu 22.04 / 24.04 |
| RAM | 2 GB (lebih aman 4 GB) |
| Disk | 40 GB+ |
| Firewall | Buka **22** dan **80** (443 nanti kalau sudah domain) |

Catat **IP publik**.

## 2. Siapkan VPS

```bash
apt update && apt upgrade -y
curl -fsSL https://get.docker.com | sh
usermod -aG docker "$USER"   # logout/login ulang
```

Taruh repo di `/opt/best-fleet` (git clone atau upload).

## 3. Env & build

```bash
cd /opt/best-fleet
cp deploy/.env.staging.example deploy/.env.staging
nano deploy/.env.staging   # isi POSTGRES_PASSWORD saja
docker build -t best-fleet:local .
```

## 4. Jalankan

```bash
docker compose -f deploy/docker-compose.staging.yml --env-file deploy/.env.staging up -d
curl -fsS http://127.0.0.1/healthz
```

Dari HP/laptop: `http://IP_VPS/` (buka port 80 di firewall panel IDCloudHost).

Seed akun (sekali) — ganti password sesuai `.env.staging`:

```bash
docker compose -f deploy/docker-compose.staging.yml --env-file deploy/.env.staging run --rm \
  -e APP_ENV=staging \
  -e COOKIE_SECURE=false \
  -e DATABASE_URL="postgres://best:PASSWORD_KAMU@postgres:5432/best_fleet?sslmode=disable" \
  --entrypoint /app/seed server
```

## 5. Nanti kalau sudah ada domain

1. A record domain → IP VPS; buka port **443**.
2. Ganti `deploy/Caddyfile` ke:

```caddy
your.domain.id {
	encode gzip
	reverse_proxy server:8080
}
```

3. Di `docker-compose.staging.yml`, set `COOKIE_SECURE: "true"` untuk server/worker/migrate, expose `443:443` di Caddy, tambah `DOMAIN=...` bila perlu.
4. `docker compose ... up -d --force-recreate caddy server`

## 6. Update setelah push GitHub

CI di GitHub hanya mengetes kode; **VPS tidak ikut ter-update sendiri**. SSH ke VPS lalu:

```bash
cd /opt/best-fleet   # atau folder clone kamu
git fetch origin
git checkout main    # atau branch yang kamu deploy
git pull origin main

docker build -t best-fleet:local .

docker compose -f deploy/docker-compose.staging.yml --env-file deploy/.env.staging up -d
```

Yang terjadi:
- **`migrate`** jalan lagi (migrasi baru dari push terapan).
- **`server`** dan **`worker`** pakai image baru (`best-fleet:local`).
- **`postgres`** dan volume data **tidak** dihapus (data tetap).

Cek:

```bash
curl -fsS http://127.0.0.1/healthz
docker compose -f deploy/docker-compose.staging.yml --env-file deploy/.env.staging ps
```

Kalau hanya ubah env, cukup edit `deploy/.env.staging` lalu:

```bash
docker compose -f deploy/docker-compose.staging.yml --env-file deploy/.env.staging up -d --force-recreate server worker
```

**Tip:** setelah `git pull`, kalau ada service aneh, lihat log: `docker compose ... logs -f --tail=100 server`

## Backup singkat

```bash
docker compose -f deploy/docker-compose.staging.yml --env-file deploy/.env.staging exec -T postgres \
  pg_dump -U best best_fleet | gzip > backup-$(date +%F).sql.gz
```
