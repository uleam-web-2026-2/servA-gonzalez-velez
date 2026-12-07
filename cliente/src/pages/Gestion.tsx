import { useEffect, useState } from "react";
import { apiFetch } from "../api";

interface Cliente {
  ID: number;
  Nombre: string;
  Correo: string;
  Telefono: string;
}

interface UsuarioInterno {
  ID: number;
  Nombre: string;
  Correo: string;
  Rol: string;
}

interface PagoRegistro {
  ID: number;
  ReservaID: number;
  Monto: number;
  Metodo: string;
  EstadoPago: string;
  Referencia: string;
}

export function GestionPage({ token }: { token: string }) {
  const [clientes, setClientes] = useState<Cliente[]>([]);
  const [usuarios, setUsuarios] = useState<UsuarioInterno[]>([]);
  const [pagos, setPagos] = useState<PagoRegistro[]>([]);
  const [cargando, setCargando] = useState(true);
  const [error, setError] = useState("");

  useEffect(() => {
    setCargando(true);
    setError("");
    Promise.all([
      apiFetch<Cliente[]>("/clientes", {}, token),
      apiFetch<UsuarioInterno[]>("/usuarios", {}, token),
      apiFetch<PagoRegistro[]>("/pagos", {}, token),
    ])
      .then(([c, u, p]) => {
        setClientes(Array.isArray(c) ? c : []);
        setUsuarios(Array.isArray(u) ? u : []);
        setPagos(Array.isArray(p) ? p : []);
      })
      .catch(() => setError("No pudimos cargar el panel de gestión en este momento."))
      .finally(() => setCargando(false));
  }, [token]);

  if (cargando) return <div className="card">Cargando datos de gestión...</div>;
  if (error) return <div className="alert error">{error}</div>;

  return (
    <div>
      <h1>Gestión administrativa</h1>

      <div className="card">
        <h2>Clientes</h2>
        {clientes.length === 0 ? (
          <p>No hay clientes registrados.</p>
        ) : (
          <table>
            <thead>
              <tr>
                <th>ID</th>
                <th>Nombre</th>
                <th>Correo</th>
                <th>Teléfono</th>
              </tr>
            </thead>
            <tbody>
              {clientes.map((c) => (
                <tr key={c.ID}>
                  <td>{c.ID}</td>
                  <td>{c.Nombre}</td>
                  <td>{c.Correo}</td>
                  <td>{c.Telefono || "—"}</td>
                </tr>
              ))}
            </tbody>
          </table>
        )}
      </div>

      <div className="card">
        <h2>Personal interno</h2>
        {usuarios.length === 0 ? (
          <p>No hay personal registrado.</p>
        ) : (
          <table>
            <thead>
              <tr>
                <th>ID</th>
                <th>Nombre</th>
                <th>Correo</th>
                <th>Rol</th>
              </tr>
            </thead>
            <tbody>
              {usuarios.map((u) => (
                <tr key={u.ID}>
                  <td>{u.ID}</td>
                  <td>{u.Nombre}</td>
                  <td>{u.Correo}</td>
                  <td>{u.Rol}</td>
                </tr>
              ))}
            </tbody>
          </table>
        )}
      </div>

      <div className="card">
        <h2>Comprobantes de pago registrados</h2>
        {pagos.length === 0 ? (
          <p>No hay comprobantes registrados.</p>
        ) : (
          <table>
            <thead>
              <tr>
                <th>ID</th>
                <th>Reserva</th>
                <th>Monto</th>
                <th>Método</th>
                <th>Estado</th>
              </tr>
            </thead>
            <tbody>
              {pagos.map((p) => (
                <tr key={p.ID}>
                  <td>{p.ID}</td>
                  <td>#{p.ReservaID}</td>
                  <td>${p.Monto.toFixed(2)}</td>
                  <td>{p.Metodo}</td>
                  <td>{p.EstadoPago}</td>
                </tr>
              ))}
            </tbody>
          </table>
        )}
      </div>
    </div>
  );
}
