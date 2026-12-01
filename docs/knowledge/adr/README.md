# Architecture Decision Records

Satu file per keputusan arsitektur. Nama file: `NNNN-judul-singkat.md`. Gunakan skill `write-adr` untuk membuat yang baru.

## Template

```markdown
# ADR-NNNN: Judul

Status: Usulan | Diputuskan | Digantikan oleh ADR-XXXX
Tanggal: YYYY-MM-DD

## Konteks
Masalah dan kendala yang membuat keputusan perlu diambil.

## Keputusan
Apa yang diputuskan, satu atau dua kalimat.

## Alasan
Kenapa, dan alternatif yang dipertimbangkan.

## Konsekuensi
Dampak positif, biaya, dan hal yang harus dijaga.
```

## Indeks

| ADR | Keputusan | Status |
| --- | --- | --- |
| 0001 | Modular monolith | Diputuskan |
| 0002 | Stack: Go, React, PostgreSQL | Diputuskan |
| 0003 | RH sebagai ledger | Diputuskan |
| 0004 | Audit append-only dan soft delete | Diputuskan |
| 0005 | Status turunan dihitung saat dibaca | Diputuskan |
| 0006 | Offline-first dan pengiriman idempotent | Diputuskan |
| 0007 | Redis dan worker untuk job asinkron | Diputuskan |
| 0008 | Object storage terpisah dari database | Diputuskan |
| 0009 | Notifikasi lewat WhatsApp Business API | Usulan, menunggu budget (Q-6) |
| 0010 | Lokasi hosting | Terbuka (Q-7) |
| 0011 | Scope MVP dan penundaan komponen | Diputuskan (PMS Engine diganti ADR-0012) |
| 0012 | PMS Engine di MVP | Diputuskan |
| 0013 | PMS Deck berbasis kategori dan interval | Diputuskan |
