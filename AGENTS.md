# AGENTS.md

Instruksi untuk AI coding agent (Cursor dan sejenisnya) yang bekerja di repo ini. Baca file ini dan [PROJECT_CONTEXT.md](PROJECT_CONTEXT.md) sebelum mengubah kode.

## Ringkasan proyek

Sistem monitoring teknik armada tugboat BEST Shipping Lines. Go modular monolith, PostgreSQL, React (PWA untuk KKM). Lihat [docs/knowledge/architecture.md](docs/knowledge/architecture.md).

## Scope saat ini: MVP

Hanya bangun yang ada di [docs/knowledge/mvp.md](docs/knowledge/mvp.md): login (3 akun), Daily Report KKM, penyimpanan, checklist PMS bulanan (dibuat scheduler, diisi KKM, dipantau admin) dengan notifikasi di dalam aplikasi, serta monitoring laporan dan manajemen akun KKM oleh admin. RH ledger, PMS, OVMS, downtime, WDR, dashboard, foto, offline penuh, WhatsApp, dan Redis ditunda. Rule `.cursor/rules/05-mvp-scope.mdc` menang bila bertentangan dengan dokumen lain soal apa yang dikerjakan sekarang.

## Desain

UI mengikuti [docs/knowledge/design-system.md](docs/knowledge/design-system.md) (gaya Apple, token CSS di `web/src/styles/`). Pakai token dan kelas yang ada; jangan menulis warna atau ukuran mentah. Rule: `.cursor/rules/45-design-system.mdc`.

## Urutan kerja yang diharapkan

1. Pahami tugas. Cari ID kebutuhan terkait di [docs/knowledge/requirements.md](docs/knowledge/requirements.md) (mis. RH-5, DR-4).
2. Baca aturan domain di [docs/knowledge/domain-rules.md](docs/knowledge/domain-rules.md) bila menyentuh RH, PMS, OVMS, WDR, atau downtime.
3. Kerjakan sebagai vertical slice kecil: migrasi, query, service, handler, UI, dan test untuk satu kemampuan, bukan satu lapisan penuh.
4. Jalankan test dan linter sebelum menyatakan selesai.
5. Jika ada keputusan arsitektur baru, tulis ADR di `docs/knowledge/adr/` (skill `write-adr`).

## Aturan keras

- Jangan menambahkan data asli BEST ke repo, contoh, fixture, atau test. Pakai data dummy (mis. `TB. KAPAL A`).
- Jangan menghapus data secara fisik. Gunakan soft delete atau status nonaktif.
- Setiap perubahan data penting wajib menulis audit log lewat modul `audit`, dari lapisan service.
- Nilai RH dari kapal tidak boleh ditimpa. Koreksi kantor adalah baris baru di ledger RH.
- Modul tidak boleh membaca tabel milik modul lain. Panggil service modul tersebut.
- Jangan membuat tabel hasil turunan (flag purifier, status PMS) yang menyimpan nilai basi. Hitung saat dibaca.
- Jangan menambah dependensi besar tanpa alasan tertulis. Utamakan stdlib dan library yang sudah dipakai.
- Jangan menebak aturan bisnis yang tercantum di [docs/knowledge/open-questions.md](docs/knowledge/open-questions.md). Tulis asumsi secara eksplisit atau tanyakan.

## Konvensi

- Bahasa kode: Inggris (identifier, komentar, commit). Bahasa UI dan dokumen: Indonesia.
- Zona waktu bisnis: WIB (`Asia/Jakarta`). Simpan timestamp UTC di database, tampilkan WIB.
- Commit: Conventional Commits (`feat(rh): add correction ledger`).
- Perubahan kecil dan bisa direview. Satu PR, satu slice.

## Skills yang tersedia

Lihat `.cursor/skills/`:

- `vertical-slice`: memecah dan mengerjakan satu slice end-to-end.
- `add-go-module`: menambah modul Go baru dengan batas yang benar.
- `add-migration`: menambah migrasi database aman.
- `write-adr`: menulis Architecture Decision Record.

## Rules

Aturan Cursor ada di `.cursor/rules/`. Ringkasnya: arsitektur, Go, SQL, React, aturan domain, keamanan dan privasi, alur agile, dan testing.
