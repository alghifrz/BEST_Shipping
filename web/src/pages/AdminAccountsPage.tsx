import { useMutation, useQuery, useQueryClient } from "@tanstack/react-query";
import { useEffect, useMemo, useState } from "react";
import { useNavigate } from "react-router-dom";
import {
  createAdminUser,
  createAdminVessel,
  fetchAdminUsers,
  fetchAdminVessels,
  resetAdminUserPassword,
  updateAdminUser,
  updateAdminVessel,
  type AdminUser,
  type AdminVessel,
} from "../api/adminUsers";
import { fetchMe, logout } from "../api/auth";
import { ApiError } from "../api/client";
import { AdminShell } from "../components/AdminShell";

type Tab = "users" | "vessels";

export function AdminAccountsPage() {
  const navigate = useNavigate();
  const queryClient = useQueryClient();
  const me = useQuery({ queryKey: ["me"], queryFn: fetchMe, retry: false });
  const [tab, setTab] = useState<Tab>("users");
  const [msg, setMsg] = useState<string | null>(null);
  const [err, setErr] = useState<string | null>(null);

  const users = useQuery({
    queryKey: ["admin-users"],
    queryFn: fetchAdminUsers,
    enabled: me.data?.role === "admin",
  });
  const vessels = useQuery({
    queryKey: ["admin-vessels"],
    queryFn: fetchAdminVessels,
    enabled: me.data?.role === "admin",
  });

  const [editUser, setEditUser] = useState<AdminUser | null>(null);
  const [creating, setCreating] = useState(false);
  const [username, setUsername] = useState("");
  const [password, setPassword] = useState("");
  const [displayName, setDisplayName] = useState("");
  const [role, setRole] = useState<"kkm" | "admin">("kkm");
  const [active, setActive] = useState(true);
  const [vesselIds, setVesselIds] = useState<string[]>([]);
  const [resetPw, setResetPw] = useState("");

  const [vesselForm, setVesselForm] = useState<AdminVessel | null>(null);
  const [newVesselName, setNewVesselName] = useState("");
  const [newVesselActive, setNewVesselActive] = useState(true);

  useEffect(() => {
    if (me.error instanceof ApiError && me.error.code === "unauthorized") {
      navigate("/masuk", { replace: true });
    }
  }, [me.error, navigate]);

  useEffect(() => {
    if (me.data?.role === "kkm") navigate("/laporan", { replace: true });
  }, [me.data, navigate]);

  const vesselOptions = useMemo(() => vessels.data?.items ?? [], [vessels.data]);

  function startCreate() {
    setCreating(true);
    setEditUser(null);
    setUsername("");
    setPassword("");
    setDisplayName("");
    setRole("kkm");
    setActive(true);
    setVesselIds([]);
    setResetPw("");
    setMsg(null);
    setErr(null);
  }

  function startEdit(u: AdminUser) {
    setCreating(false);
    setEditUser(u);
    setUsername(u.username);
    setPassword("");
    setDisplayName(u.display_name);
    setRole(u.role === "admin" ? "admin" : "kkm");
    setActive(u.is_active);
    setVesselIds(u.vessel_ids ?? []);
    setResetPw("");
    setMsg(null);
    setErr(null);
  }

  function toggleVessel(id: string) {
    setVesselIds((prev) => (prev.includes(id) ? prev.filter((x) => x !== id) : [...prev, id]));
  }

  const saveUser = useMutation({
    mutationFn: async () => {
      if (creating) {
        return createAdminUser({
          username,
          password,
          display_name: displayName,
          role,
          is_active: active,
          vessel_ids: role === "kkm" ? vesselIds : [],
        });
      }
      if (!editUser) throw new Error("no user");
      return updateAdminUser(editUser.id, {
        display_name: displayName,
        role,
        is_active: active,
        vessel_ids: role === "kkm" ? vesselIds : [],
      });
    },
    onSuccess: async () => {
      setMsg(creating ? "Akun dibuat." : "Akun diperbarui.");
      setErr(null);
      setCreating(false);
      setEditUser(null);
      await queryClient.invalidateQueries({ queryKey: ["admin-users"] });
      await queryClient.invalidateQueries({ queryKey: ["vessels"] });
    },
    onError: (e) => {
      setMsg(null);
      setErr(e instanceof ApiError ? e.message : "Gagal menyimpan akun.");
    },
  });

  const doReset = useMutation({
    mutationFn: async () => {
      if (!editUser) throw new Error("no user");
      await resetAdminUserPassword(editUser.id, resetPw);
    },
    onSuccess: () => {
      setMsg("Kata sandi direset.");
      setErr(null);
      setResetPw("");
    },
    onError: (e) => {
      setMsg(null);
      setErr(e instanceof ApiError ? e.message : "Gagal reset kata sandi.");
    },
  });

  const saveVessel = useMutation({
    mutationFn: async () => {
      if (vesselForm) {
        return updateAdminVessel(vesselForm.id, {
          name: vesselForm.name,
          is_active: vesselForm.is_active,
        });
      }
      return createAdminVessel({ name: newVesselName, is_active: newVesselActive });
    },
    onSuccess: async () => {
      setMsg(vesselForm ? "Kapal diperbarui." : "Kapal ditambahkan.");
      setErr(null);
      setVesselForm(null);
      setNewVesselName("");
      setNewVesselActive(true);
      await queryClient.invalidateQueries({ queryKey: ["admin-vessels"] });
      await queryClient.invalidateQueries({ queryKey: ["vessels"] });
    },
    onError: (e) => {
      setMsg(null);
      setErr(e instanceof ApiError ? e.message : "Gagal menyimpan kapal.");
    },
  });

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

  return (
    <AdminShell me={me.data} onLogout={onLogout}>
      <header className="admin-hero stack stack--sm">
        <h1 className="t-title-1">Akun & kapal</h1>
        <p className="t-subhead t-secondary">Kelola KKM, admin, dan penugasan kapal.</p>
      </header>

      <div className="admin-seg" role="group" aria-label="Tab akun">
        <button
          type="button"
          className={`admin-seg__item${tab === "users" ? " admin-seg__item--active" : ""}`}
          onClick={() => setTab("users")}
        >
          Pengguna
        </button>
        <button
          type="button"
          className={`admin-seg__item${tab === "vessels" ? " admin-seg__item--active" : ""}`}
          onClick={() => setTab("vessels")}
        >
          Kapal
        </button>
      </div>

      {msg ? <p className="t-body">{msg}</p> : null}
      {err ? (
        <p className="field__error" role="alert">
          {err}
        </p>
      ) : null}

      {tab === "users" ? (
        <div className="dash-grid">
          <section className="island stack">
            <div className="row row--between">
              <h2 className="t-headline">Daftar akun</h2>
              <button type="button" className="btn btn--tinted" onClick={startCreate}>
                Tambah akun
              </button>
            </div>
            {users.isLoading ? <p className="t-body t-secondary">Memuat…</p> : null}
            <div className="list">
              {(users.data?.items ?? []).map((u) => (
                <button key={u.id} type="button" className="list__row" onClick={() => startEdit(u)}>
                  <div className="stack stack--sm" style={{ flex: 1, minWidth: 0 }}>
                    <span className="list__title">{u.display_name}</span>
                    <span className="t-footnote t-secondary">
                      {u.username} · {u.role}
                      {!u.is_active ? " · nonaktif" : ""}
                    </span>
                  </div>
                  <span className={u.is_active ? "badge badge--success" : "badge badge--danger"}>
                    {u.is_active ? "Aktif" : "Nonaktif"}
                  </span>
                </button>
              ))}
            </div>
          </section>

          {(creating || editUser) && (
            <section className="island stack">
              <h2 className="t-headline">{creating ? "Akun baru" : `Edit · ${editUser?.username}`}</h2>
              {creating ? (
                <div className="field">
                  <label className="field__label" htmlFor="username">
                    Username
                  </label>
                  <input
                    id="username"
                    className="input"
                    value={username}
                    onChange={(e) => setUsername(e.target.value)}
                    autoComplete="off"
                  />
                </div>
              ) : null}
              {creating ? (
                <div className="field">
                  <label className="field__label" htmlFor="password">
                    Kata sandi awal
                  </label>
                  <input
                    id="password"
                    className="input"
                    type="password"
                    value={password}
                    onChange={(e) => setPassword(e.target.value)}
                  />
                </div>
              ) : null}
              <div className="field">
                <label className="field__label" htmlFor="display">
                  Nama tampilan
                </label>
                <input
                  id="display"
                  className="input"
                  value={displayName}
                  onChange={(e) => setDisplayName(e.target.value)}
                />
              </div>
              <div className="field">
                <label className="field__label" htmlFor="role">
                  Peran
                </label>
                <select
                  id="role"
                  className="select"
                  value={role}
                  onChange={(e) => setRole(e.target.value as "kkm" | "admin")}
                >
                  <option value="kkm">KKM</option>
                  <option value="admin">Admin</option>
                </select>
              </div>
              <label className="check">
                <input type="checkbox" checked={active} onChange={(e) => setActive(e.target.checked)} />
                <span>Akun aktif</span>
              </label>
              {role === "kkm" ? (
                <div className="stack stack--sm">
                  <p className="field__label">Kapal ditugaskan</p>
                  {vesselOptions.length === 0 ? (
                    <p className="t-footnote t-secondary">Belum ada kapal — buat di tab Kapal.</p>
                  ) : (
                    vesselOptions.map((v) => (
                      <label key={v.id} className="check">
                        <input
                          type="checkbox"
                          checked={vesselIds.includes(v.id)}
                          onChange={() => toggleVessel(v.id)}
                        />
                        <span>
                          {v.name}
                          {!v.is_active ? " (nonaktif)" : ""}
                        </span>
                      </label>
                    ))
                  )}
                </div>
              ) : null}
              <div className="row row--wrap">
                <button
                  type="button"
                  className="btn"
                  disabled={saveUser.isPending}
                  onClick={() => saveUser.mutate()}
                >
                  {saveUser.isPending ? "Menyimpan…" : "Simpan"}
                </button>
                <button
                  type="button"
                  className="btn btn--plain"
                  onClick={() => {
                    setCreating(false);
                    setEditUser(null);
                  }}
                >
                  Batal
                </button>
              </div>
              {editUser ? (
                <div className="stack stack--sm" style={{ marginTop: "1rem" }}>
                  <p className="t-caption t-muted">Reset kata sandi</p>
                  <input
                    className="input"
                    type="password"
                    placeholder="Kata sandi baru"
                    value={resetPw}
                    onChange={(e) => setResetPw(e.target.value)}
                  />
                  <button
                    type="button"
                    className="btn btn--tinted"
                    disabled={doReset.isPending || resetPw.length < 6}
                    onClick={() => doReset.mutate()}
                  >
                    {doReset.isPending ? "…" : "Reset password"}
                  </button>
                </div>
              ) : null}
            </section>
          )}
        </div>
      ) : (
        <div className="dash-grid">
          <section className="island stack">
            <h2 className="t-headline">Daftar kapal</h2>
            <div className="list">
              {(vessels.data?.items ?? []).map((v) => (
                <button
                  key={v.id}
                  type="button"
                  className="list__row"
                  onClick={() => {
                    setVesselForm({ ...v });
                    setMsg(null);
                    setErr(null);
                  }}
                >
                  <span className="list__title">{v.name}</span>
                  <span className={v.is_active ? "badge badge--success" : "badge badge--danger"}>
                    {v.is_active ? "Aktif" : "Nonaktif"}
                  </span>
                </button>
              ))}
            </div>
          </section>
          <section className="island stack">
            <h2 className="t-headline">{vesselForm ? "Edit kapal" : "Tambah kapal"}</h2>
            {vesselForm ? (
              <>
                <div className="field">
                  <label className="field__label" htmlFor="vname">
                    Nama
                  </label>
                  <input
                    id="vname"
                    className="input"
                    value={vesselForm.name}
                    onChange={(e) => setVesselForm({ ...vesselForm, name: e.target.value })}
                  />
                </div>
                <label className="check">
                  <input
                    type="checkbox"
                    checked={vesselForm.is_active}
                    onChange={(e) => setVesselForm({ ...vesselForm, is_active: e.target.checked })}
                  />
                  <span>Kapal aktif</span>
                </label>
              </>
            ) : (
              <>
                <div className="field">
                  <label className="field__label" htmlFor="nvname">
                    Nama
                  </label>
                  <input
                    id="nvname"
                    className="input"
                    value={newVesselName}
                    onChange={(e) => setNewVesselName(e.target.value)}
                    placeholder="TB. VOYAGER 8"
                  />
                </div>
                <label className="check">
                  <input
                    type="checkbox"
                    checked={newVesselActive}
                    onChange={(e) => setNewVesselActive(e.target.checked)}
                  />
                  <span>Kapal aktif</span>
                </label>
              </>
            )}
            <div className="row row--wrap">
              <button
                type="button"
                className="btn"
                disabled={saveVessel.isPending}
                onClick={() => saveVessel.mutate()}
              >
                {saveVessel.isPending ? "Menyimpan…" : "Simpan"}
              </button>
              {vesselForm ? (
                <button type="button" className="btn btn--plain" onClick={() => setVesselForm(null)}>
                  Batal
                </button>
              ) : null}
            </div>
          </section>
        </div>
      )}
    </AdminShell>
  );
}
