import { useMutation, useQuery, useQueryClient } from "@tanstack/react-query";
import { useEffect, useMemo, useRef, useState } from "react";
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
import { AdminEditDeleteButtons } from "../components/AdminItemActions";
import { AdminShell } from "../components/AdminShell";

type Tab = "users" | "vessels";
type UserFormMode = { kind: "create" } | { kind: "edit"; user: AdminUser };

function vesselAssignmentLabel(user: AdminUser, vessels: AdminVessel[]): string {
  if (user.role !== "kkm") return "—";
  const names = (user.vessel_ids ?? [])
    .map((id) => vessels.find((v) => v.id === id)?.name)
    .filter(Boolean);
  if (names.length === 0) return "Belum ditugaskan";
  return names.join(", ");
}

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

  const [userForm, setUserForm] = useState<UserFormMode | null>(null);
  const [username, setUsername] = useState("");
  const [password, setPassword] = useState("");
  const [displayName, setDisplayName] = useState("");
  const [role, setRole] = useState<"kkm" | "admin">("kkm");
  const [active, setActive] = useState(true);
  const [vesselIds, setVesselIds] = useState<string[]>([]);
  const [resetPw, setResetPw] = useState("");

  const [vesselEdit, setVesselEdit] = useState<AdminVessel | null>(null);
  const [newVesselName, setNewVesselName] = useState("");
  const [newVesselActive, setNewVesselActive] = useState(true);

  const userDialogRef = useRef<HTMLDialogElement>(null);
  const vesselDialogRef = useRef<HTMLDialogElement>(null);

  useEffect(() => {
    if (me.error instanceof ApiError && me.error.code === "unauthorized") {
      navigate("/masuk", { replace: true });
    }
  }, [me.error, navigate]);

  useEffect(() => {
    if (me.data?.role === "kkm") navigate("/laporan", { replace: true });
  }, [me.data, navigate]);

  useEffect(() => {
    if (userForm) {
      if (!userDialogRef.current?.open) userDialogRef.current?.showModal();
    } else {
      userDialogRef.current?.close();
    }
  }, [userForm]);

  useEffect(() => {
    if (vesselEdit) {
      if (!vesselDialogRef.current?.open) vesselDialogRef.current?.showModal();
    } else {
      vesselDialogRef.current?.close();
    }
  }, [vesselEdit]);

  const vesselOptions = useMemo(() => vessels.data?.items ?? [], [vessels.data]);
  const userItems = users.data?.items ?? [];
  const vesselItems = vessels.data?.items ?? [];

  const userStats = useMemo(
    () => ({
      total: userItems.length,
      active: userItems.filter((u) => u.is_active).length,
      kkm: userItems.filter((u) => u.role === "kkm").length,
    }),
    [userItems],
  );

  const vesselStats = useMemo(
    () => ({
      total: vesselItems.length,
      active: vesselItems.filter((v) => v.is_active).length,
    }),
    [vesselItems],
  );

  function openCreateUser() {
    setUserForm({ kind: "create" });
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

  function openEditUser(u: AdminUser) {
    setUserForm({ kind: "edit", user: u });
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

  function closeUserForm() {
    userDialogRef.current?.close();
    setUserForm(null);
  }

  function toggleVessel(id: string) {
    setVesselIds((prev) => (prev.includes(id) ? prev.filter((x) => x !== id) : [...prev, id]));
  }

  const saveUser = useMutation({
    mutationFn: async () => {
      if (userForm?.kind === "create") {
        return createAdminUser({
          username,
          password,
          display_name: displayName,
          role,
          is_active: active,
          vessel_ids: role === "kkm" ? vesselIds : [],
        });
      }
      if (userForm?.kind !== "edit") throw new Error("no user");
      return updateAdminUser(userForm.user.id, {
        display_name: displayName,
        role,
        is_active: active,
        vessel_ids: role === "kkm" ? vesselIds : [],
      });
    },
    onSuccess: async () => {
      setMsg(userForm?.kind === "create" ? "Akun dibuat." : "Akun diperbarui.");
      setErr(null);
      closeUserForm();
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
      if (userForm?.kind !== "edit") throw new Error("no user");
      await resetAdminUserPassword(userForm.user.id, resetPw);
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

  const deactivateUser = useMutation({
    mutationFn: async (u: AdminUser) =>
      updateAdminUser(u.id, {
        display_name: u.display_name,
        role: u.role === "admin" ? "admin" : "kkm",
        is_active: false,
        vessel_ids: u.vessel_ids ?? [],
      }),
    onSuccess: async () => {
      setMsg("Akun dinonaktifkan.");
      setErr(null);
      await queryClient.invalidateQueries({ queryKey: ["admin-users"] });
    },
    onError: (e) => {
      setMsg(null);
      setErr(e instanceof ApiError ? e.message : "Gagal menonaktifkan akun.");
    },
  });

  const deactivateVessel = useMutation({
    mutationFn: async (v: AdminVessel) =>
      updateAdminVessel(v.id, { name: v.name, is_active: false }),
    onSuccess: async () => {
      setMsg("Kapal dinonaktifkan.");
      setErr(null);
      await queryClient.invalidateQueries({ queryKey: ["admin-vessels"] });
      await queryClient.invalidateQueries({ queryKey: ["vessels"] });
    },
    onError: (e) => {
      setMsg(null);
      setErr(e instanceof ApiError ? e.message : "Gagal menonaktifkan kapal.");
    },
  });

  function deactivateUserConfirm(u: AdminUser) {
    if (u.id === me.data?.id) {
      setErr("Tidak dapat menonaktifkan akun yang sedang dipakai.");
      return;
    }
    if (!u.is_active) {
      setErr("Akun sudah nonaktif.");
      return;
    }
    const ok = window.confirm(`Nonaktifkan akun "${u.display_name}" (${u.username})?`);
    if (!ok) return;
    deactivateUser.mutate(u);
  }

  function deactivateVesselConfirm(v: AdminVessel) {
    if (!v.is_active) {
      setErr("Kapal sudah nonaktif.");
      return;
    }
    const ok = window.confirm(`Nonaktifkan kapal "${v.name}"?`);
    if (!ok) return;
    deactivateVessel.mutate(v);
  }

  const saveVessel = useMutation({
    mutationFn: async () => {
      if (vesselEdit) {
        return updateAdminVessel(vesselEdit.id, {
          name: vesselEdit.name,
          is_active: vesselEdit.is_active,
        });
      }
      return createAdminVessel({ name: newVesselName, is_active: newVesselActive });
    },
    onSuccess: async () => {
      setMsg(vesselEdit ? "Kapal diperbarui." : "Kapal ditambahkan.");
      setErr(null);
      if (vesselEdit) {
        vesselDialogRef.current?.close();
        setVesselEdit(null);
      } else {
        setNewVesselName("");
        setNewVesselActive(true);
      }
      await queryClient.invalidateQueries({ queryKey: ["admin-vessels"] });
      await queryClient.invalidateQueries({ queryKey: ["vessels"] });
    },
    onError: (e) => {
      setMsg(null);
      setErr(e instanceof ApiError ? e.message : "Gagal menyimpan kapal.");
    },
  });

  function closeVesselEdit() {
    vesselDialogRef.current?.close();
    setVesselEdit(null);
  }

  async function onLogout() {
    await logout();
    queryClient.clear();
    navigate("/masuk", { replace: true });
  }

  if (!me.data) {
    return (
      <main className="container page">
        <div className="island">
          <p className="t-footnote t-secondary">Memuat…</p>
        </div>
      </main>
    );
  }

  const editingUser = userForm?.kind === "edit" ? userForm.user : null;
  const creatingUser = userForm?.kind === "create";

  return (
    <AdminShell me={me.data} onLogout={onLogout}>
      <header className="admin-dashboard-header">
        <div>
          <p>Kelola akses</p>
          <h1>Akun &amp; kapal</h1>
          <span>Buat dan ubah akun KKM atau admin, reset kata sandi, serta daftar kapal untuk penugasan.</span>
        </div>
        <div className="row row--wrap admin-legend">
          {tab === "users" ? (
            <>
              <span className="badge badge--info">{userStats.kkm} KKM</span>
              <span className="badge">{userStats.active} aktif</span>
              <span className="badge">{userStats.total} pengguna</span>
            </>
          ) : (
            <>
              <span className="badge badge--info">{vesselStats.active} kapal aktif</span>
              <span className="badge">{vesselStats.total} kapal</span>
            </>
          )}
        </div>
      </header>

      {msg ? (
        <p className="daily-draft-hint" role="status">
          {msg}
        </p>
      ) : null}
      {err ? (
        <p className="field__error" role="alert">
          {err}
        </p>
      ) : null}

      <section className="island admin-filters stack">
        <div className="admin-seg" role="group" aria-label="Bagian kelola">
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
        <p className="t-footnote t-secondary">
          {tab === "users"
            ? "KKM hanya dapat mengakses kapal yang ditugaskan. Nonaktifkan akun alih-alih menghapus."
            : "Kapal nonaktif tidak muncul di penugasan baru tetapi riwayat tetap ada."}
        </p>
      </section>

      {tab === "users" ? (
        <>
          {users.isLoading ? (
            <section className="admin-dashboard-loading" role="status">
              Memuat daftar pengguna…
            </section>
          ) : null}
          {users.isError ? (
            <p className="field__error" role="alert">
              {users.error instanceof ApiError ? users.error.message : "Gagal memuat pengguna."}
            </p>
          ) : null}

          {!users.isLoading && !users.isError ? (
            <section className="admin-dashboard-panel">
              <div className="admin-panel-heading admin-panel-heading--action">
                <div>
                  <p>Daftar</p>
                  <h2>Pengguna</h2>
                </div>
                <button type="button" className="btn btn--tinted" onClick={openCreateUser}>
                  Tambah akun
                </button>
              </div>

              {userItems.length === 0 ? (
                <div className="admin-panel-empty">
                  <strong>Belum ada akun</strong>
                  <span>Buat akun KKM pertama untuk demo atau operasi.</span>
                </div>
              ) : (
                <div className="table-wrap admin-template-table-wrap">
                  <table className="table admin-template-table">
                    <thead>
                      <tr>
                        <th className="num" scope="col">
                          No
                        </th>
                        <th scope="col">Nama</th>
                        <th scope="col">Username</th>
                        <th scope="col">Peran</th>
                        <th scope="col">Kapal</th>
                        <th scope="col">Status</th>
                        <th className="admin-template-actions !text-center" scope="col">
                          Aksi
                        </th>
                      </tr>
                    </thead>
                    <tbody>
                      {userItems.map((u, index) => (
                        <tr key={u.id}>
                          <td className="num">{index + 1}</td>
                          <td>{u.display_name}</td>
                          <td>
                            <span className="t-footnote admin-template-code">{u.username}</span>
                          </td>
                          <td>{u.role === "admin" ? "Admin" : "KKM"}</td>
                          <td>
                            <span className="t-footnote">{vesselAssignmentLabel(u, vesselOptions)}</span>
                          </td>
                          <td>
                            <span className={u.is_active ? "badge badge--success" : "badge badge--danger"}>
                              {u.is_active ? "Aktif" : "Nonaktif"}
                            </span>
                          </td>
                          <td>
                            <AdminEditDeleteButtons
                              label={u.display_name}
                              onEdit={() => openEditUser(u)}
                              onDelete={() => deactivateUserConfirm(u)}
                              deleteDisabled={!u.is_active || u.id === me.data?.id}
                              deleteLabel="Nonaktifkan"
                            />
                          </td>
                        </tr>
                      ))}
                    </tbody>
                  </table>
                </div>
              )}
            </section>
          ) : null}
        </>
      ) : (
        <>
          {vessels.isLoading ? (
            <section className="admin-dashboard-loading" role="status">
              Memuat daftar kapal…
            </section>
          ) : null}
          {vessels.isError ? (
            <p className="field__error" role="alert">
              {vessels.error instanceof ApiError ? vessels.error.message : "Gagal memuat kapal."}
            </p>
          ) : null}

          {!vessels.isLoading && !vessels.isError ? (
            <>
              <section className="admin-dashboard-panel">
                <div className="admin-panel-heading">
                  <div>
                    <p>Daftar</p>
                    <h2>Kapal</h2>
                  </div>
                </div>

                {vesselItems.length === 0 ? (
                  <div className="admin-panel-empty">
                    <strong>Belum ada kapal</strong>
                    <span>Tambahkan kapal demo di formulir di bawah.</span>
                  </div>
                ) : (
                  <div className="table-wrap admin-template-table-wrap">
                    <table className="table admin-template-table">
                      <thead>
                        <tr>
                          <th className="num" scope="col">
                            No
                          </th>
                          <th scope="col">Nama</th>
                          <th scope="col">Status</th>
                          <th className="admin-template-actions !text-center" scope="col">
                            Aksi
                          </th>
                        </tr>
                      </thead>
                      <tbody>
                        {vesselItems.map((v, index) => (
                          <tr key={v.id}>
                            <td className="num">{index + 1}</td>
                            <td>{v.name}</td>
                            <td>
                              <span className={v.is_active ? "badge badge--success" : "badge badge--danger"}>
                                {v.is_active ? "Aktif" : "Nonaktif"}
                              </span>
                            </td>
                            <td>
                              <AdminEditDeleteButtons
                                label={v.name}
                                onEdit={() => {
                                  setVesselEdit({ ...v });
                                  setMsg(null);
                                  setErr(null);
                                }}
                                onDelete={() => deactivateVesselConfirm(v)}
                                deleteDisabled={!v.is_active}
                                deleteLabel="Nonaktifkan"
                              />
                            </td>
                          </tr>
                        ))}
                      </tbody>
                    </table>
                  </div>
                )}
              </section>

              <section className="admin-dashboard-panel stack">
                <div className="admin-panel-heading">
                  <div>
                    <p>Baru</p>
                    <h2>Tambah kapal</h2>
                  </div>
                </div>
                <div className="field">
                  <label className="field__label" htmlFor="nvname">
                    Nama kapal
                  </label>
                  <input
                    id="nvname"
                    className="input"
                    value={newVesselName}
                    onChange={(e) => setNewVesselName(e.target.value)}
                    placeholder="TB. KAPAL A"
                  />
                </div>
                <label className="admin-template-active check">
                  <input
                    type="checkbox"
                    checked={newVesselActive}
                    onChange={(e) => setNewVesselActive(e.target.checked)}
                  />
                  <span>Kapal aktif</span>
                </label>
                <div>
                  <button
                    type="button"
                    className="btn btn--tinted"
                    disabled={saveVessel.isPending || !newVesselName.trim()}
                    onClick={() => saveVessel.mutate()}
                  >
                    {saveVessel.isPending ? "Menyimpan…" : "Simpan kapal"}
                  </button>
                </div>
              </section>
            </>
          ) : null}
        </>
      )}

      <dialog
        ref={userDialogRef}
        className="modal"
        aria-labelledby="user-form-title"
        onClose={() => setUserForm(null)}
        onCancel={(e) => {
          e.preventDefault();
          closeUserForm();
        }}
      >
        {userForm ? (
          <>
            <div className="modal__header">
              <p className="banner__title" id="user-form-title">
                {creatingUser ? "Akun baru" : `Edit · ${editingUser?.username}`}
              </p>
            </div>
            <div className="modal__body stack">
              {creatingUser ? (
                <>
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
                </>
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
              <label className="admin-template-active check">
                <input type="checkbox" checked={active} onChange={(e) => setActive(e.target.checked)} />
                <span>Akun aktif</span>
              </label>
              {role === "kkm" ? (
                <div className="stack stack--sm">
                  <p className="field__label">Kapal ditugaskan</p>
                  {vesselOptions.length === 0 ? (
                    <p className="t-footnote t-secondary">Belum ada kapal. Buat di tab Kapal.</p>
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
              {editingUser ? (
                <div className="stack stack--sm admin-modal-divider">
                  <p className="field__label">Reset kata sandi</p>
                  <input
                    className="input"
                    type="password"
                    placeholder="Kata sandi baru (min. 6 karakter)"
                    value={resetPw}
                    onChange={(e) => setResetPw(e.target.value)}
                  />
                  <button
                    type="button"
                    className="btn btn--plain"
                    disabled={doReset.isPending || resetPw.length < 6}
                    onClick={() => doReset.mutate()}
                  >
                    {doReset.isPending ? "…" : "Reset kata sandi"}
                  </button>
                </div>
              ) : null}
            </div>
            <div className="modal__actions">
              <button type="button" className="btn btn--plain" onClick={closeUserForm}>
                Batal
              </button>
              <button type="button" className="btn" disabled={saveUser.isPending} onClick={() => saveUser.mutate()}>
                {saveUser.isPending ? "Menyimpan…" : "Simpan"}
              </button>
            </div>
          </>
        ) : null}
      </dialog>

      <dialog
        ref={vesselDialogRef}
        className="modal"
        aria-labelledby="vessel-form-title"
        onClose={() => setVesselEdit(null)}
        onCancel={(e) => {
          e.preventDefault();
          closeVesselEdit();
        }}
      >
        {vesselEdit ? (
          <>
            <div className="modal__header">
              <p className="banner__title" id="vessel-form-title">
                Edit kapal
              </p>
            </div>
            <div className="modal__body stack">
              <div className="field">
                <label className="field__label" htmlFor="vname">
                  Nama
                </label>
                <input
                  id="vname"
                  className="input"
                  value={vesselEdit.name}
                  onChange={(e) => setVesselEdit({ ...vesselEdit, name: e.target.value })}
                />
              </div>
              <label className="admin-template-active check">
                <input
                  type="checkbox"
                  checked={vesselEdit.is_active}
                  onChange={(e) => setVesselEdit({ ...vesselEdit, is_active: e.target.checked })}
                />
                <span>Kapal aktif</span>
              </label>
            </div>
            <div className="modal__actions">
              <button type="button" className="btn btn--plain" onClick={closeVesselEdit}>
                Batal
              </button>
              <button type="button" className="btn" disabled={saveVessel.isPending} onClick={() => saveVessel.mutate()}>
                {saveVessel.isPending ? "Menyimpan…" : "Simpan"}
              </button>
            </div>
          </>
        ) : null}
      </dialog>
    </AdminShell>
  );
}