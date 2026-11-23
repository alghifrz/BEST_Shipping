# ADR-0004: Audit append-only dan soft delete

Status: Diputuskan
Tanggal: 2026-11-13

## Konteks

Brief mewajibkan tidak ada hapus fisik (ST-1) dan audit trail berisi siapa, kapan, nilai lama, nilai baru, dan sumber (ST-2). Penguncian bulan juga membutuhkan jejak perubahan (ST-3).

## Keputusan

- Semua perubahan data penting menulis baris di tabel audit (append-only) dari lapisan service.
- Data tidak dihapus fisik; gunakan status nonaktif atau arsip.
- Pengguna aplikasi tidak punya hak DELETE pada tabel audit maupun tabel data inti.

## Alasan

Audit dari lapisan service menjamin semua jalur (HTTP, worker, impor) tercatat. Audit di handler HTTP bisa terlewat.

## Konsekuensi

- Setiap service yang mengubah data wajib memanggil modul `audit` dalam transaksi yang sama.
- Query data aktif harus menyaring status nonaktif; sediakan helper agar tidak lupa.
