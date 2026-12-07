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

  if (cargando) return <div className="card">Cargando reportes de negocio...</div>;
  if (error) return <div className="alert error">{error}</div>;

  return (
    <div>
      <h1>Reportes de negocio (GraphQL)</h1>

      <div className="card">
        <h2>Reservas por estado</h2>
        {porEstado.length === 0 ? (
          <p>No existen reservas para resumir todavía.</p>
        ) : (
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
                  <td>{r.estado}</td>
                  <td>{r.cantidad}</td>
                  <td>${r.total.toFixed(2)}</td>
                </tr>
              ))}
            </tbody>
          </table>
        )}
      </div>

      <div className="card">
        <h2>Vehículos más reservados</h2>
        {porVehiculo.length === 0 ? (
          <p>No existen vehículos con historial para reportar.</p>
        ) : (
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
                    {v.marca} {v.modelo}
                  </td>
                  <td>{v.tipo}</td>
                  <td>{v.cantidadReservas}</td>
                  <td>${v.ingresosTotales.toFixed(2)}</td>
                </tr>
              ))}
            </tbody>
          </table>
        )}
      </div>
    </div>
  );
}
