import { FormEvent, useCallback, useEffect, useState } from "react";
import { apiFetch, Reserva, SesionGuardada, SolicitudPago, Vehiculo } from "../api";

interface Props {
  sesion: SesionGuardada;
  wsTick: number;
}

const CUPONES_CONOCIDOS: Record<string, number> = {
  BIENVENIDA10: 10,
};

export function ReservasPage({ sesion, wsTick }: Props) {
  const [reservas, setReservas] = useState<Reserva[]>([]);
  const [vehiculos, setVehiculos] = useState<Vehiculo[]>([]);
  const [cargando, setCargando] = useState(true);
  const [error, setError] = useState("");
  const [mensaje, setMensaje] = useState("");

  // Formulario de nueva reserva + Asistente IA
  const [fraseIA, setFraseIA] = useState("");
  const [cargandoIA, setCargandoIA] = useState(false);
  const [infoIA, setInfoIA] = useState("");
  const [errorIA, setErrorIA] = useState("");

  const [clienteId, setClienteId] = useState("1");
  const [vehiculoId, setVehiculoId] = useState("1");
  const [fechaInicio, setFechaInicio] = useState("2026-12-12");
  const [fechaFin, setFechaFin] = useState("2026-12-14");
  const [total, setTotal] = useState("90");

  // Detalle y pago de reserva seleccionada
  const [seleccionada, setSeleccionada] = useState<Reserva | null>(null);
  const [pagoActual, setPagoActual] = useState<SolicitudPago | null>(null);
  const [tarjeta, setTarjeta] = useState("4242 4242 4242 4242");
  const [cupon, setCupon] = useState(() =>
    localStorage.getItem("rentcar_ref") ? "BIENVENIDA10" : ""
  );
  const [pagando, setPagando] = useState(false);

  const cargarTodo = useCallback(async () => {
    setError("");
    try {
      const [resLista, vehLista] = await Promise.all([
        apiFetch<Reserva[]>("/reservas", {}, sesion.token),
        apiFetch<Vehiculo[]>("/vehiculos"),
      ]);
      setReservas(Array.isArray(resLista) ? resLista : []);
      setVehiculos(Array.isArray(vehLista) ? vehLista : []);
    } catch (err) {
      setError(err instanceof Error ? err.message : "No pudimos cargar tus reservas en este momento.");
    } finally {
      setCargando(false);
    }
  }, [sesion.token]);

  useEffect(() => {
    cargarTodo();
  }, [cargarTodo, wsTick]);

  const abrirDetalle = useCallback(
    async (id: number) => {
      setMensaje("");
      setError("");
      try {
        const det = await apiFetch<Reserva>(`/reservas/${id}`, {}, sesion.token);
        setSeleccionada(det);
        try {
          const p = await apiFetch<SolicitudPago>(`/reservas/${id}/pago`, {}, sesion.token);
          setPagoActual(p);
        } catch {
          setPagoActual(null);
        }
      } catch (err) {
        setError(err instanceof Error ? err.message : "No pudimos abrir el detalle de la reserva.");
      }
    },
    [sesion.token]
  );

  useEffect(() => {
    if (seleccionada) {
      abrirDetalle(seleccionada.id);
    }
  }, [wsTick]);

  async function interpretarConIA() {
    setErrorIA("");
    setInfoIA("");
    setCargandoIA(true);
    const t0 = performance.now();
    try {
      const sug = await apiFetch<{
        vehiculo_id: number;
        fecha_inicio: string;
        fecha_fin: string;
        total_estimado: number;
      }>(
        "/reservas/interpretar",
        { method: "POST", body: JSON.stringify({ texto: fraseIA }) },
        sesion.token
      );
      const ms = Math.round(performance.now() - t0);
      setVehiculoId(String(sug.vehiculo_id));
      setFechaInicio(sug.fecha_inicio);
      setFechaFin(sug.fecha_fin);
      setTotal(String(sug.total_estimado));
      setInfoIA(`Sugerencia lista en ${ms} ms. Revisa los campos y confirma tu reserva.`);
    } catch (err) {
      const ms = Math.round(performance.now() - t0);
      setErrorIA(
        `${err instanceof Error ? err.message : "El asistente no está disponible en este momento."} (${ms} ms)`
      );
    } finally {
      setCargandoIA(false);
    }
  }

  async function crearReserva(e: FormEvent) {
    e.preventDefault();
    setError("");
    setMensaje("");
    try {
      await apiFetch(
        "/reservas",
        {
          method: "POST",
          body: JSON.stringify({
            cliente_id: Number(clienteId),
            vehiculo_id: Number(vehiculoId),
            fecha_inicio: fechaInicio,
            fecha_fin: fechaFin,
            total: Number(total),
          }),
        },
        sesion.token
      );
      setMensaje("Reserva creada correctamente.");
      cargarTodo();
    } catch (err) {
      setError(err instanceof Error ? err.message : "No pudimos crear la reserva.");
    }
  }

  async function cambiarEstado(id: number, estado: string) {
    setError("");
    setMensaje("");
    try {
      await apiFetch(`/reservas/${id}`, { method: "PATCH", body: JSON.stringify({ estado }) }, sesion.token);
      setMensaje(`Estado actualizado a ${estado}.`);
      await cargarTodo();
      if (seleccionada?.id === id) await abrirDetalle(id);
    } catch (err) {
      setError(err instanceof Error ? err.message : "No se pudo cambiar el estado.");
    }
  }

  async function actualizarReserva(res: Reserva) {
    setError("");
    setMensaje("");
    try {
      await apiFetch(
        `/reservas/${res.id}`,
        {
          method: "PUT",
          body: JSON.stringify({
            cliente_id: res.cliente_id,
            vehiculo_id: res.vehiculo_id,
            fecha_inicio: res.fecha_inicio,
            fecha_fin: res.fecha_fin,
            total: res.total,
          }),
        },
        sesion.token
      );
      setMensaje(`Reserva #${res.id} actualizada.`);
      await cargarTodo();
    } catch (err) {
      setError(err instanceof Error ? err.message : "No se pudo actualizar la reserva.");
    }
  }

  async function eliminarReserva(id: number) {
    setError("");
    setMensaje("");
    try {
      await apiFetch(`/reservas/${id}`, { method: "DELETE" }, sesion.token);
      setMensaje(`Reserva #${id} eliminada.`);
      if (seleccionada?.id === id) setSeleccionada(null);
      await cargarTodo();
    } catch (err) {
      setError(err instanceof Error ? err.message : "No se pudo eliminar la reserva.");
    }
  }

  async function enviarPago(e: FormEvent) {
    e.preventDefault();
    if (!seleccionada) return;
    setError("");
    setMensaje("");
    setPagando(true);
    try {
      const sol = await apiFetch<SolicitudPago>(
        `/reservas/${seleccionada.id}/pago`,
        {
          method: "POST",
          body: JSON.stringify({ tarjeta, cupon }),
        },
        sesion.token
      );
      setPagoActual(sol);
      setMensaje("Pago pendiente: tu solicitud fue enviada y se actualizará automáticamente.");
    } catch (err) {
      setError(err instanceof Error ? err.message : "No se pudo solicitar el pago.");
    } finally {
      setPagando(false);
    }
  }

  const cuponNormalizado = cupon.trim().toUpperCase();
  const porcentajeDescuento = CUPONES_CONOCIDOS[cuponNormalizado] || 0;
  const montoAntes = seleccionada ? seleccionada.total : 0;
  const montoDespues = montoAntes * (1 - porcentajeDescuento / 100);

  return (
    <div>
      <h1>Reservas</h1>
      {error && <div className="alert error">{error}</div>}
      {mensaje && <div className="alert success">{mensaje}</div>}

      {/* Asistente IA + Formulario de creación */}
      <div className="card">
        <h2>Nueva reserva</h2>
        <div className="precio-box">
          <strong>Asistente inteligente de reservas</strong>
          <p className="muted" style={{ margin: "0.25rem 0 0.6rem" }}>
            Describe qué vehículo necesitas y en qué fechas; rellenaremos el formulario para que lo confirmes.
          </p>
          <div className="row">
            <input
              style={{ flex: 1, minWidth: 240 }}
              placeholder="Ej: Quiero una camioneta del 12 al 15 de diciembre"
              value={fraseIA}
              onChange={(e) => setFraseIA(e.target.value)}
            />
            <button type="button" onClick={interpretarConIA} disabled={cargandoIA || !fraseIA.trim()}>
              {cargandoIA ? "Interpretando..." : "Sugerir con IA"}
            </button>
          </div>
          {infoIA && <div className="alert info" style={{ marginTop: "0.6rem", marginBottom: 0 }}>{infoIA}</div>}
          {errorIA && <div className="alert error" style={{ marginTop: "0.6rem", marginBottom: 0 }}>{errorIA}</div>}
        </div>

        <form onSubmit={crearReserva} className="row" style={{ alignItems: "flex-end" }}>
          <div className="field">
            <label htmlFor="res-vehiculo">Vehículo</label>
            <select id="res-vehiculo" value={vehiculoId} onChange={(e) => setVehiculoId(e.target.value)}>
              {vehiculos.map((v) => (
                <option key={v.ID} value={v.ID}>
                  #{v.ID} {v.Marca} {v.Modelo} (${v.PrecioDia}/día)
                </option>
              ))}
            </select>
          </div>
          <div className="field">
            <label htmlFor="res-cliente">Cliente ID</label>
            <input id="res-cliente" type="number" min={1} value={clienteId} onChange={(e) => setClienteId(e.target.value)} required />
          </div>
          <div className="field">
            <label htmlFor="res-inicio">Fecha inicio</label>
            <input id="res-inicio" type="date" value={fechaInicio} onChange={(e) => setFechaInicio(e.target.value)} required />
          </div>
          <div className="field">
            <label htmlFor="res-fin">Fecha fin</label>
            <input id="res-fin" type="date" value={fechaFin} onChange={(e) => setFechaFin(e.target.value)} required />
          </div>
          <div className="field">
            <label htmlFor="res-total">Total ($)</label>
            <input id="res-total" type="number" step="0.01" min={1} value={total} onChange={(e) => setTotal(e.target.value)} required />
          </div>
          <div className="field">
            <button type="submit">Crear reserva</button>
          </div>
        </form>
      </div>

      {/* Tabla de reservas */}
      <div className="card">
        <h2>Listado de reservas</h2>
        {cargando ? (
          <p>Cargando reservas...</p>
        ) : reservas.length === 0 ? (
          <p>Todavía no tienes reservas registradas.</p>
        ) : (
          <table>
            <thead>
              <tr>
                <th>#</th>
                <th>Vehículo</th>
                <th>Fechas</th>
                <th>Total</th>
                <th>Estado</th>
                <th>Acciones</th>
              </tr>
            </thead>
            <tbody>
              {reservas.map((r) => (
                <tr key={r.id}>
                  <td>{r.id}</td>
                  <td>Vehículo #{r.vehiculo_id}</td>
                  <td>
                    {r.fecha_inicio} → {r.fecha_fin}
                  </td>
                  <td>${r.total.toFixed(2)}</td>
                  <td>
                    <span
                      className={`badge ${
                        r.estado === "pagada" || r.estado === "finalizada"
                          ? "ok"
                          : r.estado === "cancelada"
                          ? "err"
                          : "warn"
                      }`}
                    >
                      {r.estado}
                    </span>
                  </td>
                  <td>
                    <div className="row">
                      <button type="button" className="secondary" onClick={() => abrirDetalle(r.id)}>
                        Ver / Pagar
                      </button>
                      {sesion.rol === "agente" && r.estado === "pendiente" && (
                        <button type="button" onClick={() => cambiarEstado(r.id, "confirmada")}>
                          Confirmar
                        </button>
                      )}
                      {sesion.rol === "agente" && (r.estado === "confirmada" || r.estado === "pagada") && (
                        <button type="button" onClick={() => cambiarEstado(r.id, "en_curso")}>
                          Iniciar alquiler
                        </button>
                      )}
                      {sesion.rol === "agente" && r.estado === "en_curso" && (
                        <button type="button" onClick={() => cambiarEstado(r.id, "finalizada")}>
                          Finalizar
                        </button>
                      )}
                      {sesion.rol === "agente" && (
                        <>
                          <button type="button" className="secondary" onClick={() => actualizarReserva(r)}>
                            Guardar
                          </button>
                          <button type="button" className="danger" onClick={() => eliminarReserva(r.id)}>
                            Eliminar
                          </button>
                        </>
                      )}
                    </div>
                  </td>
                </tr>
              ))}
            </tbody>
          </table>
        )}
      </div>

      {/* Detalle y Pago de prueba */}
      {seleccionada && (
        <div className="card">
          <h2>
            Detalle de reserva #{seleccionada.id} — Estado: {seleccionada.estado}
          </h2>
          {pagoActual && (
            <div className={`alert ${pagoActual.estado === "aprobado" ? "success" : pagoActual.estado === "rechazado" ? "error" : "info"}`}>
              <strong>Estado del pago: </strong>
              {pagoActual.estado === "pendiente" ? "Pago pendiente" : pagoActual.estado}
              {pagoActual.monto_cobrado > 0 && ` · Monto cobrado: $${(pagoActual.monto_cobrado / 100).toFixed(2)}`}
              {pagoActual.motivo && ` · Motivo: ${pagoActual.motivo}`}
            </div>
          )}

          {seleccionada.estado === "confirmada" && (!pagoActual || pagoActual.estado === "rechazado") && (
            <form onSubmit={enviarPago}>
              <h3>Pago de prueba</h3>
              <p className="muted">
                Pasarela simulada (nunca ingreses una tarjeta real). Tarjetas válidas: <code>4242 4242 4242 4242</code> (aprobada) o <code>4000 0000 0000 0002</code> (rechazada).
              </p>
              <div className="field">
                <label htmlFor="pago-tarjeta">Tarjeta de prueba</label>
                <input id="pago-tarjeta" value={tarjeta} onChange={(e) => setTarjeta(e.target.value)} required />
              </div>
              <div className="field">
                <label htmlFor="pago-cupon">Cupón promocional (opcional)</label>
                <input
                  id="pago-cupon"
                  value={cupon}
                  onChange={(e) => setCupon(e.target.value)}
                  placeholder="Ej: BIENVENIDA10"
                />
              </div>
              <div className="precio-box">
                <div>
                  <strong>Monto antes del cupón:</strong> ${montoAntes.toFixed(2)}
                </div>
                <div>
                  <strong>Descuento aplicado:</strong> {porcentajeDescuento}%
                </div>
                <div style={{ fontSize: "1.1rem", marginTop: "0.25rem" }}>
                  <strong>Monto después del cupón:</strong> ${montoDespues.toFixed(2)}
                </div>
              </div>
              <button type="submit" disabled={pagando}>
                {pagando ? "Enviando solicitud de pago..." : "Pagar reserva"}
              </button>
            </form>
          )}
        </div>
      )}
    </div>
  );
}
