---
name: add-go-module
description: Tambah modul Go baru di internal/ dengan batas modul yang benar (service, repository, handler, audit). Pakai saat membuat modul baru atau memecah modul yang membesar.
---

# Tambah modul Go

Modul adalah package di `internal/<nama>` dan hanya dipanggil lewat interface service-nya.

## Langkah

1. **Pastikan perlu modul baru.** Daftar modul saat ini: `master`, `dailyreport`, `rh`, `pms`, `ovms`, `downtime`, `wdr`, `dashboard`, `audit`, `notify`, `platform`. Jika fungsinya masuk ke modul yang ada, perluas modul itu. Modul baru butuh ADR (skill `write-adr`).
2. **Buat struktur.**

```text
internal/<nama>/
  model.go        tipe domain
  service.go      interface publik dan aturan bisnis
  repository.go   akses data (sqlc)
  http.go         handler HTTP tipis
  service_test.go
```

3. **Definisikan interface publik** di `service.go`. Modul lain hanya mengimpor interface ini, tidak tipe repository atau tabel.
4. **Akses data.** Query hanya ke tabel milik modul ini. Butuh data modul lain: panggil service modul itu.
5. **Transaksi.** Service menerima `context.Context` dan bekerja dalam transaksi yang dibawa dari pemanggil bila operasi lintas modul.
6. **Audit.** Setiap perubahan data penting memanggil `audit.Record` dalam transaksi yang sama.
7. **Registrasi.** Daftarkan modul di `cmd/server` (rute) dan, bila punya job, di `cmd/worker`.
8. **Test.** Unit untuk aturan domain, integrasi untuk query penting.
9. **Dokumentasi.** Tambahkan modul ke `docs/knowledge/architecture.md` dan ADR bila arsitektur berubah.

## Larangan

- Jangan membaca atau menulis tabel modul lain.
- Jangan membuat import melingkar. Ekstrak interface kecil atau pakai event internal.
- Hanya `dashboard` yang boleh query lintas tabel (baca saja).
- `platform` tidak boleh bergantung pada modul domain.
