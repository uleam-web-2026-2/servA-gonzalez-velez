import { useEffect, useState } from "react";
import { Link } from "react-router-dom";
import { apiFetch, Sucursal, Vehiculo } from "../api";
import { estaDisponibleEnFlota, obtenerMetaVehiculo } from "../vehiculosMeta";

export function VehiculosPage() {
  const [vehiculos, setVehiculos] = useState<Vehiculo[]>([]);
  const [filtroTipo, setFiltroTipo] = useState<string>("todos");
  const [busqueda, setBusqueda] = useState("");
  const [cargando, setCargando] = useState(true);
  const [error, setError] = useState("");

  useEffect(() => {
    setCargando(true);
    setError("");
    apiFetch<Vehiculo[]>("/vehiculos")
      .then((d) => setVehiculos(Array.isArray(d) ? d : []))
      .catch(() => setError("No pudimos cargar el catálogo de vehículos. Intenta recargar la página."))
      .finally(() => setCargando(false));
  }, []);

  const filtrados = vehiculos.filter((v) => {
    const coincideTipo = filtroTipo === "todos" || v.Tipo === filtroTipo;
    const texto = `${v.Marca} ${v.Modelo} ${v.Tipo}`.toLowerCase();
    return coincideTipo && texto.includes(busqueda.trim().toLowerCase());
  });

  if (cargando) return <div className="card empty-state">Cargando vehículos disponibles...</div>;
  if (error) return <div className="alert error">{error}</div>;
  if (vehiculos.length === 0) {
    return <div className="card empty-state">No hay vehículos disponibles en este momento.</div>;
  }

  const precioMin = Math.min(...vehiculos.map((v) => v.PrecioDia));

  return (
    <div>
      <section className="hero">
        <div>
          <span className="hero-eyebrow">Flota verificada · Confirmación en vivo</span>
          <h1>Alquila el vehículo ideal sin filas ni trámites.</h1>
          <p>
            Reserva autos y camionetas en segundos, usa nuestro asistente inteligente para armar tu viaje y recibe actualizaciones instantáneas en tu pantalla.
          </p>
          <div className="row">
            <Link to="/reservas" className="btn">
              Hacer una reserva
            </Link>
            <Link to="/registro" className="btn" style={{ background: "rgba(255,255,255,0.12)" }}>
              Crear cuenta gratis
            </Link>
          </div>
        </div>
        <div className="hero-metrics">
          <div className="hero-metric">
            <strong>{vehiculos.length}</strong>
            <span>Vehículos activos</span>
          </div>
          <div className="hero-metric">
            <strong>${precioMin.toFixed(0)}/día</strong>
            <span>Tarifa desde</span>
          </div>
          <div className="hero-metric">
            <strong>10% OFF</strong>
            <span>Cupón BIENVENIDA10</span>
          </div>
          <div className="hero-metric">
            <strong>En vivo</strong>
            <span>Avisos por WebSocket</span>
          </div>
        </div>
      </section>

      <div className="filter-bar">
        <div className="chip-group" role="tablist" aria-label="Filtrar por tipo">
          {[
            { id: "todos", label: "Todos" },
            { id: "auto", label: "Autos" },
            { id: "camioneta", label: "Camionetas" },
          ].map((tab) => (
            <button
              key={tab.id}
              type="button"
              className={`chip-btn ${filtroTipo === tab.id ? "active" : ""}`}
              onClick={() => setFiltroTipo(tab.id)}
            >
              {tab.label}
            </button>
          ))}
        </div>

        <input
          style={{ minWidth: 240 }}
          placeholder="Buscar marca o modelo..."
          value={busqueda}
          onChange={(e) => setBusqueda(e.target.value)}
        />
      </div>

      {filtrados.length === 0 ? (
        <div className="card empty-state">No encontramos vehículos que coincidan con tu filtro.</div>
      ) : (
        <div className="grid">
          {filtrados.map((v) => {
            const meta = obtenerMetaVehiculo(v);
            const disponible = estaDisponibleEnFlota(v);
            return (
              <article className="vehicle-card" key={v.ID}>
                <div className="vehicle-visual">
                  <span className={`badge ${disponible ? "ok" : "warn"}`}>
                    {v.EstadoFlota}
                  </span>
                  <img
                    className="vehicle-photo"
                    src={meta.imagen}
                    alt={`${v.Marca} ${v.Modelo}`}
                    loading="lazy"
                  />
                </div>
                <div className="vehicle-body">
                  <h2 className="vehicle-title">
                    {v.Marca} {v.Modelo}
                  </h2>
                  <span className="muted" style={{ textTransform: "capitalize" }}>
                    Categoría {v.Tipo} · Unidad #{v.ID}
                  </span>
                  <div className="vehicle-specs">
                    <span className="spec-chip">{meta.capacidad} personas</span>
                    <span className="spec-chip">{meta.transmision}</span>
                    <span className="spec-chip">A/C incluido</span>
                  </div>
                  <div className="vehicle-footer">
                    <div className="price-tag">
                      ${v.PrecioDia.toFixed(2)} <span>/ día</span>
                    </div>
                    {disponible ? (
                      <Link to={`/reservas?vehiculo=${v.ID}`} className="btn sm">
                        Reservar
                      </Link>
                    ) : (
                      <span className="badge warn">No disponible</span>
                    )}
                  </div>
                </div>
              </article>
            );
          })}
        </div>
      )}
    </div>
  );
}

export function SucursalesPage({ token }: { token: string }) {
  const [sucursales, setSucursales] = useState<Sucursal[]>([]);
  const [cargando, setCargando] = useState(true);
  const [error, setError] = useState("");

  useEffect(() => {
    setCargando(true);
    setError("");
    apiFetch<Sucursal[]>("/sucursales", {}, token)
      .then((d) => setSucursales(Array.isArray(d) ? d : []))
      .catch(() => setError("No pudimos cargar las sucursales en este momento."))
      .finally(() => setCargando(false));
  }, [token]);

  if (cargando) return <div className="card empty-state">Cargando sucursales...</div>;
  if (error) return <div className="alert error">{error}</div>;
  if (sucursales.length === 0) {
    return <div className="card empty-state">No hay sucursales registradas todavía.</div>;
  }

  return (
    <div>
      <div className="page-header">
        <div>
          <h1>Sucursales RentCar</h1>
          <p className="page-subtitle">Puntos habilitados para retiro y devolución de vehículos.</p>
        </div>
      </div>

      <div className="grid">
        {sucursales.map((s) => (
          <div className="card" key={s.ID}>
            <div className="row" style={{ justifyContent: "space-between", marginBottom: "0.5rem" }}>
              <strong style={{ fontSize: "1.08rem" }}>{s.Nombre}</strong>
              <span className={`badge ${s.Activa ? "ok" : "neutral"}`}>
                {s.Activa ? "Activa" : "Inactiva"}
              </span>
            </div>
            <p className="muted" style={{ margin: "0 0 0.25rem" }}>
              <strong>Ciudad:</strong> {s.Ciudad}
            </p>
            <p className="muted" style={{ margin: 0 }}>
              <strong>Dirección:</strong> {s.Direccion}
            </p>
          </div>
        ))}
      </div>
    </div>
  );
}
