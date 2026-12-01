import { useQuery, useQueryClient } from "@tanstack/react-query";
import { useEffect } from "react";
import { Link, useNavigate } from "react-router-dom";
import { fetchMe, logout } from "../api/auth";
import { ApiError } from "../api/client";
import { fetchDeckOverview, fetchEngineOverview } from "../api/pms";
import { AppChrome } from "../components/AppChrome";
import { actionableTaskCount } from "../lib/pms";

export function PMSMinePage() {
  const navigate = useNavigate();
  const queryClient = useQueryClient();
  const me = useQuery({ queryKey: ["me"], queryFn: fetchMe, retry: false });
  const engine = useQuery({
    queryKey: ["pms", "engine"],
    queryFn: () => fetchEngineOverview(),
    enabled: me.data?.role === "kkm",
  });
  const deck = useQuery({
    queryKey: ["pms", "deck"],
    queryFn: () => fetchDeckOverview(),
    enabled: me.data?.role === "kkm",
  });
  useEffect(() => {
    if (me.error instanceof ApiError && me.error.code === "unauthorized") {
      navigate("/masuk", { replace: true });
    }
  }, [me.error, navigate]);

  useEffect(() => {
    if (me.data?.role === "admin") navigate("/admin/pms", { replace: true });
  }, [me.data, navigate]);

  async function onLogout() {
    await logout();
    queryClient.clear();
    navigate("/masuk", { replace: true });
  }

  if (!me.data) {
    return (
      <main className="container page">
        <div className="island">
          <p className="t-body t-secondary">Memuat…</p>
        </div>
      </main>
    );
  }

  const engineTasks = engine.data?.equipment.flatMap((item) => item.tasks) ?? [];
  const deckTasks = deck.data?.categories.flatMap((item) => item.tasks) ?? [];
  const engineDue = actionableTaskCount(engineTasks);
  const deckDue = actionableTaskCount(deckTasks);
  const totalDue = engineDue + deckDue;
  const isLoading = engine.isLoading || deck.isLoading;
  const hasError = engine.isError || deck.isError;
  const vesselName = engine.data?.vessel_name ?? deck.data?.vessel_name;

  return (
    <AppChrome me={me.data} onLogout={onLogout}>
      <header className="pms-hub-hero">
        <div className="pms-hub-hero__copy">
          <p className="pms-hub-hero__eyebrow">{vesselName ?? "Perawatan kapal"}</p>
          <h1>PMS</h1>
          <p>Pilih area kerja dan selesaikan pemeriksaan yang sudah jatuh tempo.</p>
        </div>
        <div className="pms-hub-hero__metric" aria-live="polite">
          <strong className="t-num">{isLoading ? "…" : totalDue}</strong>
          <span>{totalDue === 0 && !isLoading ? "semua selesai" : "perlu dicek"}</span>
        </div>
      </header>

      {hasError ? (
        <div className="pms-hub-notice" role="alert">
          <div>
            <p className="pms-hub-notice__title">Status belum dapat diperbarui</p>
            <p>Coba lagi untuk melihat jumlah pekerjaan terbaru.</p>
          </div>
          <button
            type="button"
            className="btn btn--tinted"
            onClick={() => {
              engine.refetch();
              deck.refetch();
            }}
          >
            Muat ulang
          </button>
        </div>
      ) : null}

      <section className="pms-hub-section">
        <div className="pms-hub-section__heading">
          <h2>Pilih departemen</h2>
          <span>36 kategori</span>
        </div>
        <div className="pms-hub-grid">
          <Link to="/pms/engine" className="pms-hub-card pms-hub-card--engine">
            <span className="pms-hub-card__mark" aria-hidden="true">ME</span>
            <div className="pms-hub-card__copy">
              <p className="pms-hub-card__kicker">15 kategori</p>
              <h3>Engine</h3>
              <p>Mesin utama, bantu, pompa, dan perlengkapan engine.</p>
            </div>
            <div className="pms-hub-card__footer">
              <span>
                <strong className="t-num">{engine.isLoading ? "…" : engineDue}</strong>
                {" "}perlu dicek
              </span>
              <span className="pms-hub-card__open">Buka</span>
            </div>
          </Link>

          <Link to="/pms/deck" className="pms-hub-card pms-hub-card--deck">
            <span className="pms-hub-card__mark" aria-hidden="true">DK</span>
            <div className="pms-hub-card__copy">
              <p className="pms-hub-card__kicker">21 kategori</p>
              <h3>Deck</h3>
              <p>Area dek, keselamatan, navigasi, dan perlengkapan kapal.</p>
            </div>
            <div className="pms-hub-card__footer">
              <span>
                <strong className="t-num">{deck.isLoading ? "…" : deckDue}</strong>
                {" "}perlu dicek
              </span>
              <span className="pms-hub-card__open">Buka</span>
            </div>
          </Link>
        </div>
      </section>
    </AppChrome>
  );
}
