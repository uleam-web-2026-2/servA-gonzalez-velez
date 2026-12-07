import { FormEvent, useState } from "react";
import { Link, useNavigate } from "react-router-dom";
import { apiFetch, SesionGuardada } from "../api";

interface Props {
  onLogin: (s: SesionGuardada) => void;
}

export function LoginPage({ onLogin }: Props) {
  const [usuario, setUsuario] = useState("");
  const [clave, setClave] = useState("");
  const [cargando, setCargando] = useState(false);
  const [error, setError] = useState("");
  const navigate = useNavigate();

  async function enviar(e: FormEvent) {
    e.preventDefault();
    setError("");
    setCargando(true);
    try {
      const data = await apiFetch<SesionGuardada>("/login", {
        method: "POST",
        body: JSON.stringify({ usuario, clave }),
      });
      onLogin(data);
      navigate("/reservas");
    } catch (err) {
      setError(err instanceof Error ? err.message : "No pudimos iniciar tu sesión. Verifica tus datos.");
    } finally {
      setCargando(false);
    }
  }

  return (
    <div className="card" style={{ maxWidth: 460, margin: "0 auto" }}>
      <h1>Iniciar sesión</h1>
      {error && <div className="alert error">{error}</div>}
      <form onSubmit={enviar}>
        <div className="field">
          <label htmlFor="login-usuario">Usuario</label>
          <input
            id="login-usuario"
            value={usuario}
            onChange={(e) => setUsuario(e.target.value)}
            required
          />
        </div>
        <div className="field">
          <label htmlFor="login-clave">Contraseña</label>
          <input
            id="login-clave"
            type="password"
            value={clave}
            onChange={(e) => setClave(e.target.value)}
            required
          />
        </div>
        <button type="submit" disabled={cargando}>
          {cargando ? "Verificando credenciales..." : "Entrar"}
        </button>
      </form>
      <p className="muted" style={{ marginTop: "1rem" }}>
        ¿Aún no tienes cuenta? <Link to="/registro">Crear cuenta</Link>
      </p>
    </div>
  );
}

export function RegistroPage({ onLogin }: Props) {
  const [usuario, setUsuario] = useState("");
  const [correo, setCorreo] = useState("");
  const [clave, setClave] = useState("");
  const [aceptaContacto, setAceptaContacto] = useState(false);
  const [cargando, setCargando] = useState(false);
  const [error, setError] = useState("");
  const navigate = useNavigate();

  async function enviar(e: FormEvent) {
    e.preventDefault();
    setError("");
    setCargando(true);
    try {
      const origen = localStorage.getItem("rentcar_ref") || "directo";
      const llegoEn = localStorage.getItem("rentcar_llego_en") || new Date().toISOString();
      const data = await apiFetch<SesionGuardada>("/registro", {
        method: "POST",
        body: JSON.stringify({
          usuario,
          correo,
          clave,
          origen,
          llego_en: llegoEn,
          acepta_contacto: aceptaContacto,
        }),
      });
      onLogin(data);
      navigate("/reservas");
    } catch (err) {
      setError(err instanceof Error ? err.message : "No pudimos crear tu cuenta en este momento.");
    } finally {
      setCargando(false);
    }
  }

  return (
    <div className="card" style={{ maxWidth: 480, margin: "0 auto" }}>
      <h1>Crear cuenta en RentCar</h1>
      {error && <div className="alert error">{error}</div>}
      <form onSubmit={enviar}>
        <div className="field">
          <label htmlFor="reg-usuario">Nombre de usuario</label>
          <input
            id="reg-usuario"
            value={usuario}
            onChange={(e) => setUsuario(e.target.value)}
            minLength={3}
            required
          />
        </div>
        <div className="field">
          <label htmlFor="reg-correo">Correo electrónico (opcional)</label>
          <input
            id="reg-correo"
            type="email"
            value={correo}
            onChange={(e) => setCorreo(e.target.value)}
          />
        </div>
        <div className="field">
          <label htmlFor="reg-clave">Contraseña (mínimo 6 caracteres)</label>
          <input
            id="reg-clave"
            type="password"
            value={clave}
            onChange={(e) => setClave(e.target.value)}
            minLength={6}
            required
          />
        </div>
        <div className="row" style={{ marginBottom: "1rem" }}>
          <input
            id="reg-contacto"
            type="checkbox"
            checked={aceptaContacto}
            onChange={(e) => setAceptaContacto(e.target.checked)}
          />
          <label htmlFor="reg-contacto" style={{ fontWeight: 400 }}>
            ¿Podemos escribirte para una pregunta corta sobre tu experiencia? (opcional)
          </label>
        </div>
        <button type="submit" disabled={cargando}>
          {cargando ? "Creando cuenta..." : "Registrarme"}
        </button>
      </form>
      <p className="muted" style={{ marginTop: "1rem" }}>
        Al registrarte aceptas nuestro <Link to="/privacidad">Aviso de privacidad</Link>.
      </p>
    </div>
  );
}
