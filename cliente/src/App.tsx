import { useEffect, useState } from "react";
import { Link, Navigate, Route, Routes, useLocation } from "react-router-dom";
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
  const [wsTick, setWsTick] = useState(0);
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
    if (!sesion?.token) return;
    const ws = new WebSocket(urlWebSocket(sesion.token));
    ws.onmessage = (ev) => {
      try {
        const dato = JSON.parse(ev.data) as { tipo?: string; id?: number; estado?: string };
        setAvisoWS(`Aviso en vivo: reserva #${dato.id ?? ""} (${dato.tipo ?? "actualización"} → ${dato.estado ?? ""})`);
        setWsTick((n) => n + 1);
      } catch {
        setAvisoWS("Recibiste una actualización en tus reservas.");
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
  }

  return (
    <>
      <header className="topbar">
        <Link to="/" className="brand">
          RentCar
        </Link>
        <nav className="nav-links">
          <Link to="/vehiculos">Vehículos</Link>
          {sesion && <Link to="/sucursales">Sucursales</Link>}
          {sesion && <Link to="/reservas">Reservas</Link>}
          {sesion?.rol === "agente" && <Link to="/gestion">Gestión</Link>}
          {sesion?.rol === "agente" && <Link to="/reportes">Reportes</Link>}
          <Link to="/privacidad">Privacidad</Link>
          {sesion ? (
            <>
              <span className="muted" style={{ color: "#94a3b8" }}>
                {sesion.usuario} ({sesion.rol})
              </span>
              <button type="button" className="secondary" onClick={cerrarSesion}>
                Salir
              </button>
            </>
          ) : (
            <>
              <Link to="/login">Entrar</Link>
              <Link to="/registro">Crear cuenta</Link>
            </>
          )}
        </nav>
      </header>

      {origenRef && (
        <div className="cupon-banner" data-cupon="BIENVENIDA10">
          Llegaste desde <strong>{origenRef}</strong>. Usa tu cupón <strong>BIENVENIDA10</strong> al pagar y obtén 10% de descuento.
        </div>
      )}

      {avisoWS && (
        <div className="toast-ws" role="status">
          <div>{avisoWS}</div>
          <button
            type="button"
            className="secondary"
            style={{ marginTop: "0.5rem", padding: "0.25rem 0.6rem" }}
            onClick={() => setAvisoWS("")}
          >
            Entendido
          </button>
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
