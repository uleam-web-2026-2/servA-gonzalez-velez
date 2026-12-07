import { useEffect, useState } from "react";
import { apiFetch } from "../api";

interface ReporteEstado {
  estado: string;
  cantidad: number;
  total: number;
}

interface ReporteVehiculo {
  vehiculoId: number;
  marca: string;
  modelo: string;
  tipo: string;
  cantidadReservas: number;
  ingresosTotales: number;
}

export const QUERY_RESERVAS_POR_ESTADO = `{ reservasPorEstado { estado cantidad total } }`;
export const QUERY_VEHICULOS_MAS_RESERVADOS = `{ vehiculosMasReservados(limite: 5) { vehiculoId marca modelo tipo cantidadReservas ingresosTotales } }`;

export function ReportesPage({ token }: { token: string }) {
  const [porEstado, setPorEstado] = useState<ReporteEstado[]>([]);
  const [porVehiculo, setPorVehiculo] = useState<ReporteVehiculo[]>([]);
  const [cargando, setCargando] = useState(true);
  const [error, setError] = useState("");

  useEffect(() => {
    setCargando(true);
    setError("");
    Promise.all([
      apiFetch<{ data?: { reservasPorEstado: ReporteEstado[] }; errors?: { message: string }[] }>(
        "/graphql",
        { method: "POST", body: JSON.stringify({ query: QUERY_RESERVAS_POR_ESTADO }) },
        token
      ),
      apiFetch<{ data?: { vehiculosMasReservados: ReporteVehiculo[] }; errors?: { message: string }[] }>(
        "/graphql",
        { method: "POST", body: JSON.stringify({ query: QUERY_VEHICULOS_MAS_RESERVADOS }) },
        token
      ),
    ])
      .then(([r1, r2]) => {
        if (r1.errors?.length || r2.errors?.length) {
          setError("No pudimos generar los reportes solicitados.");
          return;
        }
        setPorEstado(r1.data?.reservasPorEstado || []);
        setPorVehiculo(r2.data?.vehiculosMasReservados || []);
      })
      .catch(() => setError("No pudimos cargar los reportes. Verifica que tengas permiso de agente."))
      .finally(() => setCargando(false));
  }, [token]);

  if (cargando) return <div className="card empty-state">Cargando reportes de negocio...</div>;
  if (error) return <div className="alert error">{error}</div>;

  const totalReservas = porEstado.reduce((acc, r) => acc + r.cantidad, 0);
  const ingresosTotales = porEstado.reduce((acc, r) => acc + r.total, 0);
  const maxEstado = Math.max(1, ...porEstado.map((r) => r.cantidad));
  const maxVehiculo = Math.max(1, ...porVehiculo.map((v) => v.ingresosTotales));

  return (
    <div>
      <div className="page-header">
        <div>
          <h1>Reportes de negocio</h1>
          <p className="page-subtitle">
            Consultados en tiempo real vía <code className="mono">POST /graphql</code> con control de rol y límite de profundidad.
          </p>
        </div>
        <span className="badge info">GraphQL · Solo Agente</span>
      </div>

      <div className="kpi-grid">
        <div className="kpi-card">
          <div className="kpi-label">Reservas contabilizadas</div>
          <div className="kpi-value">{totalReservas}</div>
        </div>
        <div className="kpi-card">
          <div className="kpi-label">Volumen acumulado</div>
          <div className="kpi-value">${ingresosTotales.toFixed(2)}</div>
        </div>
        <div className="kpi-card">
          <div className="kpi-label">Estados activos</div>
          <div className="kpi-value">{porEstado.length}</div>
        </div>
        <div className="kpi-card">
          <div className="kpi-label">Vehículos en ranking</div>
          <div className="kpi-value">{porVehiculo.length}</div>
        </div>
      </div>

      <div className="card">
        <h2>Reservas por estado</h2>
        {porEstado.length === 0 ? (
          <p className="empty-state">No existen reservas para resumir todavía.</p>
        ) : (
          <>
            <div style={{ marginBottom: "1.25rem" }}>
              {porEstado.map((r) => (
                <div className="bar-row" key={r.estado}>
                  <div className="bar-meta">
                    <strong style={{ textTransform: "capitalize" }}>{r.estado}</strong>
                    <span className="mono">
                      {r.cantidad} reservas · ${r.total.toFixed(2)}
                    </span>
                  </div>
                  <div className="bar-track">
                    <div className="bar-fill" style={{ width: `${(r.cantidad / maxEstado) * 100}%` }} />
                  </div>
                </div>
              ))}
            </div>
            <div className="table-wrap">
              <table>
                <thead>
                  <tr>
                    <th>Estado</th>
                    <th>Cantidad</th>
                    <th>Total acumulado</th>
                  </tr>
                </thead>
                <tbody>
                  {porEstado.map((r) => (
                    <tr key={r.estado}>
                      <td style={{ textTransform: "capitalize" }}>{r.estado}</td>
                      <td className="mono">{r.cantidad}</td>
                      <td className="mono">${r.total.toFixed(2)}</td>
                    </tr>
                  ))}
                </tbody>
              </table>
            </div>
          </>
        )}
      </div>

      <div className="card">
        <h2>Vehículos más reservados</h2>
        {porVehiculo.length === 0 ? (
          <p className="empty-state">No existen vehículos con historial para reportar.</p>
        ) : (
          <>
            <div style={{ marginBottom: "1.25rem" }}>
              {porVehiculo.map((v) => (
                <div className="bar-row" key={v.vehiculoId}>
                  <div className="bar-meta">
                    <strong>
                      {v.marca} {v.modelo} <span className="muted">({v.tipo})</span>
                    </strong>
                    <span className="mono">
                      {v.cantidadReservas} reservas · ${v.ingresosTotales.toFixed(2)}
                    </span>
                  </div>
                  <div className="bar-track">
                    <div
                      className="bar-fill"
                      style={{
                        width: `${(v.ingresosTotales / maxVehiculo) * 100}%`,
                        background: "linear-gradient(90deg, #121417 0%, #e0531f 100%)",
                      }}
                    />
                  </div>
                </div>
              ))}
            </div>
            <div className="table-wrap">
              <table>
                <thead>
                  <tr>
                    <th>Vehículo</th>
                    <th>Tipo</th>
                    <th>Reservas</th>
                    <th>Ingresos totales</th>
                  </tr>
                </thead>
                <tbody>
                  {porVehiculo.map((v) => (
                    <tr key={v.vehiculoId}>
                      <td>
                        <strong>
                          {v.marca} {v.modelo}
                        </strong>
                      </td>
                      <td>
                        <span className="badge neutral">{v.tipo}</span>
                      </td>
                      <td className="mono">{v.cantidadReservas}</td>
                      <td className="mono">${v.ingresosTotales.toFixed(2)}</td>
                    </tr>
                  ))}
                </tbody>
              </table>
            </div>
          </>
        )}
      </div>
    </div>
  );
}
