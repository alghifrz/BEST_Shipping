import { useState, type FormEvent } from "react";
import { useNavigate } from "react-router-dom";
import { ApiError } from "../api/client";
import { login } from "../api/auth";

export function MasukPage() {
  const navigate = useNavigate();
  const [username, setUsername] = useState("");
  const [password, setPassword] = useState("");
  const [usernameError, setUsernameError] = useState<string | null>(null);
  const [formError, setFormError] = useState<string | null>(null);
  const [submitting, setSubmitting] = useState(false);

  async function onSubmit(e: FormEvent) {
    e.preventDefault();
    const trimmed = username.trim();
    if (!trimmed) {
      setUsernameError("Isi nama pengguna.");
      return;
    }
    setUsernameError(null);
    setFormError(null);
    setSubmitting(true);
    try {
      await login(trimmed, password);
      navigate("/", { replace: true });
    } catch (err) {
      if (err instanceof ApiError) {
        setFormError(err.message);
      } else {
        setFormError("Tidak dapat menghubungi server.");
      }
    } finally {
      setSubmitting(false);
    }
  }

  return (
    <main className="container page page-enter">
      <div className="island island--elevated stack stack--lg">
        <header className="stack stack--sm">
          <p className="t-caption t-muted">BEST Fleet Monitoring</p>
          <h1 className="t-large-title">Masuk</h1>
          <p className="t-subhead t-secondary">Pantau armada dengan antarmuka yang bersih dan jelas.</p>
        </header>

        <form className="stack stack--lg" onSubmit={onSubmit} noValidate>
          {formError ? (
            <p className="field__error" role="alert">
              {formError}
            </p>
          ) : null}

          <div className="field">
            <label className="field__label" htmlFor="username">
              Nama pengguna
            </label>
            <input
              id="username"
              className="input"
              name="username"
              autoComplete="username"
              value={username}
              aria-invalid={usernameError ? true : undefined}
              aria-describedby={usernameError ? "username-error" : undefined}
              onChange={(e) => {
                setUsername(e.target.value);
                if (usernameError) setUsernameError(null);
              }}
            />
            {usernameError ? (
              <p className="field__error" id="username-error" role="alert">
                {usernameError}
              </p>
            ) : null}
          </div>

          <div className="field">
            <label className="field__label" htmlFor="password">
              Kata sandi
            </label>
            <input
              id="password"
              className="input"
              name="password"
              type="password"
              autoComplete="current-password"
              value={password}
              onChange={(e) => setPassword(e.target.value)}
            />
          </div>

          <button type="submit" className="btn btn--block" disabled={submitting}>
            {submitting ? "Memproses…" : "Masuk"}
          </button>
        </form>
      </div>
    </main>
  );
}
