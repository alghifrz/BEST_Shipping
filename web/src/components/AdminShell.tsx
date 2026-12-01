import { useEffect, useState, type ReactNode } from "react";
import { Link, useLocation } from "react-router-dom";
import type { Principal } from "../api/auth";
import { Breadcrumbs } from "./Breadcrumbs";

type Props = {
  me: Principal;
  onLogout: () => void;
  children: ReactNode;
};

const nav = [
  { to: "/admin", label: "Ringkasan", end: true, icon: IconHome },
  { to: "/admin/laporan", label: "Laporan", icon: IconClipboard },
  { to: "/admin/form-harian", label: "Form harian", icon: IconList },
  { to: "/admin/form-pms", label: "Form PMS", icon: IconWrench },
  { to: "/admin/pms-kapal", label: "PMS kapal", icon: IconLayers },
  { to: "/admin/pms", label: "Pantau PMS", icon: IconShip },
  { to: "/admin/akun", label: "Akun & kapal", icon: IconUsers },
] as const;

function adminPageSubtitle(pathname: string): string {
  if (pathname === "/admin") return "Pantau laporan harian, PMS, dan status armada.";
  if (pathname === "/admin/laporan" || pathname.startsWith("/admin/laporan/")) {
    return "Telusuri dan tinjau laporan dari kapal.";
  }
  if (pathname === "/admin/form-harian") return "Atur item checklist laporan harian per kapal.";
  if (pathname === "/admin/form-pms") return "Kelola master template PMS Engine dan Deck.";
  if (pathname === "/admin/pms-kapal") return "Tentukan kategori dan slot PMS yang aktif tiap kapal.";
  if (pathname === "/admin/pms") {
    return "Pantau jatuh tempo PMS Engine dan Deck per kapal.";
  }
  if (pathname === "/admin/pms/pelacakan") {
    return "Matriks pelacakan PMS per hari dalam rentang tanggal.";
  }
  if (pathname.startsWith("/admin/pms/")) {
    return "Pantau jatuh tempo PMS Engine dan Deck per kapal.";
  }
  if (pathname === "/admin/akun") return "Kelola pengguna, kata sandi, dan daftar kapal.";
  return "Panel kantor BEST Fleet Monitoring.";
}

function IconHome() {
  return (
    <svg viewBox="0 0 24 24" aria-hidden="true">
      <path
        fill="currentColor"
        d="M12 3.2 3.5 10.2a1 1 0 0 0-.3.7V20a1 1 0 0 0 1 1h5.2v-5.5h5.2V21H19.8a1 1 0 0 0 1-1v-9.1a1 1 0 0 0-.3-.7L12 3.2Z"
      />
    </svg>
  );
}

function IconClipboard() {
  return (
    <svg viewBox="0 0 24 24" aria-hidden="true">
      <path
        fill="currentColor"
        d="M9 3.5h6a1.5 1.5 0 0 1 1.5 1.5v1H18a2 2 0 0 1 2 2V19a2 2 0 0 1-2 2H6a2 2 0 0 1-2-2V8a2 2 0 0 1 2-2h1.5V5A1.5 1.5 0 0 1 9 3.5Zm0 2.5V5h6v1H9Zm1 4h4a1 1 0 1 1 0 2h-4a1 1 0 1 1 0-2Zm0 4h6a1 1 0 1 1 0 2h-6a1 1 0 1 1 0-2Z"
      />
    </svg>
  );
}

function IconShip() {
  return (
    <svg viewBox="0 0 24 24" aria-hidden="true">
      <path
        fill="currentColor"
        d="M4 16.5 12 4l8 12.5H4Zm2.4-1.5h11.2L12 7.6 6.4 15ZM3 19h18v2H3v-2Z"
      />
    </svg>
  );
}

function IconLayers() {
  return (
    <svg viewBox="0 0 24 24" aria-hidden="true">
      <path
        fill="currentColor"
        d="M12 2.5 3 8.25v1.5l9 5.25 9-5.25v-1.5L12 2.5Zm-8 9v1.5l8 4.65 8-4.65V11.5l-8 4.65-8-4.65Zm0 4.5v1.5l8 4.65 8-4.65V16l-8 4.65-8-4.65Z"
      />
    </svg>
  );
}

function IconList() {
  return (
    <svg viewBox="0 0 24 24" aria-hidden="true">
      <path
        fill="currentColor"
        d="M4 6.5A1.5 1.5 0 1 1 4 9.5 1.5 1.5 0 0 1 4 6.5Zm4 .75h13a1 1 0 1 1 0 2H8a1 1 0 1 1 0-2Zm-4 5.25a1.5 1.5 0 1 1 0 3 1.5 1.5 0 0 1 0-3Zm4 .75h13a1 1 0 1 1 0 2H8a1 1 0 1 1 0-2Zm-4 5.25a1.5 1.5 0 1 1 0 3 1.5 1.5 0 0 1 0-3Zm4 .75h13a1 1 0 1 1 0 2H8a1 1 0 1 1 0-2Z"
      />
    </svg>
  );
}

function IconUsers() {
  return (
    <svg viewBox="0 0 24 24" aria-hidden="true">
      <path
        fill="currentColor"
        d="M12 12a3.75 3.75 0 1 0-3.75-3.75A3.75 3.75 0 0 0 12 12Zm-7.5 8.25v-.75A4.5 4.5 0 0 1 9 15h6a4.5 4.5 0 0 1 4.5 4.5v.75a.75.75 0 0 1-.75.75H5.25a.75.75 0 0 1-.75-.75Z"
      />
    </svg>
  );
}

function IconWrench() {
  return (
    <svg viewBox="0 0 24 24" aria-hidden="true">
      <path
        fill="currentColor"
        d="M14.7 6.3a1 1 0 0 0 0 1.4l1.6 1.6a1 1 0 0 0 1.4 0l.9-.9a4.5 4.5 0 0 1-5.8 5.8l-5.5 5.5a1.5 1.5 0 0 1-2.1-2.1l5.5-5.5a4.5 4.5 0 0 1 5.8-5.8l-.9.9Z"
      />
    </svg>
  );
}

function IconMenu() {
  return (
    <svg viewBox="0 0 24 24" aria-hidden="true">
      <path
        fill="currentColor"
        d="M4 7a1 1 0 0 1 1-1h14a1 1 0 1 1 0 2H5a1 1 0 0 1-1-1Zm0 5a1 1 0 0 1 1-1h14a1 1 0 1 1 0 2H5a1 1 0 0 1-1-1Zm0 5a1 1 0 0 1 1-1h14a1 1 0 1 1 0 2H5a1 1 0 0 1-1-1Z"
      />
    </svg>
  );
}

export function AdminShell({ me, onLogout, children }: Props) {
  const loc = useLocation();
  const [sidebarOpen, setSidebarOpen] = useState(false);

  useEffect(() => {
    setSidebarOpen(false);
  }, [loc.pathname]);

  useEffect(() => {
    document.body.classList.add("admin-layout");
    return () => document.body.classList.remove("admin-layout");
  }, []);

  function isActive(to: string, end?: boolean) {
    if (end) return loc.pathname === to;
    return loc.pathname === to || loc.pathname.startsWith(`${to}/`);
  }

  const initials = me.display_name
    .split(" ")
    .filter(Boolean)
    .slice(0, 2)
    .map((p) => p[0]?.toUpperCase() ?? "")
    .join("");

  const subtitle = adminPageSubtitle(loc.pathname);

  return (
    <div className={`admin-shell${sidebarOpen ? " admin-shell--nav-open" : ""}`}>
      <button
        type="button"
        className="admin-sidebar-backdrop"
        aria-label="Tutup menu"
        onClick={() => setSidebarOpen(false)}
      />

      <aside className="admin-sidebar" aria-label="Menu admin">
        <Link to="/admin" className="admin-brand admin-sidebar__brand">
          <span className="admin-brand__mark" aria-hidden="true">
            B
          </span>
          <span className="admin-brand__name">BEST Fleet</span>
          <span className="admin-brand__tag">Admin</span>
        </Link>

        <nav className="admin-sidebar__nav" id="admin-sidebar-nav">
          {nav.map((item) => {
            const Icon = item.icon;
            const active = isActive(item.to, "end" in item ? item.end : false);
            return (
              <Link
                key={item.to}
                to={item.to}
                className="admin-sidebar__link"
                aria-current={active ? "page" : undefined}
                onClick={() => setSidebarOpen(false)}
              >
                <span className="admin-sidebar__icon" aria-hidden="true">
                  <Icon />
                </span>
                {item.label}
              </Link>
            );
          })}
        </nav>

        <p className="admin-sidebar__footnote t-footnote t-secondary">
          Panel kantor · data dummy demo
        </p>
      </aside>

      <div className="admin-frame">
        <header className="admin-topnav">
          <div className="admin-topnav__bar">
            <button
              type="button"
              className="admin-menu-btn"
              aria-expanded={sidebarOpen}
              aria-controls="admin-sidebar-nav"
              onClick={() => setSidebarOpen((v) => !v)}
            >
              <IconMenu />
              <span className="sr-only">Menu</span>
            </button>

            <div className="admin-welcome">
              <h1 className="admin-welcome__title">
                Selamat datang, {me.display_name}
              </h1>
              <p className="admin-welcome__sub">{subtitle}</p>
            </div>

            <div className="admin-topnav__right">
              <div className="admin-profile" title={me.display_name}>
                <span className="admin-profile__avatar" aria-hidden="true">
                  {initials || "A"}
                </span>
                <span className="admin-profile__meta">
                  <span className="admin-profile__name">{me.display_name}</span>
                  <span className="admin-profile__role">Kantor</span>
                </span>
              </div>
              <button type="button" className="btn btn--plain" onClick={onLogout}>
                Keluar
              </button>
            </div>
          </div>
        </header>

        <main className="admin-main">
          <Breadcrumbs admin />
          {children}
        </main>
      </div>
    </div>
  );
}