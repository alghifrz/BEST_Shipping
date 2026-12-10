import { Link, useLocation } from "react-router-dom";

type Crumb = {
  label: string;
  to?: string;
};

type Props = {
  admin?: boolean;
};

export function Breadcrumbs({ admin = false }: Props) {
  const { pathname } = useLocation();
  const items = admin ? adminCrumbs(pathname) : kkmCrumbs(pathname);
  if (items.length === 0) return null;

  return (
    <nav className="breadcrumbs" aria-label="Breadcrumb">
      <ol>
        {items.map((item, index) => {
          const current = index === items.length - 1;
          return (
            <li key={`${item.label}-${index}`}>
              {index > 0 ? <BreadcrumbSeparator /> : null}
              {item.to && !current ? (
                <Link to={item.to}>{item.label}</Link>
              ) : (
                <span aria-current={current ? "page" : undefined}>{item.label}</span>
              )}
            </li>
          );
        })}
      </ol>
    </nav>
  );
}

function BreadcrumbSeparator() {
  return (
    <svg viewBox="0 0 12 20" aria-hidden="true">
      <path d="m4 4 4 6-4 6" fill="none" stroke="currentColor" strokeWidth="1.75" strokeLinecap="round" strokeLinejoin="round" />
    </svg>
  );
}

function kkmCrumbs(pathname: string): Crumb[] {
  const home: Crumb = { label: "Beranda", to: "/" };
  if (pathname === "/") return [];
  if (pathname === "/laporan") return [home, { label: "Laporan harian" }];
  if (pathname.startsWith("/laporan/")) {
    return [home, { label: "Riwayat", to: "/riwayat" }, { label: "Detail laporan" }];
  }
  if (pathname === "/riwayat") return [home, { label: "Riwayat" }];
  if (pathname === "/pms") return [home, { label: "PMS" }];
  if (pathname === "/pms/engine") {
    return [home, { label: "PMS", to: "/pms" }, { label: "Engine" }];
  }
  if (pathname.startsWith("/pms/engine/")) {
    return [
      home,
      { label: "PMS", to: "/pms" },
      { label: "Engine", to: "/pms/engine" },
      { label: "Kategori" },
    ];
  }
  if (pathname === "/pms/deck") {
    return [home, { label: "PMS", to: "/pms" }, { label: "Deck" }];
  }
  if (pathname.startsWith("/pms/deck/")) {
    return [
      home,
      { label: "PMS", to: "/pms" },
      { label: "Deck", to: "/pms/deck" },
      { label: "Kategori" },
    ];
  }
  if (pathname.startsWith("/pms/")) {
    return [home, { label: "PMS", to: "/pms" }, { label: "Checklist" }];
  }
  return [home, { label: "Halaman" }];
}

function adminCrumbs(pathname: string): Crumb[] {
  const home: Crumb = { label: "Ringkasan", to: "/admin" };
  if (pathname === "/admin") return [{ label: "Ringkasan" }];
  if (pathname === "/admin/laporan") return [home, { label: "Laporan" }];
  if (pathname.startsWith("/admin/laporan/")) {
    return [home, { label: "Laporan", to: "/admin/laporan" }, { label: "Detail laporan" }];
  }
  if (pathname === "/admin/form-harian") return [home, { label: "Form harian" }];
  if (pathname === "/admin/form-pms") return [home, { label: "Form PMS" }];
  if (pathname === "/admin/pms-kapal") return [home, { label: "PMS kapal" }];
  if (pathname === "/admin/pms") return [home, { label: "Pantau PMS" }];
  if (pathname === "/admin/pms/pelacakan") {
    return [home, { label: "Pantau PMS", to: "/admin/pms" }, { label: "Pelacakan matriks" }];
  }
  if (pathname.startsWith("/admin/pms/")) {
    return [home, { label: "Pantau PMS", to: "/admin/pms" }, { label: "Checklist PMS" }];
  }
  if (pathname === "/admin/akun") return [home, { label: "Akun & kapal" }];
  return [home, { label: "Halaman" }];
}
