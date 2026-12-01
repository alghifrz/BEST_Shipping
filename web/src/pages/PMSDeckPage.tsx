import { useQuery, useQueryClient } from "@tanstack/react-query";
import { useEffect } from "react";
import { Link, useNavigate } from "react-router-dom";
import { fetchMe, logout } from "../api/auth";
import { ApiError } from "../api/client";
import { fetchDeckOverview } from "../api/pms";
import { AppChrome } from "../components/AppChrome";
import { PMSCategoryHeader } from "../components/PMSCategoryHeader";
import { actionableTaskCount } from "../lib/pms";

export function PMSDeckPage() {
  const navigate = useNavigate();
  const queryClient = useQueryClient();
  const me = useQuery({ queryKey: ["me"], queryFn: fetchMe, retry: false });
  const overview = useQuery({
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
          <p className="t-body t-secondary">Memuat akun…</p>
        </div>
      </main>
    );
  }

  return (
    <AppChrome me={me.data} onLogout={onLogout}>
      <PMSCategoryHeader
        section="PMS Deck"
        vesselName={overview.data?.vessel_name}
        description="Pilih bagian kapal untuk membuka checklist dan jadwal pemeriksaannya."
      />

      {overview.isLoading ? (
        <div className="island" role="status">
          <p className="t-body t-secondary">Memuat kategori PMS Deck…</p>
        </div>
      ) : null}

      {overview.isError ? (
        <div className="island stack stack--sm" role="alert">
          <p className="empty__title">Kategori Deck belum dapat dimuat</p>
          <p className="t-body t-secondary">
            {overview.error instanceof ApiError ? overview.error.message : "Periksa koneksi lalu coba lagi."}
          </p>
          <button type="button" className="btn btn--tinted" onClick={() => overview.refetch()}>
            Muat ulang
          </button>
        </div>
      ) : null}

      {overview.data && overview.data.categories.length === 0 ? (
        <div className="island empty">
          <p className="empty__title">Kategori Deck belum diimpor</p>
          <p className="t-body t-secondary">Hubungi admin untuk menyiapkan template PMS Deck.</p>
        </div>
      ) : null}

      {overview.data && overview.data.categories.length > 0 ? (
        <section className="pms-equipment-grid" aria-label="Kategori PMS Deck">
          {overview.data.categories.map((category) => {
            const count = actionableTaskCount(category.tasks);
            return (
              <Link key={category.id} to={`/pms/deck/${category.id}`} className="pms-equipment-card">
                <span className="pms-equipment-card__number t-num">{category.sort_order}</span>
                <h2 className="pms-equipment-card__title">{category.label}</h2>
                <span className="pms-equipment-card__status">
                  {count === 0 ? "Semua selesai" : `${count} perlu diperiksa`}
                </span>
              </Link>
            );
          })}
        </section>
      ) : null}
    </AppChrome>
  );
}
