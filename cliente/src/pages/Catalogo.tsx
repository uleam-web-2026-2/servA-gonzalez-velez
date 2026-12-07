import { useEffect, useState } from "react";
import { Link } from "react-router-dom";
import { apiFetch, Sucursal, Vehiculo } from "../api";

export function VehiculosPage() {
  const [vehiculos, setVehiculos] = useState<Vehiculo[]>([]);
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

  if (cargando) return <div className="card">Cargando vehículos disponibles...</div>;
  if (error) return <div className="alert error">{error}</div>;
  if (vehiculos.length === 0) {
    return <div className="card">No hay vehículos disponibles en este momento.</div>;
  }

  return (
    <div>
      <h1>Catálogo de vehículos</h1>
      <div className="grid">
        {vehiculos.map((v) => (
          <div className="card" key={v.ID}>
            <div className="row" style={{ justifyContent: "space-between" }}>
              <strong>
                {v.Marca} {v.Modelo}
              </strong>
              <span className="badge ok">{v.Tipo}</span>
            </div>
            <p style={{ fontSize: "1.25rem", fontWeight: 700, margin: "0.5rem 0" }}>
              ${v.PrecioDia.toFixed(2)} <span className="muted">/ día</span>
            </p>
            <p className="muted">Estado de flota: {v.EstadoFlota}</p>
            <Link to="/reservas">
              <button type="button">Reservar ahora</button>
            </Link>
          </div>
        ))}
      </div>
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

  if (cargando) return <div className="card">Cargando sucursales...</div>;
  if (error) return <div className="alert error">{error}</div>;
  if (sucursales.length === 0) {
    return <div className="card">No hay sucursales registradas todavía.</div>;
  }

  return (
    <div className="card">
      <h1>Sucursales RentCar</h1>
      <table>
        <thead>
          <tr>
            <th>Nombre</th>
            <th>Ciudad</th>
            <th>Dirección</th>
            <th>Estado</th>
          </tr>
        </thead>
        <tbody>
          {sucursales.map((s) => (
            <tr key={s.ID}>
              <td>{s.Nombre}</td>
              <td>{s.Ciudad}</td>
              <td>{s.Direccion}</td>
              <td>{s.Activa ? "Activa" : "Inactiva"}</td>
            </tr>
          ))}
        </tbody>
      </table>
    </div>
  );
}
