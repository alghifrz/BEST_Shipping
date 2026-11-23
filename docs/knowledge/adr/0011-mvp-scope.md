# ADR-0011: Scope MVP dan penundaan komponen

Status: Diputuskan
Tanggal: 2026-11-17

## Konteks

Arsitektur awal mencakup semua modul di brief (RH ledger, PMS, OVMS, downtime, WDR, dashboard, offline, notifikasi WhatsApp). Untuk menguji adopsi KKM sedini mungkin, tim memutuskan MVP kecil: login, Daily Report, penyimpanan, notifikasi PMS bulanan, dan monitoring serta manajemen akun oleh admin.

## Keputusan

- MVP hanya mencakup yang tercantum di `docs/knowledge/mvp.md`.
- Redis dan queue ditunda (ADR-0007 berlaku pasca-MVP). Scheduler bulanan berjalan di proses worker dan memakai PostgreSQL untuk menjamin satu notifikasi per penerima per bulan.
- Object storage ditunda (ADR-0008 berlaku saat foto dan WDR masuk).
- Notifikasi MVP hanya di dalam aplikasi. WhatsApp (ADR-0009) menunggu keputusan budget.
- RH di MVP hanya angka opsional di laporan, tanpa ledger. ADR-0003 berlaku saat fitur RH dikerjakan.
- PMS di MVP hanya checklist bulanan: scheduler membuat satu checklist per kapal per bulan dari satu template pekerjaan (di-seed) dan satu notifikasi per KKM; KKM mengisi dan mengirim, admin memantau statusnya. Interval lain, interval berbasis jam, template per kapal, matriks, dan centang di Daily Report ditunda.
- ADR lain (modular monolith, Go, React, PostgreSQL, audit dan soft delete, status turunan, offline-first) tetap berlaku sebagai arah, dan diterapkan seperlunya.

## Alasan

- Mempercepat umpan balik dari KKM nyata, yang merupakan risiko terbesar proyek.
- Mengurangi komponen yang dioperasikan: cukup server Go dan PostgreSQL.
- Menunda keputusan yang masih terbuka (Q-1, Q-2, Q-3, Q-6, Q-7) tanpa menghambat MVP.
- Budget terbatas: MVP dipresentasikan ke tim BEST dulu sebelum fitur lain didanai. Raditya sudah menyetujui scope ini.

## Konsekuensi

- Skema MVP harus bisa tumbuh ke fitur pasca-MVP tanpa menulis ulang, tetapi tanpa membangun fitur itu sekarang.
- Brief BEST lebih luas dari MVP. Raditya sudah menyetujui penundaan; tetap sebutkan fitur yang ditunda saat presentasi supaya tidak dibaca sebagai kekurangan.
- Kehilangan sinyal di kapal belum ditangani penuh (DR-7). Pengganti murah: draft form di `localStorage`.
- Scheduler di dalam proses harus aman bila proses restart atau berjalan ganda; idempotensi dijaga oleh constraint unik di database.
