import { useEffect, useState } from "react";
import { Link, NavLink, Navigate, Route, Routes, useLocation } from "react-router-dom";
import { cargarSesion, guardarSesion, SesionGuardada, urlWebSocket } from "./api";
import { LoginPage, RegistroPage } from "./pages/Auth";
import { SucursalesPage, VehiculosPage } from "./pages/Catalogo";
import { GestionPage } from "./pages/Gestion";
import { PrivacidadPage } from "./pages/Privacidad";
import { ReportesPage } from "./pages/Reportes";
import { ReservasPage } from "./pages/Reservas";

export default function App() {
  const [sesion, setSesion] = useState<SesionGuardada | null>(() => cargarSesion());
  const [origenRef, setOrigenRef] = useState<string>(() => localStorage.getItem("rentcar_ref") || "");
  const [avisoWS, setAvisoWS] = useState<string>("");
  const [wsConectado, setWsConectado] = useState(false);
  const [wsTick, setWsTick] = useState(0);
  const [copiado, setCopiado] = useState(false);
  const location = useLocation();

  // Captura ?ref= de la red social para el embudo y muestra el cupón con data-cupon.
  useEffect(() => {
    const params = new URLSearchParams(location.search);
    const ref = params.get("ref");
    if (ref) {
      localStorage.setItem("rentcar_ref", ref);
      if (!localStorage.getItem("rentcar_llego_en")) {
        localStorage.setItem("rentcar_llego_en", new Date().toISOString());
      }
      setOrigenRef(ref);
    }
  }, [location.search]);

  // Conexión WebSocket autenticada para recibir avisos en vivo sin recargar.
  useEffect(() => {
    if (!sesion?.token) {
      setWsConectado(false);
      return;
    }
    const ws = new WebSocket(urlWebSocket(sesion.token));
    ws.onopen = () => setWsConectado(true);
    ws.onclose = () => setWsConectado(false);
    ws.onmessage = (ev) => {
      try {
        const dato = JSON.parse(ev.data) as { tipo?: string; id?: number; estado?: string };
        setAvisoWS(
          `Reserva #${dato.id ?? ""} · ${dato.tipo ?? "actualización"} → ${dato.estado ?? "actualizado"}`
        );
        setWsTick((n) => n + 1);
      } catch {
        setAvisoWS("Recibiste una actualización en tiempo real.");
      }
    };
    return () => ws.close();
  }, [sesion?.token]);

  function iniciarSesion(s: SesionGuardada) {
    guardarSesion(s);
    setSesion(s);
  }

  function cerrarSesion() {
    guardarSesion(null);
    setSesion(null);
    setAvisoWS("");
    setWsConectado(false);
  }

  function copiarCupon() {
    navigator.clipboard?.writeText("BIENVENIDA10");
    setCopiado(true);
    setTimeout(() => setCopiado(false), 2000);
  }

  const navClass = ({ isActive }: { isActive: boolean }) =>
    isActive ? "nav-link active" : "nav-link";

  return (
    <>
      <header className="topbar">
        <div className="topbar-inner">
          <Link to="/" className="brand">
            <span className="brand-mark" aria-hidden="true">
              <svg width="18" height="18" viewBox="0 0 24 24" fill="none" stroke="#fff" strokeWidth="2.4" strokeLinecap="round" strokeLinejoin="round">
                <path d="M5 17h14M6 17l1.5-6.5A2 2 0 0 1 9.45 9h5.1a2 2 0 0 1 1.95 1.5L18 17" />
                <circle cx="8" cy="17" r="2" />
                <circle cx="16" cy="17" r="2" />
              </svg>
            </span>
            <span>RentCar</span>
          </Link>

          <nav className="nav-links" aria-label="Navegación principal">
            <NavLink to="/vehiculos" className={navClass}>
              Flota
            </NavLink>
            {sesion && (
              <NavLink to="/sucursales" className={navClass}>
                Sucursales
              </NavLink>
            )}
            {sesion && (
              <NavLink to="/reservas" className={navClass}>
                Reservas
              </NavLink>
            )}
            {sesion?.rol === "agente" && (
              <NavLink to="/gestion" className={navClass}>
                Gestión
              </NavLink>
            )}
            {sesion?.rol === "agente" && (
              <NavLink to="/reportes" className={navClass}>
                Reportes
              </NavLink>
            )}
            <NavLink to="/privacidad" className={navClass}>
              Privacidad
            </NavLink>
          </nav>

          <div className="topbar-account">
            <span className="nav-divider" />

            {sesion ? (
              <>
                <span className="user-pill" title={wsConectado ? "Avisos en vivo activos" : "Conectando avisos..."}>
                  <span className="user-avatar">{sesion.usuario.slice(0, 1)}</span>
                  <span className="user-name">{sesion.usuario}</span>
                  <span className="user-role">({sesion.rol})</span>
                  {wsConectado && <span className="live-dot" aria-label="En vivo" />}
                </span>
                <button type="button" className="ghost-light sm" onClick={cerrarSesion}>
                  Salir
                </button>
              </>
            ) : (
              <>
                <NavLink to="/login" className={navClass}>
                  Entrar
                </NavLink>
                <Link to="/registro" className="btn sm">
                  Crear cuenta
                </Link>
              </>
            )}
          </div>
        </div>
      </header>

      {origenRef && (
        <div className="cupon-banner" data-cupon="BIENVENIDA10">
          <span>
            Bienvenido desde <strong>{origenRef}</strong> · Obtén <strong>10% de descuento</strong> al pagar con el cupón
          </span>
          <span className="cupon-chip">BIENVENIDA10</span>
          <button type="button" className="ghost-light sm" onClick={copiarCupon}>
            {copiado ? "Copiado" : "Copiar"}
          </button>
        </div>
      )}

      {avisoWS && (
        <div className="toast-ws" role="status">
          <div className="row" style={{ justifyContent: "space-between" }}>
            <span className="badge ok">Aviso en vivo</span>
            <button
              type="button"
              className="ghost-light sm"
              onClick={() => setAvisoWS("")}
            >
              Cerrar
            </button>
          </div>
          <div style={{ fontSize: "0.94rem", fontWeight: 500 }}>{avisoWS}</div>
        </div>
      )}

      <main className="container">
        <Routes>
          <Route path="/" element={<VehiculosPage />} />
          <Route path="/vehiculos" element={<VehiculosPage />} />
          <Route path="/privacidad" element={<PrivacidadPage />} />
          <Route path="/login" element={<LoginPage onLogin={iniciarSesion} />} />
          <Route path="/registro" element={<RegistroPage onLogin={iniciarSesion} />} />
          <Route
            path="/sucursales"
            element={sesion ? <SucursalesPage token={sesion.token} /> : <Navigate to="/login" />}
          />
          <Route
            path="/reservas"
            element={sesion ? <ReservasPage sesion={sesion} wsTick={wsTick} /> : <Navigate to="/login" />}
          />
          <Route
            path="/gestion"
            element={sesion?.rol === "agente" ? <GestionPage token={sesion.token} /> : <Navigate to="/reservas" />}
          />
          <Route
            path="/reportes"
            element={sesion?.rol === "agente" ? <ReportesPage token={sesion.token} /> : <Navigate to="/reservas" />}
          />
          <Route path="*" element={<Navigate to="/" />} />
        </Routes>
      </main>
    </>
  );
}
