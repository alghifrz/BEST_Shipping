# ADR-0006: Offline-first dan pengiriman idempotent

Status: Diputuskan
Tanggal: 2026-11-13

## Konteks

Kapal sering bersinyal lemah (DR-7). KKM tidak boleh kehilangan isian. Pengiriman ulang dari sinyal putus-putus tidak boleh membuat laporan dobel (DR-4).

## Keputusan

- PWA menyimpan draft di IndexedDB dan mengirim otomatis saat koneksi tersedia (service worker).
- Server memakai upsert pada kunci unik (vessel_id, report_date). Pengiriman ulang adalah edit laporan yang sama.
- Foto dikompres di perangkat dan diunggah terpisah dari laporan, agar foto yang lambat tidak menahan laporan.

## Alasan

Satu codebase PWA tanpa app store, dan idempotensi di server membuat retry aman.

## Konsekuensi

- Klien dan server harus sepakat soal format kunci dan versi draft.
- Perlu strategi konflik bila laporan diedit di dua perangkat (usulan awal: perubahan terbaru menang, tercatat di audit).
- Uji dengan jaringan buruk sebelum go-live.
