# Arsitektur

> **Scope saat ini:** yang dikerjakan sekarang hanya [mvp.md](mvp.md) (lihat juga [ADR-0011](adr/0011-mvp-scope.md)). Dokumen ini menggambarkan arah jangka panjang; bagian "Berlaku di MVP" di bawah dan rule `.cursor/rules/05-mvp-scope.mdc` menang bila bertentangan soal apa yang dibangun sekarang.

## Gambaran

Tiga antarmuka React (PWA KKM, web admin kantor, tampilan technical team) memanggil satu aplikasi Go (modular monolith). Binary dipisah dari codebase yang sama: `cmd/server` (API dan penyaji web), `cmd/worker` (job asinkron), `cmd/migrate`, dan `cmd/seed`. Satu image Docker, perintah berbeda per binary.

**MVP:** PostgreSQL saja; scheduler di proses worker memakai database; tanpa Redis dan tanpa object storage.

**Target pasca-MVP:** data transaksi di PostgreSQL, antrean di Redis, file di object storage; backup harian ke lokasi terpisah.

```text
PWA KKM | Web admin | Technical team
              |  HTTPS
   Aplikasi Go (modular monolith)
   cmd/server, cmd/worker, cmd/migrate, cmd/seed
   MVP: auth master dailyreport pms audit notify (+ platform)
   Target: + rh ovms downtime wdr dashboard; worker lewat queue
      |              |                |
 PostgreSQL     Redis (nanti)   Object storage (nanti)
      \                              /
        backup harian (target), lokasi terpisah
```

## Kenapa modular monolith

- Beban kecil: 63 kapal, sekitar 30 laporan per hari.
- Satu submit Daily Report memicu penyimpanan laporan, RH, PMS, flag, dan draft downtime. Cukup satu transaksi database (alur penuh pasca-MVP; di MVP submit hanya menyimpan laporan dan audit).
- Tim kecil dan satu deploy. Maintenance setelah handover lebih murah.
- Brief menuntut konsistensi kuat (audit, koreksi RH, penguncian bulan).

Syaratnya modular: batas modul tegas, komunikasi lewat service.

## Struktur modul Go

```text
/cmd/server        API dan penyaji web
/cmd/worker        job asinkron / scheduler
/cmd/migrate       migrasi database
/cmd/seed          data demo dummy
/internal
  /auth            users, sesi, login/logout (modul sendiri)
  /master          kapal, mesin, template PMS, akun (sebagian di MVP)
  /dailyreport     form harian, checklist, status berlayar
  /rh              ledger RH dan koreksi kantor (pasca-MVP)
  /pms             checklist bulanan (MVP); jatuh tempo penuh pasca-MVP
  /ovms            RH purifier, Position, flag (pasca-MVP)
  /downtime        event downtime (pasca-MVP)
  /wdr             arsip WDR dan versi file (pasca-MVP)
  /dashboard       query baca dan export (pasca-MVP)
  /audit           audit log
  /notify          notifikasi in-app (MVP); WhatsApp dan push pasca-MVP
  /platform        config, db, logging, httpx, scheduler
                   (+ storage, queue saat fitur terkait masuk)
/web               React (pwa dan admin)
/migrations        SQL migrasi
```

### Berlaku di MVP

- Modul yang dibangun: `auth`, `master`, `dailyreport`, `pms`, `audit`, `notify`, `platform`.
- `auth` memegang users dan sesi; bukan bagian `platform`.
- `platform` hanya infrastruktur: `config`, `db`, `logging`, `httpx`, `scheduler`.
- Tanpa queue/Redis. Scheduler bulanan berjalan di proses worker dan memakai database.
- Submit Daily Report tidak memanggil `rh` atau `downtime`. RH hanya angka opsional pada laporan.

### Aturan batas modul (target pasca-MVP)

- Modul tidak membaca tabel milik modul lain. Panggil service modul itu.
- Submit Daily Report berjalan dalam satu transaksi: `dailyreport` memanggil `rh`, lalu `pms`, lalu `downtime` untuk draft event.
- Pekerjaan berat (hitung ulang PMS setelah koreksi RH) dikirim ke worker lewat queue.
- Hanya `dashboard` yang boleh query lintas tabel, dan hanya untuk baca.
- `audit` dipanggil dari lapisan service, bukan handler HTTP.

## Keputusan desain kunci

### Offline-first dan idempotent

Di MVP: draft form boleh disimpan di `localStorage`. PWA offline penuh ditunda.

Target (DR-7): PWA menyimpan draft di IndexedDB dan mengirimnya otomatis saat koneksi kembali. Server memakai upsert pada kunci unik (kapal, tanggal), sehingga retry tidak membuat laporan dobel (DR-4). Foto dikompres di perangkat dan diunggah terpisah dari laporan.

### RH sebagai ledger

Di MVP: RH hanya kolom angka opsional pada Daily Report, tanpa ledger.

Target: setiap pencatatan RH adalah baris baru: mesin, tanggal, nilai, status, sumber, pengisi, waktu. Nilai efektif adalah baris valid terbaru. Nilai asli kapal tidak pernah dihapus (RH-5). Validasi RH tidak turun dan tidak lebih dari 24 jam per hari memunculkan peringatan dengan konfirmasi, bukan penolakan (RH-6). Penggantian hour meter dicatat sebagai offset (RH-7). Koreksi memicu worker menghitung ulang PMS berbasis jam untuk periode terdampak.

### Audit append-only dan tanpa hapus fisik

Setiap perubahan data penting menulis baris audit: siapa, kapan, nilai lama, nilai baru, sumber. Data hanya dinonaktifkan atau diarsipkan (ST-1, ST-2).

### Status turunan dihitung saat dibaca

Flag purifier (OV-3), status PMS (PM-5), dan angka dashboard dihitung lewat query. Cache atau materialized view hanya bila terukur lambat.

### Penguncian bulan

Bulan yang ditutup terkunci. Perubahan hanya oleh admin sistem dengan alasan wajib, tercatat di audit (ST-3). Ditunda pasca-MVP.

### Notifikasi lewat worker terjadwal

MVP: notifikasi di dalam aplikasi untuk laporan harian. PMS Engine dan Deck memakai status due yang dihitung saat dibaca. Target: pengingat PMS overdue dan flag purifier; kanal utama WhatsApp (menunggu keputusan budget), web push sebagai cadangan (DR-8).

## Peran dan akses

| Peran | Boleh | Batas |
| --- | --- | --- |
| KKM | Isi dan edit Daily Report, centang PMS, lampirkan foto | Hanya kapal yang ditugaskan |
| Admin kantor | Lengkapi RH, input OVMS, verifikasi laporan, catat PMS di luar Daily Report, dashboard semua kapal | Tidak mengubah bulan terkunci |
| Technical team | Unggah dan isi WDR, kelola event downtime | Tidak mengubah master data |
| Admin sistem (usulan) | Kelola master, template PMS, akun, kunci dan buka bulan dengan alasan | Semua aksi masuk audit |

Di MVP: peran hanya `admin` dan `kkm`; foto, OVMS, WDR, dashboard, dan penguncian bulan belum ada. Lihat [mvp.md](mvp.md).

## Deployment (usulan awal)

**MVP:** server Go, worker Go, PostgreSQL. Satu image, perintah berbeda. Tanpa Redis.

**Target:** satu VM dengan Docker Compose: reverse proxy, server Go, worker Go, PostgreSQL, Redis. Staging dan production terpisah. Backup harian database dan object storage ke lokasi berbeda. Prosedur pemulihan diuji lewat restore ke staging sebelum go-live. Lokasi hosting belum diputuskan (lihat open-questions).
