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
  const [tab, setTab] = useState<"clientes" | "personal" | "pagos">("clientes");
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

  if (cargando) return <div className="card empty-state">Cargando datos de gestión...</div>;
  if (error) return <div className="alert error">{error}</div>;

  return (
    <div>
      <div className="page-header">
        <div>
          <h1>Gestión administrativa</h1>
          <p className="page-subtitle">Directorio de clientes, personal interno y comprobantes registrados.</p>
        </div>
        <div className="chip-group">
          <button type="button" className={`chip-btn ${tab === "clientes" ? "active" : ""}`} onClick={() => setTab("clientes")}>
            Clientes ({clientes.length})
          </button>
          <button type="button" className={`chip-btn ${tab === "personal" ? "active" : ""}`} onClick={() => setTab("personal")}>
            Personal ({usuarios.length})
          </button>
          <button type="button" className={`chip-btn ${tab === "pagos" ? "active" : ""}`} onClick={() => setTab("pagos")}>
            Comprobantes ({pagos.length})
          </button>
        </div>
      </div>

      {tab === "clientes" && (
        <div className="card">
          <h2>Clientes</h2>
          {clientes.length === 0 ? (
            <div className="empty-state">No hay clientes registrados.</div>
          ) : (
            <div className="table-wrap">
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
                      <td className="mono">#{c.ID}</td>
                      <td><strong>{c.Nombre}</strong></td>
                      <td>{c.Correo}</td>
                      <td className="mono">{c.Telefono || "—"}</td>
                    </tr>
                  ))}
                </tbody>
              </table>
            </div>
          )}
        </div>
      )}

      {tab === "personal" && (
        <div className="card">
          <h2>Personal interno</h2>
          {usuarios.length === 0 ? (
            <div className="empty-state">No hay personal registrado.</div>
          ) : (
            <div className="table-wrap">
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
                      <td className="mono">#{u.ID}</td>
                      <td><strong>{u.Nombre}</strong></td>
                      <td>{u.Correo}</td>
                      <td><span className="badge info">{u.Rol}</span></td>
                    </tr>
                  ))}
                </tbody>
              </table>
            </div>
          )}
        </div>
      )}

      {tab === "pagos" && (
        <div className="card">
          <h2>Comprobantes de pago registrados</h2>
          {pagos.length === 0 ? (
            <div className="empty-state">No hay comprobantes registrados.</div>
          ) : (
            <div className="table-wrap">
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
                      <td className="mono">#{p.ID}</td>
                      <td className="mono">#{p.ReservaID}</td>
                      <td className="mono">${p.Monto.toFixed(2)}</td>
                      <td>{p.Metodo}</td>
                      <td><span className="badge ok">{p.EstadoPago}</span></td>
                    </tr>
                  ))}
                </tbody>
              </table>
            </div>
          )}
        </div>
      )}
    </div>
  );
}
