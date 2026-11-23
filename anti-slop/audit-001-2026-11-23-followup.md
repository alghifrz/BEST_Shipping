# Follow-up: audit 001 fixes

**Date:** 2026-11-23  
**Approved:** all findings (1–14)  
**Build:** `web` `npm run build` passed (tsc + vite)

## Decisions (R-37)

- **#9 glass:** drop full-page glass. Frosted material kept on floating chrome only (navbar, tabbar, CTA dock, admin topnav). Content islands / lists / tables / cards / banners are solid `--bg-elevated`.
- **#11 clone / pills:** drop Apple-black Dynamic Island look. Capsule uses brand primary; open panel uses primary-hover; radii move toward `--radius-card` / `--radius-inner` for chrome controls (primary CTA buttons remain pill).

## Fixed

| # | Change |
|---|--------|
| 1 | Removed em dashes from UI copy; missing values use `-` |
| 2 | `--color-secondary-strong` `#a84400` for white-on-orange (6.01:1) |
| 3 | `--label-3` → `#5c6178` (5.61:1 on canvas) |
| 4 | `--badge-warning-fg` → `#9a3412` (6.76:1) |
| 5 | Island hit, admin pills/seg, vessel pills use `var(--tap-min)` |
| 6 | Escape closes KKM account menu; `aria-label` on hit control |
| 7 | Home status + Admin KPI/charts gated on loading/error |
| 8 | Base `cursor: pointer` / `not-allowed` for interactive controls |
| 9 | Glass dose reduced as above |
| 10 | Removed `→` from admin CTAs |
| 11 | Brand capsule + less pill chrome (see decision) |
| 12 | Status cards: border tint instead of left inset stripe |
| 13 | Removed duplicate admin side dock; top pills only |
| 14 | Added root `DESIGN.md` |

## Verify manually

- [ ] KKM home: Memuat status… then real Belum/Sudah lapor (not flash empty)
- [ ] Admin dashboard: Memuat ringkasan… before KPI numbers
- [ ] Orange “Belum lapor” KPI: white text readable
- [ ] Muted captions readable on canvas
- [ ] Escape closes BEST account menu
- [ ] Admin: single top nav, no left dock
- [ ] Mobile: vessel pills / admin pills comfortable to tap
