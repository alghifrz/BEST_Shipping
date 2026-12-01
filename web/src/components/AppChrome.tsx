import { useEffect, useRef, useState, type ReactNode } from "react";
import { Link, useLocation } from "react-router-dom";
import { useQuery } from "@tanstack/react-query";
import type { Principal } from "../api/auth";
import { fetchUnreadCount } from "../api/pms";
import { Breadcrumbs } from "./Breadcrumbs";

type Props = {
  me: Principal;
  onLogout: () => void;
  children: ReactNode;
  /** Extra bottom padding when a sticky CTA dock is present (KKM form). */
  withCtaDock?: boolean;
};

const tabs = [
  { to: "/", label: "Beranda", end: true, icon: IconHome },
  { to: "/laporan", label: "Laporan", icon: IconClipboard },
  { to: "/pms", label: "PMS", icon: IconShip },
  { to: "/riwayat", label: "Riwayat", icon: IconClock },
] as const;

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

function IconClock() {
  return (
    <svg viewBox="0 0 24 24" aria-hidden="true">
      <path
        fill="currentColor"
        d="M12 2.5a9.5 9.5 0 1 1 0 19 9.5 9.5 0 0 1 0-19Zm0 2a7.5 7.5 0 1 0 0 15 7.5 7.5 0 0 0 0-15Zm.75 3.25v4.06l2.72 1.57a1 1 0 1 1-1 1.74l-3.22-1.86A1 1 0 0 1 11 12V7.75a1 1 0 0 1 1.75-.5Z"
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

function clockWIB(): string {
  return new Intl.DateTimeFormat("id-ID", {
    timeZone: "Asia/Jakarta",
    hour: "2-digit",
    minute: "2-digit",
    hour12: false,
  }).format(new Date());
}

export function AppChrome({ me, onLogout, children, withCtaDock = false }: Props) {
  const loc = useLocation();
  const isKKM = me.role === "kkm";
  const pad = isKKM && withCtaDock ? " has-cta-dock" : isKKM ? " has-tabbar" : "";
  const [islandOpen, setIslandOpen] = useState(false);
  const [now, setNow] = useState(clockWIB);
  const islandRef = useRef<HTMLDivElement>(null);

  const unread = useQuery({
    queryKey: ["notifications", "unread-count"],
    queryFn: fetchUnreadCount,
    enabled: isKKM,
    refetchInterval: 60_000,
  });

  useEffect(() => {
    const id = window.setInterval(() => setNow(clockWIB()), 30_000);
    return () => window.clearInterval(id);
  }, []);

  useEffect(() => {
    setIslandOpen(false);
  }, [loc.pathname]);

  useEffect(() => {
    if (!islandOpen) return;
    function onPointer(e: PointerEvent) {
      if (!islandRef.current?.contains(e.target as Node)) setIslandOpen(false);
    }
    function onKey(e: KeyboardEvent) {
      if (e.key === "Escape") setIslandOpen(false);
    }
    document.addEventListener("pointerdown", onPointer);
    document.addEventListener("keydown", onKey);
    return () => {
      document.removeEventListener("pointerdown", onPointer);
      document.removeEventListener("keydown", onKey);
    };
  }, [islandOpen]);

  function isActive(to: string, end?: boolean) {
    if (end) return loc.pathname === to;
    return loc.pathname === to || loc.pathname.startsWith(`${to}/`);
  }

  if (!isKKM) {
    return (
      <>
        <header className="navbar">
          <div className="navbar__bar">
            <Link to="/" className="navbar__title" style={{ textDecoration: "none" }}>
              BEST Fleet
            </Link>
            <button type="button" className="btn btn--plain" onClick={onLogout}>
              Keluar
            </button>
          </div>
        </header>
        <main className={`container page page-enter stack stack--lg${pad}`}>
          <Breadcrumbs />
          {children}
        </main>
      </>
    );
  }

  const unreadCount = unread.data?.count ?? 0;

  return (
    <>
      <header className="kkm-top">
        <div
          ref={islandRef}
          className={`dynamic-island${islandOpen ? " dynamic-island--open" : ""}`}
        >
          <button
            type="button"
            className="dynamic-island__hit"
            aria-expanded={islandOpen}
            aria-controls="kkm-island-panel"
            onClick={() => setIslandOpen((v) => !v)}
          >
            <span className="sr-only">Menu akun.</span>
            <span className="dynamic-island__mark">
              B
            </span>
            <span className="dynamic-island__label">BEST</span>
            <span className="dynamic-island__dot" aria-hidden="true" />
            <span className="dynamic-island__time">{now}</span>
            {unreadCount > 0 ? (
              <span className="dynamic-island__badge" aria-label={`${unreadCount} notifikasi baru`}>
                {unreadCount > 9 ? "9+" : unreadCount}
              </span>
            ) : null}
          </button>

          <div id="kkm-island-panel" className="dynamic-island__panel" hidden={!islandOpen}>
            <div className="dynamic-island__profile">
              <span className="dynamic-island__avatar" aria-hidden="true">
                {me.display_name.slice(0, 1).toUpperCase()}
              </span>
              <div className="stack stack--sm">
                <p className="dynamic-island__name">{me.display_name}</p>
                <p className="dynamic-island__role">
                  KKM
                  {me.vessel_ids.length > 0 ? ` · ${me.vessel_ids.length} kapal` : null}
                </p>
              </div>
            </div>
            <div className="dynamic-island__actions">
              <Link to="/pms" className="btn btn--tinted" onClick={() => setIslandOpen(false)}>
                Notifikasi PMS
                {unreadCount > 0 ? ` (${unreadCount})` : ""}
              </Link>
              <button type="button" className="btn btn--plain" onClick={onLogout}>
                Keluar
              </button>
            </div>
          </div>
        </div>
      </header>

      <main className={`container page page-enter stack stack--lg kkm-main${pad}`}>
        <Breadcrumbs />
        {children}
      </main>

      <nav className="tabbar" aria-label="Navigasi KKM">
        {tabs.map((tab) => {
          const active = isActive(tab.to, "end" in tab ? tab.end : false);
          const Icon = tab.icon;
          const showBadge = tab.to === "/pms" && unreadCount > 0;
          return (
            <Link
              key={tab.to}
              to={tab.to}
              className="tabbar__item"
              aria-current={active ? "page" : undefined}
            >
              <span className="tabbar__icon">
                <Icon />
                {showBadge ? <span className="tabbar__badge" aria-hidden="true" /> : null}
              </span>
              <span className="tabbar__label">{tab.label}</span>
            </Link>
          );
        })}
      </nav>
    </>
  );
}
