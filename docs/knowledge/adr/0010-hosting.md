# ADR-0010: Lokasi hosting

Status: Accepted sebagian (Q-7)
Tanggal: 2026-11-13
Diperbarui: 2026-11-23

## Konteks

Belum diketahui apakah sistem berjalan di cloud atau server milik BEST, dan apakah ada kebijakan data residency.

## Keputusan (staging)

Staging memakai **IDCloudHost Cloud VPS** (Ubuntu) dengan Docker Compose: Caddy (HTTPS), server Go, worker Go, PostgreSQL. Panduan operasional: `deploy/IDCLOUDHOST.md`. Compose: `deploy/docker-compose.staging.yml`.

## Usulan production (belum dikunci)

Staging dan production terpisah. Backup harian database dan upload ke lokasi berbeda. Production boleh tetap di IDCloudHost atau pindah ke server BEST bila ada syarat data residency.

## Yang masih terbuka

- Kebijakan data residency untuk production.
- Siapa yang mengoperasikan setelah handover.
