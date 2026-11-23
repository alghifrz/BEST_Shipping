# Sprint 0: fondasi

Tujuan: repo bisa dijalankan, diuji, dan di-build dengan beberapa perintah, dan siap menerima slice 1 (login dan seed 3 akun). Tidak ada fitur MVP di sprint ini.

Berlaku scope [mvp.md](mvp.md) dan [ADR-0011](adr/0011-mvp-scope.md): tanpa Redis, tanpa object storage, scheduler di proses worker.

## Kondisi repo saat Sprint 0 dimulai

- Ada: `go.mod` (Go 1.24), `internal/platform/config` (env, sesi, cookie), `internal/platform/db` (database/sql, driver pgx stdlib, `WithTx`), `internal/platform/logging`, token CSS di `web/src/styles/`, dan preview HTML di `web/preview/`.
- Kosong: `cmd/{server,worker,migrate,seed}`, `migrations/`, `deploy/`, `internal/audit`, `internal/auth`, `internal/platform/httpx`, `internal/platform/scheduler`, dan app `/web` (Vite/React) selain CSS dan preview.
- Folder `internal/platform/queue` dan `internal/platform/storage` sudah tidak ada (Redis dan object storage ditunda oleh ADR-0011); tidak perlu langkah penghapusan.

## Urutan PR

| PR | Isi | Bergantung pada |
| --- | --- | --- |
| 1 | Lingkungan dev: Docker Compose (PostgreSQL saja), `.env.example`, Makefile, lint | - |
| 2 | Migrasi (goose), sqlc, modul `audit` append-only | PR 1 |
| 3 | Server HTTP: middleware, format error, `/healthz`, graceful shutdown | PR 1 |
| 4 | Worker dan scheduler bulanan (tanpa job) | PR 1 |
| 5 | Kerangka `/web`: Vite, React, TypeScript, design system, halaman masuk placeholder | PR 3 (proxy) |
| 6 | CI dan Docker | PR 1-5 |

PR 3 dan PR 4 bisa dikerjakan paralel setelah PR 1. PR 2 sebaiknya sebelum keduanya bila mereka perlu database.

## Cara memakai prompt

1. Satu chat Cursor per PR. Mulai di Plan mode, baca rencananya, koreksi, baru setujui.
2. Jalankan sendiri perintah verifikasi di akhir tiap prompt.
3. Satu PR, satu commit atau beberapa commit kecil (Conventional Commits).
4. Prompt tidak mengulang aturan di `AGENTS.md` dan `.cursor/rules/`; Cursor memuatnya otomatis.

## PR 1: lingkungan dev

```text
Konteks: Sprint 0 MVP (docs/knowledge/mvp.md, ADR-0011). Ikuti AGENTS.md dan semua rule. Buat rencana dulu dan tunggu persetujuan saya sebelum menulis kode.

Tugas PR 1: lingkungan pengembangan lokal.
1. Review internal/platform/config, db, dan logging terhadap rule Go. Jangan menulis ulang yang sudah benar; sebutkan hanya yang perlu diubah.
2. docker-compose.yml di root: HANYA PostgreSQL 16, volume bernama, healthcheck, port lokal 5432. Dua database: best_fleet dan best_fleet_test (script init).
3. .env.example: variabel Config (APP_ENV, HTTP_ADDR, DATABASE_URL, SESSION_TTL, COOKIE_SECURE, LOG_FORMAT, LOG_LEVEL) plus TEST_DATABASE_URL untuk helper tes saja — BUKAN field Config / config.Load. Tanpa secret asli. .gitignore untuk Go, node, .env, dist.
4. Makefile: up, down, test, lint, run-server, run-worker. Target yang bergantung PR berikutnya (migrate, sqlc, web-dev) ditandai TODO; jangan dibuat pura-pura jalan.
5. .golangci.yml yang masuk akal dan tidak berlebihan.
Setiap dependensi baru: sebutkan versi dan alasan singkat.

Verifikasi: make up, lalu psql ke kedua database berhasil; go vet ./... dan go test ./... hijau.
```

## PR 2: migrasi, sqlc, dan audit

```text
Konteks: Sprint 0 MVP, lanjutan PR 1. Ikuti AGENTS.md dan rule. Rencana dulu, tunggu persetujuan.

Tugas PR 2: migrasi, sqlc, dan modul audit.
1. Alat migrasi goose v3 dengan embed: migrations/embed.go (package migrations, //go:embed *.sql). cmd/migrate dengan perintah up, down, status, memakai DATABASE_URL dan driver pgx stdlib seperti di internal/platform/db.
2. Migrasi 0001_audit_log: tabel audit_log (id, occurred_at timestamptz default now(), actor_user_id nullable tanpa FK karena tabel users belum ada, actor_label text, action text, entity_type text, entity_id text, old_value jsonb, new_value jsonb, source text). Append-only: trigger BEFORE UPDATE OR DELETE yang melempar exception. Indeks (entity_type, entity_id, occurred_at desc).
3. sqlc.yaml (versi 2, engine postgresql, schema dari migrations, sql_package database/sql, output per modul) dan query audit (insert, list by entity).
4. internal/audit: Record(ctx, db.DBTX, Entry) error dan ListByEntity. Dipanggil dari lapisan service di dalam transaksi pemanggil.
5. Tes integrasi: baca TEST_DATABASE_URL langsung dari environment di helper tes (bukan lewat config.Load / field Config); skip dengan pesan jelas bila kosong. Uji: Record menulis baris; UPDATE dan DELETE ditolak trigger; Record ikut rollback saat transaksi pemanggil rollback.
6. Makefile: migrate-up, migrate-down, sqlc; make test menjalankan migrasi pada database test lebih dulu.

Verifikasi: make up, make migrate-up, make test hijau; sqlc generate tidak menghasilkan diff.
```

## PR 3: server HTTP

```text
Konteks: Sprint 0 MVP, lanjutan PR 1. Ikuti AGENTS.md dan rule. Rencana dulu, tunggu persetujuan.

Tugas PR 3: server HTTP.
1. internal/platform/httpx: middleware request id, recover (500 berformat JSON tanpa membocorkan stack), access log slog (method, path, status, durasi, request id; tanpa query string), helper WriteJSON dan DecodeJSON (batas ukuran body, DisallowUnknownFields), format error {"error":{"code","message"}} dengan code bahasa Inggris dan message bahasa Indonesia.
2. cmd/server: memuat config, logging, membuka DB, router chi v5, GET /healthz (200 bila ping DB ok, 503 bila gagal), graceful shutdown (SIGINT, SIGTERM, timeout 10 detik). Modul didaftarkan lewat fungsi Register(router) per modul (kosong dulu).
3. http.Server dengan ReadHeaderTimeout dan timeout lain yang wajar; header keamanan dasar.
4. Tes httptest: healthz ok dan gagal (DB palsu), recover tidak membocorkan stack, format error, batas ukuran body.
Jangan membuat endpoint login atau fitur MVP apa pun.

Verifikasi: make run-server lalu curl localhost:8080/healthz memberi 200; go test ./... hijau.
```

## PR 4: worker dan scheduler

```text
Konteks: Sprint 0 MVP, lanjutan PR 1. Ikuti AGENTS.md dan rule. Rencana dulu, tunggu persetujuan.

Tugas PR 4: worker dan scheduler.
1. internal/platform/scheduler: tipe Job (Name, Schedule, Run(ctx) error), interface Schedule dengan Next(after time.Time) time.Time, dan MonthlyAt(day, hour, minute int, loc *time.Location). Clock bisa disuntik. Scheduler menjalankan job, mencatat hasilnya lewat slog, dan tidak berhenti saat satu job gagal.
2. cmd/worker: memuat config, logging, DB, membuat scheduler dengan daftar job kosong, graceful shutdown. Impor time/tzdata agar Asia/Jakarta tersedia di container.
3. Tes deterministik dengan clock palsu: MonthlyAt untuk tanggal 1 pukul 08:00 WIB (sebelum, tepat, dan sesudah jadwal; pergantian tahun); perilaku day 29-31 di bulan pendek (usulkan satu perilaku dan jelaskan); job dijalankan tepat sekali per jadwal; job yang error tidak menghentikan scheduler.
4. Jangan membuat job PMS (itu slice berikutnya). Jangan memakai Redis atau library queue.
Tulis di komentar paket bahwa Job harus idempotent; idempotensi sebenarnya dijaga constraint unik di database pada slice PMS.

Verifikasi: make run-worker berjalan dan berhenti bersih dengan Ctrl+C; go test ./... hijau.
```

## PR 5: kerangka web

```text
Konteks: Sprint 0 MVP, lanjutan PR 3. Ikuti AGENTS.md dan rule (termasuk 45-design-system.mdc). Rencana dulu, tunggu persetujuan.

Tugas PR 5: kerangka frontend di /web.
1. Vite + React 18 + TypeScript strict. Skrip: dev, build, preview, lint (ESLint), typecheck, test (Vitest + Testing Library).
2. main.tsx mengimpor web/src/styles/tokens.css, base.css, components.css. File CSS itu sudah ada; jangan diubah dan jangan menambah CSS framework.
3. Routing (react-router) dengan dua halaman placeholder memakai kelas design system: /masuk (form username dan password dengan .field, .input, .btn; belum memanggil API) dan / (navbar dengan teks "Belum ada data"). Semua teks bahasa Indonesia.
4. API client tipis (fetch, credentials: "include", menerjemahkan format error {"error":{code,message}}), TanStack Query terpasang. Belum ada endpoint nyata.
5. vite.config: proxy /api dan /healthz ke localhost:8080. Kecualikan web/preview dari bundel.
6. index.html: lang="id", meta viewport dengan viewport-fit=cover, theme-color untuk mode terang dan gelap, manifest.webmanifest minimal. Jangan membuat service worker (offline ditunda).
7. Satu tes: halaman masuk menampilkan error validasi inline bila username kosong.

Verifikasi: npm run lint, typecheck, test, build hijau; npm run dev menampilkan halaman masuk bergaya Apple di mode terang dan gelap.
```

## PR 6: CI dan Docker

```text
Konteks: Sprint 0 MVP, lanjutan PR 1-5. Ikuti AGENTS.md dan rule. Rencana dulu, tunggu persetujuan.

Tugas PR 6: CI dan Docker.
1. .github/workflows/ci.yml. Job Go: setup-go 1.24, service postgres 16, migrasi pada database test, go vet, golangci-lint, go test ./... dengan TEST_DATABASE_URL, dan cek bahwa sqlc generate tidak menghasilkan diff. Job web: node LTS, npm ci, lint, typecheck, test, build. Cache dependensi.
2. Dockerfile multi-stage: build web, build binary server, worker, dan migrate (CGO_ENABLED=0), image akhir kecil non-root berisi ketiga binary dan aset web. Satu image, perintah berbeda untuk server dan worker.
3. deploy/docker-compose.staging.yml (draft): server, worker, postgres dengan volume dan healthcheck. Reverse proxy dan hosting belum diputuskan (Q-7): tandai TODO(Q-7) dan jangan memilih penyedia.
4. Tanpa secret di repo; semua nilai dari environment.

Verifikasi: docker build berhasil; docker compose -f deploy/docker-compose.staging.yml config valid.
```

## Definition of Done Sprint 0

- [x] `make up && make migrate-up && make run-server`: `GET /healthz` memberi 200.
- [x] `make run-worker` berjalan dan berhenti bersih.
- [x] `make test` hijau, termasuk uji bahwa UPDATE dan DELETE pada `audit_log` ditolak.
- [x] Tes scheduler untuk jadwal tanggal 1 pukul 08:00 WIB lulus, termasuk pergantian tahun.
- [x] `npm run dev` menampilkan halaman masuk bergaya Apple, terang dan gelap.
- [x] CI workflow + `docker build` berhasil (hijau di GitHub setelah push pertama).
- [x] Tidak ada folder `queue` atau `storage`, tidak ada Redis di compose, tidak ada data asli BEST.
- [x] `README.md` bagian "Menjalankan proyek" diisi dengan perintah yang benar-benar berjalan.

Setelah itu: slice 1 (login dan seed 3 akun), lalu form Daily Report.
