# ADR-0009: Notifikasi lewat WhatsApp Business API

Status: Usulan, menunggu budget (Q-6)
Tanggal: 2026-11-13

## Konteks

KKM sekarang bekerja di grup WhatsApp. Pengingat laporan belum masuk (DR-8) lebih efektif di sana daripada email atau push saja.

## Keputusan (usulan)

Kanal utama WhatsApp Business API lewat provider berbayar. Web push sebagai cadangan. Modul `notify` menyembunyikan provider di balik interface agar bisa diganti.

## Konsekuensi

- Perlu budget dan pemilihan provider. Belum diputuskan.
- Sampai ada keputusan, implementasikan interface `Notifier` dan satu implementasi web push atau log saja.
