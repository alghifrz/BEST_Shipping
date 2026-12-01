> **Catatan:** dokumen ini adalah backlog penuh (pasca-MVP). Yang dikerjakan sekarang hanya scope di [mvp.md](mvp.md). Item di bawah yang tidak ada di MVP ditunda.

# Backlog awal (agile)

Prioritas, bukan jadwal. Pecah per vertical slice: satu kemampuan yang berfungsi dari UI sampai database. Estimasi dan sprint ditetapkan tim.

## Sprint 0: fondasi

- [ ] Kerangka repo: `cmd/server`, `cmd/worker`, `internal/*`, `web`, `migrations`.
- [ ] Docker Compose lokal: PostgreSQL, Redis, object storage (MinIO), server, worker.
- [ ] CI: lint, test, build.
- [ ] Migrasi dasar dan alat migrasi.
- [ ] `platform`: config, logging, koneksi DB, storage, queue.
- [ ] Auth, peran (KKM, admin kantor, technical team, admin sistem), pembatasan KKM per kapal.
- [ ] Modul `audit` (append-only) dan helper untuk service.
- [ ] Kerangka React: routing, API client, PWA dasar.
- [ ] Data dummy dan seed (tanpa data asli BEST).

## Epic 1: master data (MD-1 sampai MD-5)

- [ ] Master kapal dan nama baku.
- [ ] Konfigurasi mesin per kapal.
- [ ] Penanda purifier dan tanggal pasang.
- [ ] Impor List Tugboat & Barge (dengan data dummy untuk dev).

## Epic 2: Daily Report dan RH (slice pertama)

- [ ] Slice 1: KKM login, isi Daily Report minimal dengan RH, simpan, muncul di web admin. (DR-1, DR-2, DR-4, RH-1)
- [ ] Checklist 9 item dengan remarks wajib. (DR-2)
- [ ] Status RH dan "Tidak terbaca" tetap diterima. (RH-2, RH-3)
- [ ] Halaman "RH perlu dilengkapi" dan koreksi kantor. (RH-4, RH-5)
- [ ] Validasi RH dengan peringatan. (RH-6)
- [ ] Draft offline dan kirim idempotent. (DR-7)
- [ ] Foto bukti terkompres. (DR-5)
- [ ] Alur status laporan dan verifikasi. (DR-6)

## Epic 3: PMS

- [x] Template PMS Engine (bukan Deck), seed + vessel_equipment. (PM-1 Engine, PM-7 sebagian; ADR-0012)
- [x] Jatuh tempo kalender dan jam (due on read, tanpa UI). (PM-2, PM-5)
- [x] UI/API eksekusi dan tampilan status Engine untuk KKM, dikelompokkan per peralatan dan interval.
- [x] PMS Deck: 21 kategori, 84 pekerjaan eksternal, interval kalender, dan checklist KKM.
- [ ] Ganti job bulanan ke notifikasi ringkasan due Engine. (ADR-0012)
- [x] Template PMS Deck berlaku untuk semua kapal melalui importer eksternal. (MD-4, PM-1 Deck)
- [ ] Centang di Daily Report mencatat selesai. (DR-3, PM-3)
- [ ] Matriks PMS per kapal per bulan. (PM-4)
- [ ] Perawatan di luar Daily Report + foto. (PM-6)
- [ ] Rekap kepatuhan PMS. (PM-8)

## Epic 4: OVMS Purifier (menunggu Q-2)

- [ ] Grid input RH purifier dan Position. (OV-1)
- [ ] Flag merah dan kuning, note otomatis. (OV-3, OV-4)
- [ ] Catatan manual per bulan. (OV-5)
- [ ] Impor paste dari Excel atau CSV. (OV-7)

## Epic 5: WDR dan downtime (menunggu Q-3, Q-5)

- [ ] Unggah WDR, versi file, pencarian. (WD-1, WD-3, WD-5)
- [ ] Form data inti WDR. (WD-2)
- [ ] Event downtime dan keterkaitan WDR. (WD-4)

## Epic 6: dashboard dan rekap

- [ ] Ringkasan Armada.
- [ ] Dashboard Kepatuhan, RH, Checklist dan Temuan, PMS, OVMS, Downtime.
- [ ] Filter dan perbandingan bulan, tahun, kapal vs armada.
- [ ] Export Excel dan PDF, rekap bulanan.

## Epic 7: operasional

- [ ] Penguncian bulan. (ST-3)
- [ ] Backup harian dan uji restore. (ST-4)
- [ ] Notifikasi (menunggu Q-6). (DR-8)
- [ ] Monitoring ruang storage. (ST-6)

## Definition of Done

- Slice berfungsi end-to-end dan terhubung ke ID kebutuhan.
- Test lulus (unit untuk aturan domain, integrasi untuk query SQL penting).
- Audit log tertulis untuk perubahan data penting.
- Tidak ada data asli BEST. Tidak ada hapus fisik.
- Dokumen terkait (`domain-rules.md`, `open-questions.md`, ADR) diperbarui bila ada perubahan keputusan.
