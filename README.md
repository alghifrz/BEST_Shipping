# BEST Fleet Monitoring

Website terintegrasi untuk monitoring teknik armada tugboat PT BEST Shipping Lines: Daily Report, running hours (RH), PMS Engine dan Deck, OVMS Purifier, Downtime Analysis, dan arsip Work Done Report (WDR).

Dibangun oleh Diuk Solution untuk Divisi Technical BEST Shipping Lines.

## Tujuan

KKM mengisi satu form harian dari HP. Data lalu mengalir otomatis ke PMS, flag purifier, downtime, dan dashboard. Kantor melengkapi RH yang tidak terbaca, dan seluruh riwayat serta dokumen WDR tersimpan permanen.

Latar belakang lengkap ada di [PROJECT_CONTEXT.md](PROJECT_CONTEXT.md).

## Status

Tahap MVP: login, Daily Report KKM, checklist PMS bulanan, dan monitoring admin. Scope lengkap di [docs/knowledge/mvp.md](docs/knowledge/mvp.md); sisanya ditunda. Pengerjaan memakai pendekatan agile dengan vertical slice (lihat [docs/knowledge/backlog.md](docs/knowledge/backlog.md)).

## Tech stack

| Lapisan | Pilihan |
| --- | --- |
| Backend | Go (modular monolith), chi, pgx, sqlc, goose |
| Database | PostgreSQL |
| Queue dan cache | Redis (asynq), pasca-MVP |
| Frontend | React, TypeScript, Vite; PWA untuk KKM |
| File | Object storage S3-compatible |
| Deploy | Docker Compose |

Nama library adalah usulan dan dikunci saat Sprint 0. Alasan dan keputusan ada di [docs/knowledge/architecture.md](docs/knowledge/architecture.md) dan [docs/knowledge/adr](docs/knowledge/adr).

## Struktur repo (target)

```text
/cmd/server        API dan penyaji web
/cmd/worker        job asinkron (kode yang sama)
/internal          modul: master, dailyreport, rh, pms, ovms,
                   downtime, wdr, dashboard, audit, notify, platform
/web               React (PWA KKM dan web admin)
/migrations        migrasi SQL
/docs/knowledge    pengetahuan proyek untuk manusia dan AI
/.cursor           rules dan skills untuk Cursor
```

## Desain

Gaya Apple (HIG) untuk web. Token dan kelas dasar di `web/src/styles/`, panduan di [docs/knowledge/design-system.md](docs/knowledge/design-system.md), pratinjau di `web/preview/` (buka langsung di browser).

Opsional untuk developer: pasang skill peninjau desain `npx skills add dickwu/apple-design-skill -a cursor` di mesin masing-masing. Skill ini tidak disertakan di repo karena memuat teks pedoman milik Apple dan repo-nya tidak menyertakan berkas lisensi.

## Dokumen penting

- [PROJECT_CONTEXT.md](PROJECT_CONTEXT.md): konteks bisnis, lingkup, istilah.
- [AGENTS.md](AGENTS.md): instruksi untuk AI coding agent.
- [docs/knowledge/requirements.md](docs/knowledge/requirements.md): ringkasan kebutuhan dari brief (ID, prioritas).
- [docs/knowledge/domain-rules.md](docs/knowledge/domain-rules.md): aturan bisnis yang harus dipatuhi kode.
- [docs/knowledge/open-questions.md](docs/knowledge/open-questions.md): hal yang belum diputuskan.

## Menjalankan proyek

Prasyarat: Docker, Go 1.24+, Node.js LTS (untuk `/web`), dan (opsional) `golangci-lint` untuk `make lint`. Juga `sqlc` untuk `make sqlc`.

```bash
cp .env.example .env
make up
```

Cek kedua database:

```bash
docker compose exec -T postgres psql -U best -d best_fleet -c 'SELECT current_database();'
docker compose exec -T postgres psql -U best -d best_fleet_test -c 'SELECT current_database();'
```

Koneksi dari host (DBeaver dll.): host `localhost`, port **5433** (bukan 5432 — menghindari bentrok dengan PostgreSQL lokal), user/password `best`/`best`, database `best_fleet` atau `best_fleet_test`, SSL off.

Migrasi (butuh `DATABASE_URL` di environment, mis. dari `.env`):

```bash
# PowerShell
Get-Content .env | ForEach-Object { if ($_ -match '^([^#][^=]+)=(.*)$') { Set-Item -Path "env:$($matches[1])" -Value $matches[2] } }

make migrate-up
make migrate-status
make run-seed
```

Import PMS Deck memakai CSV eksternal yang tidak disimpan di Git:

```bash
DECK_PMS_CSV=/secure/path/deck-pms.csv make import-deck-pms
```

Header CSV: `source_no,category_order,category,description,interval_kind,interval_value`.

Akun dummy hasil seed (bukan data BEST):

| Username | Password | Peran |
| --- | --- | --- |
| `admin` | `admin123` | admin |
| `kkm.a` | `kkm123` | KKM → TB. KAPAL A |
| `kkm.b` | `kkm123` | KKM → TB. KAPAL B |

Tes dan lint backend (tes integrasi butuh `TEST_DATABASE_URL`):

```bash
make test
go vet ./...
make lint
sqlc generate   # atau: make sqlc — hasil harus tanpa diff
```

Jalankan API (butuh Postgres + `DATABASE_URL`):

```bash
make run-server
curl http://localhost:8080/healthz
# {"status":"ok"}
```

Jalankan worker/scheduler (job list masih kosong di Sprint 0; Ctrl+C berhenti bersih):

```bash
make run-worker
```

Frontend (proxy `/api` dan `/healthz` ke `:8080`):

```bash
cd web && npm install
make web-dev
# buka http://localhost:5173/masuk
```

Cek frontend:

```bash
cd web
npm run lint
npm run typecheck
npm run test
npm run build
```

Jika koneksi gagal karena role atau database tidak cocok (volume lama), reset data lokal:

```bash
docker compose down -v
make up
```

CI: lihat [`.github/workflows/ci.yml`](.github/workflows/ci.yml) (Go + web).

Docker (satu image, perintah berbeda):

```bash
docker build -t best-fleet:local .
docker run --rm -e APP_ENV=staging -e DATABASE_URL=... -e HTTP_ADDR=:8080 \
  -e SESSION_TTL=168h -e COOKIE_SECURE=true -e LOG_FORMAT=json -e LOG_LEVEL=info \
  -p 8080:8080 best-fleet:local /app/server
# worker:  ... best-fleet:local /app/worker
# migrate: ... best-fleet:local /app/migrate up
```

Draft staging compose (TODO Q-7 reverse proxy/hosting):

```bash
POSTGRES_PASSWORD=change-me docker compose -f deploy/docker-compose.staging.yml config
```

## Aturan penting

- Jangan memasukkan data asli BEST (nama kapal sungguhan, RH, nama PIC, file Excel asli) ke repo. NDA belum ditandatangani; pakai data dummy.
- Kode dan identifier dalam bahasa Inggris. Teks antarmuka dan dokumen dalam bahasa Indonesia.
- Setiap perubahan data penting wajib tercatat di audit log; tidak ada penghapusan fisik.
