---
name: vertical-slice
description: Pecah dan kerjakan satu fitur BEST Fleet Monitoring sebagai vertical slice end-to-end (migrasi, query, service, handler, UI, test, audit). Pakai saat memulai fitur atau item backlog baru.
---

# Vertical slice

Kerjakan satu kemampuan yang berfungsi dari UI sampai database, bukan satu lapisan penuh.

## Langkah

1. **Tentukan slice.** Tulis satu kalimat: siapa melakukan apa, hasilnya apa. Tautkan ID kebutuhan dari `docs/knowledge/requirements.md` (mis. DR-4, RH-5).
2. **Cek pertanyaan terbuka.** Baca `docs/knowledge/open-questions.md`. Jika slice bergantung pada Q-x yang belum terjawab, kecilkan slice ke bagian yang tidak bergantung dan tandai sisanya `TODO(Q-x)`.
3. **Baca aturan domain.** `docs/knowledge/domain-rules.md` untuk modul yang disentuh.
4. **Rancang data.** Tabel atau kolom baru (skill `add-migration`), constraint di database, dan apakah perlu ditulis ke audit.
5. **Query.** Tulis query SQL dan generate kode sqlc. Nilai turunan dihitung saat dibaca, tidak disimpan.
6. **Service.** Aturan bisnis di service modul. Transaksi bila menulis lebih dari satu tabel atau memanggil modul lain. Panggil `audit` dalam transaksi yang sama.
7. **Handler HTTP.** Tipis: parse, panggil service, tulis respons. Otorisasi di server (KKM hanya kapalnya).
8. **UI.** Form atau halaman React yang memakai endpoint itu. Teks bahasa Indonesia. Untuk KKM: mobile-first, tahan sinyal lemah.
9. **Test.** Unit untuk aturan domain (table-driven), integrasi untuk query SQL penting, uji otorisasi dan audit. Data dummy saja.
10. **Selesai.** Jalankan format, lint, dan test. Perbarui `docs/knowledge/backlog.md` dan dokumen yang terdampak.

## Pemeriksaan sebelum menyatakan selesai

- Slice berjalan end-to-end, bukan hanya backend atau hanya UI.
- Tidak ada hapus fisik; nilai asli kapal tidak tertimpa.
- Perubahan data penting tercatat di audit.
- Tidak ada data asli BEST di kode, fixture, atau seed.
- Asumsi yang diambil tertulis di PR.

## Slice pertama yang disarankan

KKM login, isi Daily Report minimal dengan RH, data tersimpan, lalu muncul di web admin (DR-1, DR-2, DR-4, RH-1).
