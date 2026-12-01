import { useQuery, useQueryClient } from "@tanstack/react-query";
import { useEffect } from "react";
import { Link, useNavigate } from "react-router-dom";
import { fetchMe, logout } from "../api/auth";
import { ApiError } from "../api/client";
import { fetchEngineOverview } from "../api/pms";
import type { EngineEquipment } from "../api/pms";
import { AppChrome } from "../components/AppChrome";
import { PMSCategoryHeader } from "../components/PMSCategoryHeader";
import { actionableTaskCount } from "../lib/pms";

function actionableCount(equipment: EngineEquipment): number {
  return actionableTaskCount(equipment.tasks);
}

export function PMSEnginePage() {
  const navigate = useNavigate();
  const queryClient = useQueryClient();
  const me = useQuery({ queryKey: ["me"], queryFn: fetchMe, retry: false });
  const overview = useQuery({
    queryKey: ["pms", "engine"],
    queryFn: () => fetchEngineOverview(),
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
        section="PMS Engine"
        vesselName={overview.data?.vessel_name}
        description="Pilih peralatan untuk melihat pekerjaan dan jadwal pemeriksaannya."
      />

      {overview.isLoading ? (
        <div className="island" role="status">
          <p className="t-body t-secondary">Memuat kategori PMS Engine…</p>
        </div>
      ) : null}

      {overview.isError ? (
        <div className="island stack stack--sm" role="alert">
          <p className="empty__title">Kategori belum dapat dimuat</p>
          <p className="t-body t-secondary">
            {overview.error instanceof ApiError ? overview.error.message : "Periksa koneksi lalu coba lagi."}
          </p>
          <button type="button" className="btn btn--tinted" onClick={() => overview.refetch()}>
            Muat ulang
          </button>
        </div>
      ) : null}

      {overview.data && overview.data.equipment.length === 0 ? (
        <div className="island empty">
          <p className="empty__title">Peralatan belum disiapkan</p>
          <p className="t-body t-secondary">Hubungi admin untuk menyiapkan kategori PMS kapal ini.</p>
        </div>
      ) : null}

      {overview.data && overview.data.equipment.length > 0 ? (
        <section className="pms-equipment-grid" aria-label="Kategori PMS Engine">
          {overview.data.equipment.map((equipment) => {
            const count = actionableCount(equipment);
            if (!equipment.is_active) {
              return (
                <article key={equipment.id} className="pms-equipment-card pms-equipment-card--inactive">
                  <span className="pms-equipment-card__number t-num">{equipment.sort_order}</span>
                  <h2 className="pms-equipment-card__title">{equipment.label}</h2>
                  <span className="pms-equipment-card__status">Tidak tersedia</span>
                </article>
              );
            }
            return (
              <Link key={equipment.id} to={`/pms/engine/${equipment.id}`} className="pms-equipment-card">
                <span className="pms-equipment-card__number t-num">{equipment.sort_order}</span>
                <h2 className="pms-equipment-card__title">{equipment.label}</h2>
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
