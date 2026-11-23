# ADR-0008: Object storage terpisah dari database

Status: Diputuskan
Tanggal: 2026-11-13

## Konteks

Foto bukti dan file WDR (JPG, PNG, PDF, banyak halaman) berukuran besar dan harus tersimpan permanen. Brief meminta penyimpanan file terpisah dari data transaksi dengan kuota dan monitoring (ST-6), serta file asli tidak boleh diubah (WD-5).

## Keputusan

Object storage S3-compatible (S3, Cloudflare R2, atau MinIO). Database hanya menyimpan metadata, checksum, dan versi file.

## Alasan

- Database tetap ringan dan backup lebih cepat.
- Versi file dan checksum memudahkan pembuktian file asli tidak berubah.

## Konsekuensi

- Penggantian file membuat objek dan baris versi baru; versi lama tidak dihapus.
- Perlu backup object storage terpisah dan pemantauan ruang.
- Akses file lewat URL bertanda tangan berumur pendek; tidak ada bucket publik.
