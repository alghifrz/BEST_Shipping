# Aturan domain

Aturan bisnis yang harus dipatuhi kode. Sumber: brief BEST. Jika kode bertentangan dengan dokumen ini, perbaiki salah satunya secara sadar dan catat di ADR atau PR.

## Kapal dan master

- Nama kapal dibakukan satu penulisan, mis. `TB. VOYAGER 8`. Jangan menyimpan variasi ("TB Voyager 8", "VOYAGER 8") sebagai entitas terpisah.
- Perusahaan: BEST, ESL, BDM, JBC. PIC dikelompokkan per grup (Zahri, Hadi, Mukarom, Rahmad).
- Konfigurasi mesin per kapal: ME P/S, AE 1 sampai 3, gearbox. Tidak semua kapal punya semua mesin.
- Kapal punya atau tidak punya purifier (dengan tanggal pasang). Kapal tanpa purifier tidak boleh di-flag.

## Daily Report

- Satu laporan per kapal per hari. Unik pada (vessel_id, report_date). Submit ulang adalah edit, bukan laporan baru.
- Pemeriksa: Chief Engineer, Captain, atau Technical.
- 10 item checklist (sesuai form LAPORAN CEK HARIAN PREVENTIVE MAINTENANCE): BBM (tanki, hose, pipa), oli (ME, AE, gearbox & powerpack), air pendingin (ME & AE), valve/kran (seachest, ME, AE, BBM), baterai/aki, mesin saat running, indikator panel mesin, sistem kemudi, kelistrikan, pump purifier. Nilai: Baik atau Kurang Baik. Remarks wajib bila Kurang Baik.
- Header laporan: nama tugboat, jam pengecekan, nama tongkang (opsional), tanggal. RH di form lapangan: ME/P, ME/S, AE/P, AE/S.
- Status operasional: Bisa berlayar, Perlu pemeriksaan, Tidak bisa berlayar.
- Item Kurang Baik atau status Tidak bisa berlayar menaikkan flag dan dapat membuat draft event downtime.
- Verifikasi kantor tidak menghalangi pengiriman. Alur status: Draft, Terkirim, Diverifikasi kantor.

## Running Hours

- RH kumulatif, hanya angka. Teks seperti "Macet" tidak boleh masuk kolom angka.
- Status per pencatatan: `read` (Terbaca dari kapal), `unreadable` (Tidak terbaca, alasan: macet, error, mesin tidak ada), `office_corrected` (Dikoreksi kantor, sumber OVMS), `estimate` (Estimasi sementara).
- Laporan dengan RH `unreadable` tetap diterima dan dihitung sebagai laporan masuk.
- RH adalah ledger append-only. Nilai efektif adalah baris valid terbaru. Nilai asli dari kapal tidak dihapus.
- Koreksi kantor menyimpan sumber (OVMS web), pengisi, dan waktu. Setelah koreksi, PMS berbasis jam dan dashboard dihitung ulang untuk periode terdampak.
- Validasi: RH tidak turun dari hari sebelumnya dan tidak lebih dari 24 jam per hari per mesin. Pelanggaran memunculkan peringatan dan konfirmasi, bukan penolakan mentah.
- Penggantian hour meter dicatat sebagai offset agar tren tidak rusak.

## PMS

- Interval Engine (MVP, ADR-0012): harian, mingguan, bulanan, 2 bulanan (`MONTHS`), dan berbasis jam (250, 500, 750, 1000, 1600).
- Interval Deck (MVP, ADR-0013): harian, mingguan, 2 mingguan (`WEEKS(2)`), bulanan, 3 bulanan, 6 bulanan, dan tahunan. Deck hanya tanggal, bukan RH.
- Jatuh tempo dihitung saat dibaca (tidak disimpan). Kalender bergulir dari pemeriksaan terakhir: harian +1 hari, mingguan +7 hari, `WEEKS(n)` +n×7 hari, bulanan +1 bulan, dan `MONTHS(n)` +n bulan. Jam: `rh_at_done` terakhir + interval, dibanding RH terkini dari sumber RH peralatan (Gear Box memakai RH Main Engine sisi yang sama).
- Status PMS MVP: `SELESAI`, `BELUM`, `SEGERA` (sisa ≤ 10% interval, Q-17), `LEWAT`, `RH_BELUM_ADA`, `BELUM_ADA_BASELINE` (belum eksekusi/baseline, bukan lewat, Q-19).
- Baris `is_advisory` bukan tugas dan dikecualikan dari perhitungan jatuh tempo. Daftar Engine saat ini tidak memiliki advisory; catatan pemeriksaan oli 750 jam adalah tugas wajib.
- Eksekusi append-only; koreksi = baris baru atau `voided_at`. Unik satu eksekusi aktif per tugas per tanggal.
- KKM hanya mencatat eksekusi untuk peralatan kapal yang ditugaskan. Checkbox dapat dicentang atau dibatalkan sebagai draft; perubahan satu kategori ditulis bersama saat "Simpan checklist" ditekan. Tugas berbasis jam mengambil RH terbaru dari Daily Report dan ditolak bila RH belum tersedia. Pembatalan data tersimpan memakai `voided_at` dan audit.
- Centang di Daily Report otomatis tercatat selesai (PM-3) **ditunda**. Matriks lintas bulan (PM-4) **ditunda**.
- Template Engine per jenis peralatan; instance per kapal di `vessel_equipment` (AE No.3 opsional). Gearbox, steering, pompa, purifier MDO, OWS, tanki, winch jangkar ikut model Engine.

## OVMS Purifier

- Input admin kantor per kapal per hari: RH purifier (format jam:menit) dan Position (SL = sailing, STBY = standby).
- Periode OVMS 10:00 sampai 10:00. Aturan pemetaan ke tanggal kalender belum final (lihat open-questions). Jangan menebak; isolasi aturan ini di satu fungsi yang mudah diganti.
- Flag MERAH: Position SL, RH purifier 0:00, dan kapal punya purifier.
- Flag KUNING: Position SL tetapi RH masih kosong.
- STBY tidak pernah di-flag.
- Flag dihitung dari data saat dibaca, tidak disimpan.
- Note otomatis per kapal: jumlah hari dan daftar tanggal "tidak menggunakan purifier saat sailing". Ringkasan "Kapal perlu dicek" dan "Total hari purifier tidak dipakai".
- Catatan manual per kapal per bulan.

## WDR dan downtime

- WDR terdiri dari file (JPG, PNG, PDF; banyak halaman) dan data inti terstruktur. Nomor WDR dibuat otomatis oleh sistem (format belum diputuskan).
- Setiap WDR terkait ke satu event downtime, atau ditandai "tanpa downtime".
- File asli tidak boleh diubah atau dihapus. Penggantian membuat versi baru, versi lama tetap tersimpan.
- Status pemeriksaan WDR: Diunggah, Dicek kantor, Disetujui.
- Struktur downtime mengikuti Excel (TB Master dan BG Master). Belum dimodelkan.

## Penyimpanan, audit, dan penguncian

- Tidak ada hapus fisik. Hanya nonaktif atau arsip.
- Audit trail: siapa, kapan, nilai lama, nilai baru, sumber (kapal atau kantor-OVMS).
- Bulan yang ditutup terkunci. Perubahan hanya oleh admin sistem dengan alasan tercatat.
- File besar (WDR, foto) di object storage, terpisah dari data transaksi. Foto dikompres.
- Riwayat dapat dibuka per kapal, bulan, dan tahun, minimal 5 tahun ke belakang.

## Waktu

- Zona bisnis WIB (`Asia/Jakarta`). Simpan UTC, tampilkan WIB.
- "Hari" laporan adalah tanggal kalender WIB. Pengecualian hanya periode OVMS 10:00-10:00.
