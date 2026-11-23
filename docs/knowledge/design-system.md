# Design system

**Arah visual saat ini:** Liquid Glass & Floating Island — lihat [design_system_glassy_ios_floating_island.md](design_system_glassy_ios_floating_island.md) (warna brand indigo/oranye/hijau, material kaca, island navigasi). Implementasi token di `web/src/styles/`.

Dokumen ini tetap menjelaskan **pola komponen KKM/admin** (list grouped, segmented, tabel). Bila bertentangan soal warna atau material, dokumen glassy yang menang.

Ini bukan pustaka komponen. Ini token CSS dan kelas dasar. Komponen React membungkus kelas-kelas ini.

## File dan urutan impor

```ts
// web/src/main.tsx
import "./styles/tokens.css";
import "./styles/base.css";
import "./styles/components.css";
```

| File | Isi |
| --- | --- |
| `tokens.css` | Warna (terang dan gelap), skala teks, spasi, radius, ukuran kontrol, gerak. Satu-satunya tempat nilai mentah. |
| `base.css` | Reset, peran teks (`.t-*`), fokus keyboard, preferensi aksesibilitas (gerak, transparansi, kontras). |
| `components.css` | Navbar, tabbar, sidebar, tombol, form, list grouped, segmented, switch, badge, kartu, banner, progress, tabel, dialog. |

## Dua permukaan

| | KKM (PWA, HP) | Admin (desktop) |
| --- | --- | --- |
| Navigasi | `.navbar` dengan judul besar, `.tabbar` di bawah | `.app-shell` dengan `.sidebar` |
| Pola utama | List grouped (`.list`) berisi baris, segmented, dan field | Tabel (`.table`), kartu, filter |
| Kontrol | Tinggi 44 | Tinggi 32 (density otomatis di layar 900 px ke atas dengan pointer halus) |
| Teks body | 17 | 15 |

## Token utama

Semua pasangan teks dan latar di bawah dihitung (WCAG): teks minimal 4,5:1, batas kontrol minimal 3:1.

| Peran | Terang | Gelap | Kontras |
| --- | --- | --- | --- |
| Teks utama `--label` | `#000000` | `#FFFFFF` | 21:1 / 17:1 |
| Teks sekunder `--label-2` | `#6C6C70` | `#A1A1A6` | 5,23:1 (4,69:1 di grouped) / 6,61:1 |
| Placeholder `--label-3` | `#737378` | `#8E8E93` | 4,72:1 / 5,22:1 |
| Aksen teks dan tautan `--accent` | `#0066CC` | `#4DA3FF` | 5,57:1 / 6,48:1 |
| Aksen tombol `--accent-bg` (teks putih) | `#0066CC` | `#0A6CDF` | 5,57:1 / 4,97:1 |
| Bahaya `--danger` | `#D70015` | `#FF6B63` | 5,38:1 / 6,11:1 |
| Sukses `--success` | `#1E7B34` | `#30D158` | 5,33:1 / 8,42:1 |
| Peringatan `--warning` | `#A64B00` | `#FF9F0A` | 5,79:1 / 8,28:1 |
| Batas kontrol `--control-border` | `#86868B` | `#6E6E73` | 3,62:1 / 3,36:1 |
| Latar | `#FFFFFF`, grouped `#F2F2F7` | `#000000`, baris `#1C1C1E` | |

Catatan penting: biru sistem iOS `#007AFF` di atas putih hanya 4,02:1, jadi tidak dipakai untuk teks. Badge status memakai pasangan teks dan latar tint yang sudah dihitung (semua di atas 4,5:1).

Teks: skala iOS (Large Title 34, Title 28 / 22 / 20, Headline 17 semibold, Body 17, Callout 16, Subhead 15, Footnote 13, Caption 12, minimum 11). Spasi grid 4. Radius 6 / 8 / 12 / 16 / 22. Rincian lengkap ada di `tokens.css`.

## Aturan keras

1. **Tidak ada hex atau px mentah di komponen.** Pakai token. Kalau butuh nilai baru, tambahkan di `tokens.css` dan hitung kontrasnya.
2. **Target sentuh minimal 44 di mobile.** Jarak antar kontrol sama pentingnya dengan ukurannya.
3. **Mode terang dan gelap mengikuti sistem.** Jangan menambahkan tombol ganti tema.
4. **Material (blur) hanya untuk navbar dan tabbar**, tidak untuk konten atau kartu. Hormati `prefers-reduced-transparency` dan `prefers-reduced-motion` (sudah ditangani di `base.css`).
5. **Warna tidak boleh menjadi satu-satunya pembawa makna.** Status selalu punya teks ("Kurang Baik", "Tidak bisa berlayar"), bukan hanya titik atau warna.
6. **Fokus keyboard selalu terlihat.** Jangan menghapus `outline`.
7. **Satu warna, satu arti.** Biru untuk aksi dan tautan, merah untuk bahaya, hijau untuk berhasil, oranye untuk perhatian.
8. **Teks UI berbahasa Indonesia, huruf kapital kalimat.** Label aksi menyebut hasilnya: "Kirim laporan", bukan "Submit". Error menjelaskan apa yang salah dan cara memperbaikinya: "Isi catatan untuk item Kurang Baik."
9. **Satu aksi utama per layar** (tombol terisi). Aksi sekunder memakai `.btn--tinted` atau `.btn--plain`.
10. **Angka tabel memakai `font-variant-numeric: tabular-nums`** (kelas `.num` atau `.t-num`).

## Pola yang dipakai

- **Form harian KKM:** `.list` berisi `.list__row--stack` dengan judul dan `.segmented` (Baik / Kurang Baik). Item Kurang Baik memunculkan `.textarea` dengan `aria-invalid` dan `.field__error` bila catatan kosong.
- **Status operasional:** `.segmented` tiga pilihan.
- **Checklist PMS:** `.check` (kotak centang 24) di dalam `.list`, dengan `.progress` di atasnya. Notifikasi PMS memakai `.banner`.
- **Admin:** filter dengan `.field`, daftar laporan dengan `.table`, status dengan `.badge`, kelola akun dengan `.list` dan `.switch`. Dialog memakai elemen `<dialog class="sheet">`.

## Batasan yang perlu diketahui

- **Font SF Pro tidak dibundel.** Tumpukan font di `tokens.css` memakai `-apple-system` dan `system-ui`: di iPhone dan Mac tampil sebagai SF, di Android sebagai Roboto. Jangan menambahkan file font SF ke repo.
- **Ikon.** Preview memakai SVG garis sederhana. Untuk aplikasi, pakai satu set ikon konsisten (usulan: Lucide, garis 2 px, cocok dengan bobot teks). Jangan mencampur set ikon.
- **Belum ada** (pasca-MVP): toast, tab desktop, date picker khusus, menu konteks, skeleton loading. Tambahkan dengan token yang sama.
- **Liquid Glass** dipakai untuk island (kartu, list, navbar/tabbar). Hormati `prefers-reduced-transparency`.
- **Kelas `:has()` dihindari** agar jalan di WebView Android lama. Segmented memakai pola `input:checked + span`.

## Meninjau UI

Gunakan skill `apple-design` (repo `dickwu/apple-design-skill`, dipasang terpisah di mesin developer, lihat README proyek). Perintah contoh di Cursor: "Tinjau halaman ini dengan apple-design, lihat `docs/knowledge/design-system.md`". Skill hanya meninjau; token dan kelas tetap bersumber dari dokumen ini.
