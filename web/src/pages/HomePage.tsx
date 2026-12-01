import { useQuery, useQueryClient } from "@tanstack/react-query";
import { useEffect, useMemo, useState } from "react";
import { Link, useNavigate } from "react-router-dom";
import { fetchMe, logout } from "../api/auth";
import { ApiError } from "../api/client";
import { fetchMyReports, todayWIB } from "../api/dailyReport";
import { fetchDeckOverview, fetchEngineOverview } from "../api/pms";
import { fetchVessels } from "../api/vessels";
import { AppChrome } from "../components/AppChrome";
import { VesselPicker } from "../components/VesselPicker";
import { actionableTaskCount } from "../lib/pms";
import { pickDefaultVesselId, setPreferredVesselId } from "../lib/prefs";

function greeting(): string {
  const hour = Number(
    new Intl.DateTimeFormat("en-GB", {
      timeZone: "Asia/Jakarta",
      hour: "2-digit",
      hour12: false,
    }).format(new Date()),
  );
  if (hour < 11) return "Selamat pagi";
  if (hour < 15) return "Selamat siang";
  if (hour < 18) return "Selamat sore";
  return "Selamat malam";
}

function todayLabel(): string {
  return new Intl.DateTimeFormat("id-ID", {
    timeZone: "Asia/Jakarta",
    weekday: "long",
    day: "numeric",
    month: "long",
  }).format(new Date());
}

export function HomePage() {
  const navigate = useNavigate();
  const queryClient = useQueryClient();
  const today = todayWIB();
  const me = useQuery({
    queryKey: ["me"],
    queryFn: fetchMe,
    retry: false,
  });
  const vessels = useQuery({
    queryKey: ["vessels"],
    queryFn: fetchVessels,
    enabled: me.data?.role === "kkm",
  });
  const reports = useQuery({
    queryKey: ["daily-reports", "mine"],
    queryFn: () => fetchMyReports(40),
    enabled: me.data?.role === "kkm",
  });
  const [vesselId, setVesselId] = useState("");
  const engine = useQuery({
    queryKey: ["pms", "engine", vesselId],
    queryFn: () => fetchEngineOverview(vesselId),
    enabled: me.data?.role === "kkm" && vesselId !== "",
  });
  const deck = useQuery({
    queryKey: ["pms", "deck", vesselId],
    queryFn: () => fetchDeckOverview(vesselId),
    enabled: me.data?.role === "kkm" && vesselId !== "",
  });

  useEffect(() => {
    if (me.error instanceof ApiError && me.error.code === "unauthorized") {
      navigate("/masuk", { replace: true });
    }
  }, [me.error, navigate]);

  useEffect(() => {
    if (me.data?.role === "admin") {
      navigate("/admin", { replace: true });
    }
  }, [me.data, navigate]);

  useEffect(() => {
    const list = vessels.data?.items ?? [];
    if (!list.length) return;
    const next = pickDefaultVesselId(list.map((vessel) => vessel.id));
    if (!vesselId || !list.some((vessel) => vessel.id === vesselId)) {
      setVesselId(next);
    }
  }, [vessels.data, vesselId]);

  const firstName = useMemo(() => {
    if (!me.data) return "";
    return me.data.display_name.split(" ")[0] || me.data.display_name;
  }, [me.data]);

  const selectedVessel = useMemo(
    () => vessels.data?.items.find((vessel) => vessel.id === vesselId),
    [vessels.data, vesselId],
  );

  const todayReport = useMemo(() => {
    if (!reports.data || !vesselId) return null;
    return reports.data.items.find((report) => report.vessel_id === vesselId && report.report_date === today) ?? null;
  }, [reports.data, vesselId, today]);

  const engineTasks = engine.data?.equipment.flatMap((item) => item.tasks) ?? [];
  const deckTasks = deck.data?.categories.flatMap((item) => item.tasks) ?? [];
  const engineDue = actionableTaskCount(engineTasks);
  const deckDue = actionableTaskCount(deckTasks);
  const pmsLoading = engine.isLoading || deck.isLoading || vesselId === "";
  const statusError = vessels.isError || reports.isError || engine.isError || deck.isError;

  async function onLogout() {
    await logout();
    queryClient.clear();
    navigate("/masuk", { replace: true });
  }

  if (me.isLoading || !me.data || me.data.role === "admin") {
    return (
      <main className="container page">
        <div className="island">
          <p className="t-body t-secondary">Memuat beranda…</p>
        </div>
      </main>
    );
  }

  return (
    <AppChrome me={me.data} onLogout={onLogout}>
      <header className="home-welcome">
        <div>
          <p className="home-welcome__date">{todayLabel()}</p>
          <h1>{greeting()}, {firstName}</h1>
          <p className="home-welcome__copy">Pantau laporan harian dan pekerjaan perawatan kapal.</p>
        </div>
        {selectedVessel ? <span className="home-vessel-tag">{selectedVessel.name}</span> : null}
      </header>

      {vessels.isError ? (
        <div className="home-alert" role="alert">
          <div>
            <p className="home-alert__title">Kapal belum dapat dimuat</p>
            <p>Periksa koneksi lalu coba lagi.</p>
          </div>
          <button type="button" className="btn btn--tinted" onClick={() => vessels.refetch()}>
            Muat ulang
          </button>
        </div>
      ) : null}

      {(vessels.data?.items.length ?? 0) > 1 ? (
        <VesselPicker
          vessels={vessels.data?.items ?? []}
          value={vesselId}
          label="Kapal aktif"
          onChange={(id) => {
            setVesselId(id);
            setPreferredVesselId(id);
          }}
        />
      ) : null}

      <section
        className={`home-daily${todayReport ? " home-daily--done" : " home-daily--pending"}`}
        aria-labelledby="home-daily-title"
      >
        <div className="home-daily__top">
          <span className="home-daily__mark" aria-hidden="true">
            <svg viewBox="0 0 24 24">
              <path
                fill="currentColor"
                d="M9 3.5h6a1.5 1.5 0 0 1 1.5 1.5v1H18a2 2 0 0 1 2 2V19a2 2 0 0 1-2 2H6a2 2 0 0 1-2-2V8a2 2 0 0 1 2-2h1.5V5A1.5 1.5 0 0 1 9 3.5Zm0 2.5V5h6v1H9Z"
              />
            </svg>
          </span>
          <span className="home-daily__date">{today}</span>
        </div>
        <div className="home-daily__body">
          <p>Daily Report</p>
          <h2 id="home-daily-title">
            {reports.isLoading ? "Memeriksa laporan…" : todayReport ? "Laporan sudah dikirim" : "Laporan belum dikirim"}
          </h2>
          <p>
            {todayReport
              ? "Data hari ini sudah tersimpan dan masih dapat diperbarui."
              : "Isi pemeriksaan kapal agar laporan hari ini tercatat."}
          </p>
        </div>
        <Link to={todayReport ? `/laporan/${todayReport.id}` : "/laporan"} className="home-daily__action">
          {todayReport ? "Lihat laporan" : "Isi laporan"}
        </Link>
      </section>

      {statusError ? (
        <div className="home-alert" role="alert">
          <div>
            <p className="home-alert__title">Sebagian status belum tersedia</p>
            <p>Aksi utama tetap dapat digunakan.</p>
          </div>
        </div>
      ) : null}

      <section className="home-maintenance" aria-labelledby="home-maintenance-title">
        <div className="home-section-heading">
          <div>
            <p>Perawatan berkala</p>
            <h2 id="home-maintenance-title">PMS kapal</h2>
          </div>
          <Link to="/pms">Lihat semua</Link>
        </div>

        <div className="home-maintenance__list">
          <Link to="/pms/engine" className="home-maintenance__row">
            <span className="home-maintenance__mark home-maintenance__mark--engine" aria-hidden="true">ME</span>
            <span className="home-maintenance__copy">
              <strong>Engine</strong>
              <span>15 kategori peralatan</span>
            </span>
            <span className="home-maintenance__metric">
              <strong className="t-num">{pmsLoading ? "…" : engineDue}</strong>
              <span>perlu dicek</span>
            </span>
          </Link>

          <Link to="/pms/deck" className="home-maintenance__row">
            <span className="home-maintenance__mark home-maintenance__mark--deck" aria-hidden="true">DK</span>
            <span className="home-maintenance__copy">
              <strong>Deck</strong>
              <span>21 kategori perawatan</span>
            </span>
            <span className="home-maintenance__metric">
              <strong className="t-num">{pmsLoading ? "…" : deckDue}</strong>
              <span>perlu dicek</span>
            </span>
          </Link>
        </div>
      </section>

      <Link to="/riwayat" className="home-history-link">
        <span>
          <strong>Riwayat laporan</strong>
          <small>Lihat laporan yang sudah dikirim</small>
        </span>
        <span aria-hidden="true">›</span>
      </Link>
    </AppChrome>
  );
}
