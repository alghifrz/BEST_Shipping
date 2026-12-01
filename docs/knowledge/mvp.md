# MVP

Tujuan: membuktikan alur inti dengan KKM sungguhan dan dipresentasikan ke tim Raditya (BEST). KKM mengisi daily check dari HP, data tersimpan, admin memantau laporan dan mengelola akun KKM, dan sistem memiliki PMS Engine serta Deck berbasis kategori, interval, dan eksekusi.

Scope ini sudah disetujui Raditya dan diperluas untuk PMS Engine (ADR-0012). Budget terbatas, jadi MVP dipakai sebagai bahan presentasi sebelum fitur lain didanai.

Semua yang tidak ada di dokumen ini ditunda ke pasca-MVP (lihat "Di luar MVP"). Jangan membangunnya, walau ada di `requirements.md`.

## Dalam MVP

| Area | Termasuk | Catatan |
| --- | --- | --- |
| Login | Login dengan username dan password, sesi berbasis cookie, logout. Dua peran: `admin` dan `kkm`. | Tiga akun awal lewat seed: 1 admin dan 2 KKM. Tanpa registrasi mandiri. |
| Daily Report (KKM) | Form harian untuk kapal milik KKM: tanggal, pemeriksa, 9 item checklist (Baik / Kurang Baik, remarks wajib bila Kurang Baik), status ME / AE / Steering, status operasional (Bisa berlayar / Perlu pemeriksaan / Tidak bisa berlayar), remarks umum, dan RH ME P/S dan AE 1-3 sebagai angka opsional. | Mobile-first. Satu laporan per kapal per hari; kirim ulang di hari yang sama = edit laporan itu (DR-4). RH hanya angka, tanpa ledger atau validasi lanjutan. |
| Penyimpanan | Laporan tersimpan di PostgreSQL. KKM bisa melihat riwayat laporannya sendiri. | Tanpa hapus fisik. |
| PMS Engine | Tujuh jenis template untuk 15 kategori peralatan Engine, tugas harian/mingguan/bulanan/2 bulanan/jam, `vessel_equipment` per kapal, eksekusi append-only, dan status jatuh tempo dihitung saat dibaca. | KKM memilih kategori, melihat status, dan mencatat pekerjaan selesai. Seed demo KAPAL A/B/C. Lihat ADR-0012. |
| PMS Deck | Dua puluh satu kategori dan 84 pekerjaan dengan interval harian sampai tahunan. | Data asli diimpor dari luar Git. KKM memilih kategori dan mencentang pekerjaan. Checklist bulanan lama tidak lagi dibuat. Lihat ADR-0013. |
| Admin: monitoring | Daftar laporan harian semua kapal dengan filter tanggal, kapal, dan status; detail laporan; daftar kapal yang belum lapor hari ini; status checklist PMS bulan berjalan per kapal dan detailnya. | Hanya baca. Tanpa dashboard grafik. |
| Admin: kelola akun | Buat, ubah, nonaktifkan akun KKM; reset password; tentukan kapal yang dipegang KKM. | Kapal dikelola sederhana (nama, aktif) agar bisa ditugaskan. |
| Jejak audit minimal | Pembuatan dan perubahan akun, pengiriman dan edit laporan, checklist PMS, serta perubahan template/peralatan/eksekusi Engine tercatat di tabel audit. | Murah dibuat sekarang, mahal ditambahkan belakangan. |
| Data demo | Seed data dummy untuk presentasi: akun, kapal, beberapa laporan harian, checklist PMS bulan berjalan, dan template/peralatan Engine. | Teks template Engine dari sumber BEST hanya di satu file seed (`TODO(Q-8, Q-15)`). |

## Di luar MVP

Ditunda sampai MVP dipresentasikan dan didanai:

- Ledger RH, status RH, koreksi kantor, halaman "RH perlu dilengkapi" (RH-2 sampai RH-7).
- Matriks PMS lintas bulan; centang PMS di Daily Report; rekap kepatuhan; UI edit template (PM-3, PM-4, PM-6, PM-8, DR-3).
- Pengingat susulan untuk checklist PMS yang belum diisi.
- Perubahan kode job bulanan ke notifikasi ringkasan due Engine (sudah diputuskan di ADR-0012; dikerjakan di prompt terpisah).
- OVMS Purifier (OV-1 sampai OV-8).
- Downtime Analysis dan Arsip WDR (WD-1 sampai WD-7).
- Dashboard grafik, perbandingan periode, export Excel dan PDF.
- Foto bukti dan object storage (DR-5) — kecuali yang sudah masuk slice foto terpisah.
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
5. KKM membuka PMS Engine atau Deck, memilih kategori, dan mencentang pekerjaan yang selesai. Batas berikutnya dihitung saat dibaca.
6. Admin melihat status checklist PMS per kapal untuk bulan berjalan.
7. Data Engine (template, peralatan, eksekusi) tersedia di database; status jatuh tempo dihitung saat dibaca lewat service `pms`.

## Data minimal

ERD lengkap masih ditunda. Untuk MVP cukup tabel berikut (rincian dirancang saat slice dikerjakan):

| Tabel | Isi |
| --- | --- |
| `users` | username, hash password, nama, peran, aktif. |
| `vessels` | nama baku kapal, aktif. |
| `user_vessels` | KKM dan kapal yang dipegang (banyak-ke-banyak agar tumbuh tanpa migrasi besar; MVP satu kapal per KKM). |
| `daily_reports` | kapal, tanggal, pemeriksa, status operasional, status ME / AE / Steering, remarks, RH opsional, status laporan, waktu kirim. Unik (vessel_id, report_date). |
| `daily_report_items` | laporan, item checklist, nilai Baik / Kurang Baik, remarks. |
| `pms_monthly_task_templates` | daftar pekerjaan checklist bulanan (engine/deck): kode, nama, urutan, aktif. Di-seed. |
| `pms_checklists` | kapal, periode (tahun-bulan), status (dibuat, sebagian, terkirim), waktu dibuat dan terkirim. Unik (vessel_id, period, department). |
| `pms_checklist_items` | checklist, salinan nama pekerjaan, status (belum / sudah), tanggal dikerjakan, catatan. |
| `pms_equipment_types` | kode jenis peralatan Engine (MAIN_ENGINE, GEAR_BOX, …). |
| `pms_task_templates` | template tugas Engine: jenis, judul, interval, advisory, urutan, aktif. |
| `vessel_equipment` | instance peralatan per kapal (label, posisi, RH source, aktif). |
| `pms_executions` | eksekusi tugas (append-only; void lewat voided_at). |
| `notifications` | penerima, jenis (`pms_monthly`), referensi ke checklist, isi, periode, dibaca atau belum. Unik (penerima, jenis, periode, department) agar scheduler idempotent. |
| `audit_log` | siapa, kapan, aksi, entitas, nilai lama dan baru. |

## Kriteria selesai MVP

- [x] Tiga akun (1 admin, 2 KKM) bisa login; KKM hanya melihat dan mengisi kapalnya sendiri. *(pembatasan kapal per KKM di-enforce saat slice Daily Report)*
- [ ] KKM bisa mengirim Daily Report lengkap dari HP, dan mengirim ulang di hari yang sama mengedit laporan yang sama.
- [ ] Item "Kurang Baik" tanpa remarks ditolak dengan pesan berbahasa Indonesia.
- [ ] Admin bisa melihat, memfilter, dan membuka detail laporan; kapal yang belum lapor hari ini terlihat.
- [ ] Admin bisa membuat, mengubah, menonaktifkan akun KKM, reset password, dan menugaskan kapal.
- [ ] Scheduler membuat satu checklist PMS dan satu notifikasi per KKM per bulan, dan aman dijalankan ulang tanpa duplikat.
- [ ] KKM bisa membuka checklist PMS dari notifikasi, mengisinya, dan mengirimnya; admin melihat statusnya per kapal.
- [ ] Model PMS Engine ter-seed (template + vessel_equipment); aturan jatuh tempo lulus tes unit; audit untuk template/peralatan/eksekusi.
- [ ] KKM dapat membuka 15 kategori PMS Engine, melihat tugas per interval, dan mencatat pekerjaan selesai dengan RH untuk tugas berbasis jam.
- [ ] KKM dapat membuka 21 kategori PMS Deck dan mencatat 84 pekerjaan sesuai interval kalender.
- [ ] Perubahan akun, laporan, dan checklist PMS tercatat di audit.
- [ ] Data demo dummy siap untuk presentasi ke tim Raditya, dan satu KKM sungguhan bisa mencoba di staging.
- [ ] Tidak ada data asli BEST di repo kecuali satu file seed Engine dengan `TODO(Q-8, Q-15)`.

## Asumsi (koreksi bila keliru)

1. "Daftar yang harus diisi" di notifikasi PMS diartikan sebagai checklist pekerjaan PMS bulanan yang diisi KKM di aplikasi (sudah dikerjakan atau belum, tanggal, catatan), sampai diganti ringkasan due Engine.
2. Template Engine satu daftar per jenis peralatan untuk semua kapal demo; instance per kapal di `vessel_equipment` (AE No.3 opsional). Isi teks sumber BEST hanya di file seed dengan catatan NDA (Q-8, Q-15).
3. Notifikasi dan checklist bulanan masih dibuat tanggal 1 tiap bulan pukul 08:00 WIB. Tidak ada pengingat susulan.
4. Kanal notifikasi MVP hanya di dalam aplikasi karena budget WhatsApp belum diputuskan.
5. Satu KKM memegang satu kapal.
6. Aturan jatuh tempo Engine: interval kalender bergulir dari pemeriksaan terakhir (Q-16, Q-18), ambang SEGERA 10% (Q-17), dan baseline kosong bukan lewat (Q-19).
