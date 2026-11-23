# Design System: Liquid Glass & Floating Island UI

Dokumen ini mendefinisikan standar visual, komponen, tipografi, dan sistem warna untuk antarmuka dashboard bergaya **iOS Glassmorphism** dengan arsitektur **Floating Island** yang bersih, modern, dan elegan.

---

## 1. Filosofi Desain

* **Tactile Glass & Depth:** Permukaan antarmuka menggunakan material kaca buram (*frosted glass*) berlapis dengan *specular rim light* (garis tepi tipis semi-transparan) sehingga kartu terasa mengambang di atas kanvas.
* **Floating Island Architecture:** Navigasi, *dock* samping, dan modul konten dipisahkan dalam kapsul (*pill*) serta kartu bersudut membulat besar (*squircle / superellipse feel*) dengan jarak antar-elemen yang lega.
* **Clarity & High Legibility:** Meskipun menggunakan transparansi, kontras teks dan angka finansial tetap dijaga tinggi melalui lapisan *tint* putih/gelap yang terkontrol.

---

## 2. Sistem Warna (Color System)

### 2.1 Warna Utama (Brand Core)
Tiga warna inti menjadi jangkar hierarki visual:

| Role | Token | Hex | Deskripsi & Penggunaan |
| :--- | :--- | :--- | :--- |
| **Primary** | `--color-primary` | `#020180` | **Deep Royal Indigo** — Tombol aksi utama, indikator aktif, elemen otoritas & kepercayaan. |
| **Secondary** | `--color-secondary` | `#ff6805` | **Vibrant Solar Orange** — Kartu sorotan (*hero metric card*), aksen grafik utama, CTA sekunder. |
| **Tertiary** | `--color-tertiary` | `#0a8207` | **Emerald Forest Green** — Status positif (*growth*, *completed*, *profit*), indikator sukses. |

### 2.2 Skala Variasi Warna (Tints & Shades)

#### Primary Scale (`#020180` — Deep Indigo)
* `primary-50`: `#eef0ff` (Tint lembut untuk hover/badge latar terang)
* `primary-100`: `#dce0ff`
* `primary-200`: `#b8c0ff`
* `primary-400`: `#4b52d6` (Aksen mode gelap / garis grafik)
* `primary-500`: `#1d22b3`
* `primary-600`: `#020180` **(Core Primary)**
* `primary-800`: `#01014d` (Shadow tint & teks kontras tinggi)
* `primary-950`: `#000029` (Kanvas dark mode)

#### Secondary Scale (`#ff6805` — Solar Orange)
* `secondary-50`: `#fff4ed`
* `secondary-100`: `#ffe6d4`
* `secondary-300`: `#ffaa70`
* `secondary-500`: `#ff6805` **(Core Secondary)**
* `secondary-600`: `#e04f00` (Hover state tombol/kartu oranye)
* `secondary-700`: `#b83c00`

#### Tertiary Scale (`#0a8207` — Emerald Green)
* `tertiary-50`: `#edfaed` (Background badge tren naik `+7%`)
* `tertiary-100`: `#d3f2d2`
* `tertiary-400`: `#26b822` (Indikator positif di dark mode)
* `tertiary-500`: `#0a8207` **(Core Tertiary)**
* `tertiary-700`: `#065704` (Teks di dalam badge hijau terang)

### 2.3 Warna Netral & Kanvas (Surfaces & Text)
* **Light Mode Canvas:** `#f4f5f9` dengan *ambient gradient mesh* halus (`rgba(2, 1, 128, 0.05)` & `rgba(255, 104, 5, 0.04)`).
* **Text Primary:** `#0f1123` (Hampir hitam dengan sentuhan indigo agar harmonis dengan `#020180`).
* **Text Secondary:** `#5b607a` (Label metrik, subjudul).
* **Text Muted:** `#8e93ad` (Timestamp, placeholder).
* **Danger / Loss:** `#e11d48` (Untuk penurunan negatif atau *loss* jika tidak memakai kontras primary).

---

## 3. Material Kaca & Floating Island (Glassmorphism Specs)

Setiap kartu dan *floating bar* menggunakan kombinasi transparansi, blur latar, *border* cahaya tipis, dan bayangan lembut:

### 3.1 Light Mode Glass Tokens
* **Island Surface (Standard Card):**
  * Background: `rgba(255, 255, 255, 0.72)`
  * Backdrop Filter: `blur(24px) saturate(180%)`
  * Border: `1px solid rgba(255, 255, 255, 0.85)`
  * Inner Highlight: `inset 0 1px 0 0 rgba(255, 255, 255, 0.9)`
  * Box Shadow: `0 12px 32px -8px rgba(2, 1, 128, 0.06), 0 2px 6px -1px rgba(15, 17, 35, 0.03)`
* **Floating Nav / Dock Island:**
  * Background: `rgba(255, 255, 255, 0.82)`
  * Backdrop Filter: `blur(32px) saturate(200%)`
  * Border: `1px solid rgba(255, 255, 255, 0.95)`
  * Box Shadow: `0 16px 40px -10px rgba(2, 1, 128, 0.10)`
* **Accent Glass Card (Hero KPI - Secondary Orange):**
  * Background: `linear-gradient(145deg, rgba(255, 104, 5, 0.92), rgba(224, 79, 0, 0.88))`
  * Backdrop Filter: `blur(20px)`
  * Border: `1px solid rgba(255, 255, 255, 0.45)`
  * Box Shadow: `0 16px 32px -8px rgba(255, 104, 5, 0.35)`

---

## 4. Tipografi (Apple / iOS Font Stack)

Menggunakan font sistem Apple (**SF Pro Display** & **SF Pro Text**) dengan *fallback* modern untuk lintas platform, dilengkapi fitur angka sejajar (`tabular-nums`) untuk data keuangan.

```css
--font-display: -apple-system, BlinkMacSystemFont, "SF Pro Display", "Inter", system-ui, sans-serif;
--font-text: -apple-system, BlinkMacSystemFont, "SF Pro Text", "Inter", system-ui, sans-serif;
--font-mono: "SF Mono", ui-monospace, SFMono-Regular, Menlo, monospace;
```

### Skala Tipografi
| Style Name | Size / Line Height | Weight | Letter Spacing | Penggunaan |
| :--- | :--- | :--- | :--- | :--- |
| **Display Greeting** | `28px` / `34px` | `700` (Bold) | `-0.025em` | Sapaan utama (*"Good morning, Code XR"*) |
| **Hero Metric** | `34px` / `40px` | `700` (Bold) | `-0.03em` | Saldo utama (`$622,341.59`) — `tabular-nums` |
| **KPI Value** | `26px` / `32px` | `700` (Bold) | `-0.02em` | Angka kartu metrik (`$849`, `$586`) — `tabular-nums` |
| **Card Title** | `16px` / `22px` | `600` (Semibold) | `-0.01em` | Judul kartu (*"Total Balance"*, *"Recent Activities"*) |
| **Body / Table** | `14px` / `20px` | `400` / `500` | `-0.005em` | Isi tabel, navigasi kapsul, deskripsi |
| **Caption / Badge** | `12px` / `16px` | `600` (Semibold) | `0.01em` | Label persentase (`+7% This month`), ID |

---

## 5. Layout, Spacing & Border Radius

### 5.1 Border Radius (Sudut Membulat iOS)
* **Floating Top Bar & Left Dock:** `9999px` (Full Pill) atau `28px` untuk dock multi-baris.
* **Bento Cards (Main Containers):** `26px` (`--radius-card`)
* **Sub-cards / Inner Wallets:** `18px` (`--radius-inner`)
* **Buttons & Nav Pills:** `9999px` (`--radius-pill`)
* **Chart Bars:** `8px` (`--radius-bar`)

### 5.2 Grid & Spacing
* **Outer Canvas Padding:** `24px`
* **Floating Header Height:** `64px` (mengambang dengan jarak `16px` dari tepi atas)
* **Left Floating Dock Width:** `56px` (mengambang di sisi kiri dengan jarak `16px` dari kartu konten)
* **Bento Grid Gap:** `20px`
* **Card Internal Padding:** `24px`

---

## 6. Spesifikasi Komponen Utama

1. **Floating Top Island Navigation:**
   * Kiri: Logo brand di dalam kapsul kaca.
   * Tengah: *Segmented pill container* berisi item menu. Item aktif menggunakan latar **Primary (`#020180`)** dengan teks putih dan bayangan halus.
   * Kanan: Tombol aksi bulat kaca (Search, Notification, Settings) + kapsul profil pengguna.
2. **Floating Left Icon Dock:**
   * Kapsul vertikal mengambang.
   * Bagian atas berisi *theme switcher* (Light/Dark), bagian tengah berisi ikon navigasi utama dengan indikator aktif bulat warna **Primary (`#020180`)**.
3. **Action Buttons:**
   * **Primary CTA (mis. *Transfer*):** Latar `#020180`, teks `#ffffff`, bentuk kapsul penuh, tinggi `44px`.
   * **Secondary Glass Button (mis. *Request*):** Latar `rgba(2, 1, 128, 0.06)`, teks `#020180`, border `1px solid rgba(2, 1, 128, 0.12)`, bentuk kapsul penuh.
4. **Metric & Trend Badges:**
   * **Positive Trend:** Latar `tertiary-50` (`#edfaed`), teks `tertiary-700` (`#065704`), ikon panah naik warna `#0a8207`.
   * **Highlight Card (Total Earnings):** Menggunakan permukaan kaca gradien **Secondary (`#ff6805`)** dengan teks putih bersih untuk menciptakan titik fokus (*focal point*) di tengah dashboard.
5. **Data Visualization (Profit & Loss Chart):**
   * Seri pertama (Profit / Pemasukan): **Secondary (`#ff6805`)** dengan sudut membulat.
   * Seri kedua (Loss / Pengeluaran): **Primary (`#020180`)** dengan sudut membulat.
   * Gridline horizontal sangat halus (`rgba(2, 1, 128, 0.06)`).
6. **Status Pills (Tabel Recent Activities):**
   * *Completed / Active:* Latar `#edfaed`, teks `#0a8207`, dot indikator `#0a8207`.
   * *Pending / In Progress:* Latar `#fff4ed`, teks `#ff6805`, dot indikator `#ff6805`.

---

## 7. Design Tokens (CSS Variables Siap Pakai)

```css
:root {
  /* Core Brand Colors */
  --color-primary: #020180;
  --color-primary-hover: #01015c;
  --color-primary-soft: rgba(2, 1, 128, 0.08);

  --color-secondary: #ff6805;
  --color-secondary-hover: #e05600;
  --color-secondary-soft: rgba(255, 104, 5, 0.12);

  --color-tertiary: #0a8207;
  --color-tertiary-soft: rgba(10, 130, 7, 0.10);

  /* Canvas & Surfaces */
  --bg-canvas: #f4f5f9;
  --glass-surface: rgba(255, 255, 255, 0.74);
  --glass-surface-elevated: rgba(255, 255, 255, 0.86);
  --glass-border: rgba(255, 255, 255, 0.9);
  --glass-blur: blur(24px) saturate(180%);

  /* Typography */
  --font-sans: -apple-system, BlinkMacSystemFont, "SF Pro Display", "SF Pro Text", "Inter", sans-serif;
  --text-primary: #0f1123;
  --text-secondary: #5b607a;
  --text-muted: #8e93ad;

  /* Radii & Shadows */
  --radius-card: 26px;
  --radius-inner: 18px;
  --radius-pill: 9999px;
  --shadow-island: 0 12px 32px -8px rgba(2, 1, 128, 0.07), 0 2px 6px -1px rgba(15, 17, 35, 0.03);
  --shadow-secondary-glow: 0 16px 32px -8px rgba(255, 104, 5, 0.35);
}
```