# Ringkasan kebutuhan

Diringkas dari brief BEST, Bab 4. Prioritas: Wajib (harus ada saat go-live), Sebaiknya (boleh fase berikutnya), Opsional. Gunakan ID ini di commit, PR, dan test.

## 4.1 Master data dan akun

| ID | Kebutuhan | Prioritas |
| --- | --- | --- |
| MD-1 | Master kapal: ID unik, nama standar, tongkang digandeng (dapat berubah), perusahaan (BEST, ESL, BDM, JBC), PIC, spesifikasi mesin, status aktif. Diimpor dari List Tugboat & Barge. | Wajib |
| MD-2 | Konfigurasi mesin per kapal (ME P/S, AE 1-3, gearbox); merek berbeda (Yanmar, Cummins, Caterpillar). | Wajib |
| MD-3 | Penanda punya purifier (Y/N) dan tanggal pasang. | Wajib |
| MD-4 | Template PMS Engine dan Deck dapat dikelola admin, disalin ke tiap kapal, disesuaikan per kapal. | Wajib |
| MD-5 | Penyeragaman nama kapal antar modul. | Wajib |

## 4.2 Daily Report

| ID | Kebutuhan | Prioritas |
| --- | --- | --- |
| DR-1 | Form mobile-first; tanggal, kapal, waktu (WIB) terisi otomatis, waktu dapat diubah. | Wajib |
| DR-2 | Isian: pemeriksa, 9 item checklist (Baik / Kurang Baik, remarks wajib bila Kurang Baik), status ME / AE / Steering, status bisa berlayar, remarks umum, status tindak lanjut. | Wajib |
| DR-3 | Tugas PMS jatuh tempo hari itu muncul di form yang sama untuk dicentang. Tidak ada form PMS terpisah untuk KKM. | Wajib |
| DR-4 | Satu laporan per kapal per hari; jika ada, edit laporan yang sama. Setiap perubahan tercatat. | Wajib |
| DR-5 | Lampiran foto per item atau tugas PMS, dikompres otomatis. | Sebaiknya |
| DR-6 | Status laporan: Draft, Terkirim, Diverifikasi kantor. Verifikasi tidak menghalangi pengiriman. | Sebaiknya |
| DR-7 | Bisa dipakai dengan sinyal lemah: draft tersimpan di perangkat, terkirim otomatis saat koneksi ada. | Wajib |
| DR-8 | Pengingat otomatis untuk KKM yang belum mengirim, dan rekap kapal belum lapor untuk kantor. | Sebaiknya |

## 4.3 Running Hours

| ID | Kebutuhan | Prioritas |
| --- | --- | --- |
| RH-1 | RH kumulatif per mesin: ME (P), ME (S), AE (P), AE (S), AE (3). Hanya angka. | Wajib |
| RH-2 | Status RH: Terbaca, Tidak terbaca (macet / error / mesin tidak ada), Dikoreksi kantor (sumber OVMS), Estimasi sementara. | Wajib |
| RH-3 | Laporan dengan RH "Tidak terbaca" tetap diterima dan dihitung sebagai laporan masuk. | Wajib |
| RH-4 | Halaman "RH perlu dilengkapi" untuk admin kantor dengan form singkat. | Wajib |
| RH-5 | Koreksi kantor menyimpan sumber, pengisi, waktu; nilai asli kapal tidak dihapus; PMS dan dashboard dihitung ulang untuk periode terdampak. | Wajib |
| RH-6 | Validasi: tidak turun dari hari sebelumnya, tidak lebih dari 24 jam per hari per mesin. Peringatan dan konfirmasi, bukan penolakan. | Wajib |
| RH-7 | Penggantian hour meter dicatat sebagai offset. | Sebaiknya |

## 4.4 PMS Engine dan Deck

| ID | Kebutuhan | Prioritas | MVP |
| --- | --- | --- | --- |
| PM-1 | Semua interval. Engine: harian, mingguan, bulanan, 2 bulanan, 250/500/750/1000/1600 jam. Deck: harian, mingguan, 2 mingguan, bulanan, 3 bulanan, 6 bulanan, tahunan. | Wajib | Engine saja (ADR-0012); Deck ditunda |
| PM-2 | Jatuh tempo dihitung otomatis dari tanggal perawatan terakhir (kalender) atau RH saat perawatan terakhir (jam). | Wajib | Ya (due on read) |
| PM-3 | Centang di Daily Report otomatis tercatat selesai di PMS (tanggal, pelaksana, RH saat itu). | Wajib | Ditunda |
| PM-4 | Tampilan matriks PMS per kapal per bulan menyerupai Excel (baris pekerjaan, kolom tanggal, tanda V), bisa dicetak. | Sebaiknya | Ditunda |
| PM-5 | Status otomatis Normal / Segera jatuh tempo / Overdue; ambang "segera" dapat diatur. | Wajib | Ya (status Engine: SELESAI / BELUM / SEGERA / LEWAT / RH_BELUM_ADA / BELUM_ADA_BASELINE; ambang 10% = Q-17) |
| PM-6 | Admin kantor mencatat perawatan di luar Daily Report dengan bukti foto. | Sebaiknya | Ditunda (eksekusi tanpa foto/UI di slice data) |
| PM-7 | Gearbox, steering gear, pompa, purifier MDO, oil water separator, winch jangkar ikut template yang sama. | Wajib | Ya untuk Engine (jenis PUMP mencakup purifier/winch di seed); Deck ditunda |
| PM-8 | Rekap kepatuhan PMS per kapal, per PIC, per departemen (Engine vs Deck). | Wajib | Ditunda |

## 4.5 OVMS Purifier

| ID | Kebutuhan | Prioritas |
| --- | --- | --- |
| OV-1 | Admin kantor input per kapal per hari: RH purifier (jam:menit) dan Position (SL / STBY), tampilan grid cepat seperti Excel. | Wajib |
| OV-2 | Penanggalan mengikuti periode OVMS 10:00-10:00. Aturan pemetaan ke tanggal kalender disepakati (belum tersedia di dokumen). | Wajib |
| OV-3 | Flag otomatis. MERAH: Position SL, RH 0:00, kapal punya purifier. KUNING: SL tetapi RH kosong. STBY tidak di-flag. | Wajib |
| OV-4 | Note otomatis per kapal (jumlah hari dan daftar tanggal "tidak menggunakan purifier saat sailing"), ringkasan "Kapal perlu dicek" dan "Total hari purifier tidak dipakai". | Wajib |
| OV-5 | Catatan manual per kapal per bulan. | Wajib |
| OV-6 | Tidak menduplikasi sheet tiap bulan; bulan baru muncul otomatis, bulan lama tetap bisa dibuka. | Wajib |
| OV-7 | Impor cepat (paste dari Excel atau CSV). | Sebaiknya |
| OV-8 | Saran Position otomatis dari perubahan RH ME, hanya usulan yang bisa disetujui atau diubah. | Opsional |

## 4.6 Downtime Analysis

Sesuai Excel (TB Master dan BG Master). Struktur belum terlihat; lihat open-questions.

## 4.7 Arsip WDR

| ID | Kebutuhan | Prioritas |
| --- | --- | --- |
| WD-1 | Unggah foto (JPG/PNG) atau PDF, banyak halaman, lewat HP maupun laptop. | Wajib |
| WD-2 | Data inti di form: nama kapal, nomor laporan (otomatis), deskripsi perbaikan, dilakukan oleh, tanggal dan jam mulai, target, selesai, durasi, bagian rusak, tempat perbaikan, tanggal permintaan dan terima parts, uraian, analisa kerusakan, saran perawatan, parts terpakai, dibuat oleh, diketahui oleh. | Wajib |
| WD-3 | Menu "Arsip WDR": cari berdasarkan kapal, tanggal, equipment, kata kunci, nomor WDR, pelaksana; pratinjau tanpa mengunduh. | Wajib |
| WD-4 | Setiap WDR terkait ke satu event downtime atau ditandai "tanpa downtime". | Wajib |
| WD-5 | File asli tidak boleh diubah atau dihapus; penggantian membuat versi baru. | Wajib |
| WD-6 | Status pemeriksaan: Diunggah, Dicek kantor (catatan), Disetujui. | Sebaiknya |
| WD-7 | Ekstraksi otomatis isi WDR dari foto (OCR), tetap diverifikasi manual. | Opsional |

## 4.8 Dashboard

Semua dashboard dapat difilter berdasarkan rentang tanggal, kapal, PIC, perusahaan, dan departemen. Wajib ada tampilan bulanan dan tahunan serta perbandingan bulan vs bulan, tahun vs tahun, kapal vs rata-rata armada. Dashboard: Kepatuhan Laporan, Running Hours, Checklist dan Temuan, PMS, OVMS Purifier, Downtime, Ringkasan Armada. Semua tabel dan grafik dapat diekspor ke Excel dan PDF. Rekap bulanan otomatis menyerupai "Monthly Recap" yang sekarang.

## 4.9 Penyimpanan dan riwayat

| ID | Kebutuhan | Prioritas |
| --- | --- | --- |
| ST-1 | Semua data permanen di basis data terpusat; tidak ada hapus fisik. | Wajib |
| ST-2 | Audit trail: siapa, kapan, nilai lama, nilai baru, sumber. | Wajib |
| ST-3 | Penguncian bulan; ubah hanya oleh admin dengan alasan. | Sebaiknya |
| ST-4 | Backup otomatis harian (database dan file) dan prosedur pemulihan terdokumentasi. | Wajib |
| ST-5 | Riwayat per kapal, bulan, tahun tanpa batas simpan, target minimal 5 tahun ke belakang. | Wajib |
| ST-6 | File (WDR, foto) terpisah dari data transaksi, dengan kuota dan monitoring ruang; foto dikompres. | Wajib |
