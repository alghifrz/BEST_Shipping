# MVP

Tujuan: membuktikan alur inti dengan KKM sungguhan dan dipresentasikan ke tim Raditya (BEST). KKM mengisi daily check dari HP, data tersimpan, admin memantau laporan dan mengelola akun KKM, dan KKM menerima checklist PMS bulanan yang harus diisi.

Scope ini sudah disetujui Raditya. Budget terbatas, jadi MVP dipakai sebagai bahan presentasi sebelum fitur lain didanai.

Semua yang tidak ada di dokumen ini ditunda ke pasca-MVP (lihat "Di luar MVP"). Jangan membangunnya, walau ada di `requirements.md`.

## Dalam MVP

| Area | Termasuk | Catatan |
| --- | --- | --- |
| Login | Login dengan username dan password, sesi berbasis cookie, logout. Dua peran: `admin` dan `kkm`. | Tiga akun awal lewat seed: 1 admin dan 2 KKM. Tanpa registrasi mandiri. |
| Daily Report (KKM) | Form harian untuk kapal milik KKM: tanggal, pemeriksa, 9 item checklist (Baik / Kurang Baik, remarks wajib bila Kurang Baik), status ME / AE / Steering, status operasional (Bisa berlayar / Perlu pemeriksaan / Tidak bisa berlayar), remarks umum, dan RH ME P/S dan AE 1-3 sebagai angka opsional. | Mobile-first. Satu laporan per kapal per hari; kirim ulang di hari yang sama = edit laporan itu (DR-4). RH hanya angka, tanpa ledger atau validasi lanjutan. |
| Penyimpanan | Laporan tersimpan di PostgreSQL. KKM bisa melihat riwayat laporannya sendiri. | Tanpa hapus fisik. |
| Checklist PMS bulanan | Sekali sebulan, scheduler membuat checklist PMS untuk kapal setiap KKM aktif dari daftar pekerjaan PMS bulanan, dan mengirim notifikasi di dalam aplikasi. KKM membuka daftar itu, mengisi tiap pekerjaan (Sudah dikerjakan / Belum, tanggal pengerjaan, catatan), lalu mengirimnya. | Hanya interval bulanan. Daftar pekerjaan berasal dari satu template yang di-seed. Satu checklist per kapal per bulan. |
| Admin: monitoring | Daftar laporan harian semua kapal dengan filter tanggal, kapal, dan status; detail laporan; daftar kapal yang belum lapor hari ini; status checklist PMS bulan berjalan per kapal (belum dibuka, sebagian, selesai) dan detailnya. | Hanya baca. Tanpa dashboard grafik. |
| Admin: kelola akun | Buat, ubah, nonaktifkan akun KKM; reset password; tentukan kapal yang dipegang KKM. | Kapal dikelola sederhana (nama, aktif) agar bisa ditugaskan. |
| Jejak audit minimal | Pembuatan dan perubahan akun, pengiriman dan edit laporan, serta pengiriman checklist PMS tercatat di tabel audit. | Murah dibuat sekarang, mahal ditambahkan belakangan. |
| Data demo | Seed data dummy untuk presentasi: akun, kapal, beberapa laporan harian, dan satu checklist PMS bulan berjalan. | Bukan data asli BEST. |

## Di luar MVP

Ditunda sampai MVP dipresentasikan dan didanai:

- Ledger RH, status RH, koreksi kantor, halaman "RH perlu dilengkapi" (RH-2 sampai RH-7).
- PMS Engine dan Deck penuh: interval selain bulanan, interval berbasis jam, template per mesin dan per kapal, matriks PMS, centang PMS di Daily Report, rekap kepatuhan (PM-1 sampai PM-8, DR-3). Antarmuka admin untuk mengedit daftar pekerjaan PMS juga ditunda; di MVP daftar diisi lewat seed.
- Pengingat susulan untuk checklist PMS yang belum diisi.
- OVMS Purifier (OV-1 sampai OV-8).
- Downtime Analysis dan Arsip WDR (WD-1 sampai WD-7).
- Dashboard grafik, perbandingan periode, export Excel dan PDF.
- Foto bukti dan object storage (DR-5).
- PWA offline penuh dan kirim antrean (DR-7). Pengganti murah di MVP: draft form disimpan di `localStorage` perangkat bila mudah dibuat.
- Notifikasi WhatsApp dan web push (DR-8, Q-6).
- Redis dan queue (ADR-0007). Scheduler bulanan berjalan di dalam proses worker dan memakai database.
- Penguncian bulan, backup otomatis harian dan prosedur restore (ST-3, ST-4), kecuali backup database sederhana untuk staging.
- Impor data Excel lama (Q-4).

## Alur MVP

1. Admin membuat akun KKM dan menugaskan kapal.
2. KKM login dari HP, membuka form Daily Report untuk kapalnya, mengisi (termasuk RH bila ada), dan mengirim. Hari yang sama kirim lagi = edit.
3. Sistem menyimpan laporan dan menulis audit.
4. Admin login, melihat daftar laporan, kapal yang belum lapor, dan membuka detail laporan.
5. Tanggal 1 tiap bulan pukul 08:00 WIB, scheduler membuat checklist PMS bulanan untuk kapal tiap KKM aktif dan satu notifikasi per KKM. KKM membuka notifikasi, mengisi checklist, dan mengirimnya.
6. Admin melihat status checklist PMS per kapal untuk bulan berjalan.

## Data minimal

ERD lengkap masih ditunda. Untuk MVP cukup tabel berikut (rincian dirancang saat slice dikerjakan):

| Tabel | Isi |
| --- | --- |
| `users` | username, hash password, nama, peran, aktif. |
| `vessels` | nama baku kapal, aktif. |
| `user_vessels` | KKM dan kapal yang dipegang (banyak-ke-banyak agar tumbuh tanpa migrasi besar; MVP satu kapal per KKM). |
| `daily_reports` | kapal, tanggal, pemeriksa, status operasional, status ME / AE / Steering, remarks, RH opsional, status laporan, waktu kirim. Unik (vessel_id, report_date). |
| `daily_report_items` | laporan, item checklist, nilai Baik / Kurang Baik, remarks. |
| `pms_task_templates` | daftar pekerjaan PMS bulanan: kode, nama pekerjaan, urutan, aktif. Di-seed. |
| `pms_checklists` | kapal, periode (tahun-bulan), status (dibuat, sebagian, terkirim), waktu dibuat dan terkirim. Unik (vessel_id, period). |
| `pms_checklist_items` | checklist, salinan nama pekerjaan dari template saat dibuat, status (belum / sudah), tanggal dikerjakan, catatan. |
| `notifications` | penerima, jenis (`pms_monthly`), referensi ke checklist, isi, periode, dibaca atau belum. Unik (penerima, jenis, periode) agar scheduler idempotent. |
| `audit_log` | siapa, kapan, aksi, entitas, nilai lama dan baru. |

## Kriteria selesai MVP

- [x] Tiga akun (1 admin, 2 KKM) bisa login; KKM hanya melihat dan mengisi kapalnya sendiri. *(pembatasan kapal per KKM di-enforce saat slice Daily Report)*
- [ ] KKM bisa mengirim Daily Report lengkap dari HP, dan mengirim ulang di hari yang sama mengedit laporan yang sama.
- [ ] Item "Kurang Baik" tanpa remarks ditolak dengan pesan berbahasa Indonesia.
- [ ] Admin bisa melihat, memfilter, dan membuka detail laporan; kapal yang belum lapor hari ini terlihat.
- [ ] Admin bisa membuat, mengubah, menonaktifkan akun KKM, reset password, dan menugaskan kapal.
- [ ] Scheduler membuat satu checklist PMS dan satu notifikasi per KKM per bulan, dan aman dijalankan ulang tanpa duplikat.
- [ ] KKM bisa membuka checklist PMS dari notifikasi, mengisinya, dan mengirimnya; admin melihat statusnya per kapal.
- [ ] Perubahan akun, laporan, dan checklist PMS tercatat di audit.
- [ ] Data demo dummy siap untuk presentasi ke tim Raditya, dan satu KKM sungguhan bisa mencoba di staging.
- [ ] Tidak ada data asli BEST di repo.

## Asumsi (koreksi bila keliru)

1. "Daftar yang harus diisi" di notifikasi PMS diartikan sebagai checklist pekerjaan PMS bulanan yang diisi KKM di aplikasi (sudah dikerjakan atau belum, tanggal, catatan).
2. Daftar pekerjaan PMS bulanan adalah satu template untuk semua kapal di MVP. Isi sebenarnya (dari file PMS Engine BEST) menunggu NDA dan file anonim (Q-15); sampai itu, seed memakai pekerjaan dummy yang masuk akal.
3. Notifikasi dan checklist dibuat tanggal 1 tiap bulan pukul 08:00 WIB (dapat diubah lewat konfigurasi). Tidak ada pengingat susulan.
4. Kanal notifikasi MVP hanya di dalam aplikasi karena budget WhatsApp belum diputuskan.
5. Satu KKM memegang satu kapal.
