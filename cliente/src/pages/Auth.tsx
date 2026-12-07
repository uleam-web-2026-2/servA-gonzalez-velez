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
    <div className="auth-shell">
      <aside className="auth-aside">
        <div>
          <span className="hero-eyebrow">Acceso RentCar</span>
          <h2>Gestiona tus reservas y pagos en vivo.</h2>
          <p style={{ color: "#94a3b8", fontSize: "0.94rem" }}>
            Inicia sesión para reservar vehículos con ayuda de IA, aplicar tu cupón de bienvenida y recibir avisos instantáneos.
          </p>
        </div>
        <div style={{ fontSize: "0.82rem", color: "#94a3b8" }}>
          Protegido con JWT y límite de intentos contra fuerza bruta.
        </div>
      </aside>

      <div className="auth-form-panel">
        <h1>Iniciar sesión</h1>
        <p className="muted" style={{ marginTop: 0, marginBottom: "1.25rem" }}>
          Ingresa tus credenciales para continuar.
        </p>
        {error && <div className="alert error">{error}</div>}
        <form onSubmit={enviar}>
          <div className="field">
            <label htmlFor="login-usuario">Usuario</label>
            <input
              id="login-usuario"
              value={usuario}
              onChange={(e) => setUsuario(e.target.value)}
              placeholder="Ej: ana"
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
          <button type="submit" style={{ width: "100%" }} disabled={cargando}>
            {cargando ? "Verificando credenciales..." : "Entrar"}
          </button>
        </form>
        <p className="muted" style={{ marginTop: "1.1rem" }}>
          ¿Aún no tienes cuenta? <Link to="/registro">Crear cuenta</Link>
        </p>
      </div>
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
    <div className="auth-shell">
      <aside className="auth-aside">
        <div>
          <span className="hero-eyebrow">Registro rápido</span>
          <h2>Empieza en menos de un minuto.</h2>
          <p style={{ color: "#94a3b8", fontSize: "0.94rem" }}>
            Solo pedimos los datos indispensables para tu reserva. Nunca solicitamos tu cédula ni tarjetas reales.
          </p>
        </div>
        <div style={{ fontSize: "0.84rem", color: "#cbd5e1" }}>
          ¿Llegaste desde redes sociales? Tu cupón <strong>BIENVENIDA10</strong> queda listo para usar al pagar.
        </div>
      </aside>

      <div className="auth-form-panel">
        <h1>Crear cuenta</h1>
        <p className="muted" style={{ marginTop: 0, marginBottom: "1.25rem" }}>
          Completa los campos para reservar tu vehículo.
        </p>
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
          <div className="row" style={{ marginBottom: "1rem", alignItems: "flex-start" }}>
            <input
              id="reg-contacto"
              type="checkbox"
              style={{ marginTop: "0.25rem" }}
              checked={aceptaContacto}
              onChange={(e) => setAceptaContacto(e.target.checked)}
            />
            <label htmlFor="reg-contacto" style={{ fontWeight: 400, flex: 1 }}>
              ¿Podemos escribirte para una pregunta corta sobre tu experiencia? (opcional)
            </label>
          </div>
          <button type="submit" style={{ width: "100%" }} disabled={cargando}>
            {cargando ? "Creando cuenta..." : "Registrarme"}
          </button>
        </form>
        <p className="muted" style={{ marginTop: "1rem" }}>
          Al registrarte aceptas nuestro <Link to="/privacidad">Aviso de privacidad</Link>.
        </p>
      </div>
    </div>
  );
}
