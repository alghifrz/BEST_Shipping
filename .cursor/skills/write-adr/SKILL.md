---
name: write-adr
description: Tulis Architecture Decision Record baru di docs/knowledge/adr/ dan perbarui indeksnya. Pakai saat mengambil atau mengubah keputusan arsitektur (modul baru, library besar, pola data).
---

# Tulis ADR

## Kapan

- Menambah modul atau dependensi besar.
- Mengubah pola data (mis. cara RH disimpan, cara flag dihitung).
- Menjawab pertanyaan terbuka yang memengaruhi desain (Q-1 sampai Q-10).
- Menggantikan keputusan ADR yang ada.

## Langkah

1. Lihat nomor terakhir di `docs/knowledge/adr/README.md`. Nomor baru = terakhir + 1.
2. Buat `docs/knowledge/adr/NNNN-judul-singkat.md` memakai template di README ADR: Status, Tanggal, Konteks, Keputusan, Alasan, Konsekuensi.
3. Tulis konteks secara konkret: kebutuhan (ID dari `requirements.md`), kendala, dan alternatif yang dipertimbangkan.
4. Keputusan: satu atau dua kalimat. Konsekuensi: dampak positif, biaya, dan hal yang harus dijaga.
5. Bila menggantikan ADR lama, ubah status ADR lama menjadi "Digantikan oleh ADR-NNNN".
6. Perbarui tabel indeks di `docs/knowledge/adr/README.md`.
7. Bila keputusan menjawab pertanyaan terbuka, ubah statusnya di `docs/knowledge/open-questions.md` dan catat jawabannya. Perbarui `domain-rules.md` atau `architecture.md` bila perlu.

## Gaya

- Bahasa Indonesia. Singkat dan spesifik; tanpa kalimat pembuka kosong.
- Status "Usulan" bila belum disepakati, "Diputuskan" bila sudah.
