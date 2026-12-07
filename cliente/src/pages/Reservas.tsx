import { FormEvent, useCallback, useEffect, useState } from "react";
import { useSearchParams } from "react-router-dom";
import { apiFetch, normalizarReserva, Reserva, SesionGuardada, SolicitudPago, Vehiculo } from "../api";

interface Props {
  sesion: SesionGuardada;
  wsTick: number;
}

const CUPONES_CONOCIDOS: Record<string, number> = {
  BIENVENIDA10: 10,
};

function calcularDias(inicio: string, fin: string): number {
  const d1 = new Date(inicio + "T00:00:00");
  const d2 = new Date(fin + "T00:00:00");
  const diff = Math.round((d2.getTime() - d1.getTime()) / (1000 * 60 * 60 * 24));
  return diff > 0 ? diff : 1;
}

export function ReservasPage({ sesion, wsTick }: Props) {
  const [searchParams] = useSearchParams();
  const [reservas, setReservas] = useState<Reserva[]>([]);
  const [vehiculos, setVehiculos] = useState<Vehiculo[]>([]);
  const [cargando, setCargando] = useState(true);
  const [error, setError] = useState("");
  const [mensaje, setMensaje] = useState("");

  // Asistente IA + Nueva reserva
  const [fraseIA, setFraseIA] = useState("");
  const [cargandoIA, setCargandoIA] = useState(false);
  const [infoIA, setInfoIA] = useState("");
  const [errorIA, setErrorIA] = useState("");

  const [clienteId, setClienteId] = useState("1");
  const [vehiculoId, setVehiculoId] = useState(() => searchParams.get("vehiculo") || "1");
  const [fechaInicio, setFechaInicio] = useState("2026-12-12");
  const [fechaFin, setFechaFin] = useState("2026-12-14");
  const [total, setTotal] = useState("70");

  // Detalle y Pago de prueba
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
        apiFetch<Record<string, unknown>[]>("/reservas", {}, sesion.token),
        apiFetch<Vehiculo[]>("/vehiculos"),
      ]);
      setReservas(Array.isArray(resLista) ? resLista.map(normalizarReserva) : []);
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

  // Recalcula el total automáticamente cuando cambia vehículo o fechas
  useEffect(() => {
    const v = vehiculos.find((x) => String(x.ID) === vehiculoId);
    if (v) {
      const dias = calcularDias(fechaInicio, fechaFin);
      setTotal((dias * v.PrecioDia).toFixed(2));
    }
  }, [vehiculoId, fechaInicio, fechaFin, vehiculos]);

  const abrirDetalle = useCallback(
    async (id: number) => {
      setMensaje("");
      setError("");
      try {
        const detRaw = await apiFetch<Record<string, unknown>>(`/reservas/${id}`, {}, sesion.token);
        setSeleccionada(normalizarReserva(detRaw));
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
      setMensaje(`Reserva #${id} actualizada a ${estado}.`);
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
      setMensaje(`Reserva #${res.id} guardada.`);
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
      setMensaje("Pago pendiente: tu solicitud entró a la cola y se actualizará automáticamente.");
    } catch (err) {
      setError(err instanceof Error ? err.message : "No se pudo solicitar el pago.");
    } finally {
      setPagando(false);
    }
  }

  const nombreVehiculo = (id: number) => {
    const v = vehiculos.find((x) => x.ID === id);
    return v ? `${v.Marca} ${v.Modelo}` : `Vehículo #${id}`;
  };

  const countPend = reservas.filter((r) => r.estado === "pendiente").length;
  const countConf = reservas.filter((r) => r.estado === "confirmada").length;
  const countPag = reservas.filter((r) => r.estado === "pagada").length;

  const cuponNormalizado = cupon.trim().toUpperCase();
  const porcentajeDescuento = CUPONES_CONOCIDOS[cuponNormalizado] || 0;
  const montoAntes = seleccionada ? seleccionada.total : 0;
  const montoDespues = montoAntes * (1 - porcentajeDescuento / 100);

  return (
    <div>
      <div className="page-header">
        <div>
          <h1>{sesion.rol === "agente" ? "Centro de reservas" : "Mis reservas"}</h1>
          <p className="page-subtitle">
            Crea solicitudes con ayuda de IA, realiza pagos con cupón y sigue los cambios en tiempo real.
          </p>
        </div>
      </div>

      {error && <div className="alert error">{error}</div>}
      {mensaje && <div className="alert success">{mensaje}</div>}

      {/* KPI Strip */}
      <div className="kpi-grid">
        <div className="kpi-card">
          <div className="kpi-label">Total reservas</div>
          <div className="kpi-value">{reservas.length}</div>
        </div>
        <div className="kpi-card">
          <div className="kpi-label">Pendientes</div>
          <div className="kpi-value" style={{ color: "var(--warn)" }}>{countPend}</div>
        </div>
        <div className="kpi-card">
          <div className="kpi-label">Listas para pagar</div>
          <div className="kpi-value" style={{ color: "var(--info)" }}>{countConf}</div>
        </div>
        <div className="kpi-card">
          <div className="kpi-label">Pagadas</div>
          <div className="kpi-value" style={{ color: "var(--success)" }}>{countPag}</div>
        </div>
      </div>

      {/* Nueva reserva + Asistente IA */}
      <div className="card">
        <h2>Nueva reserva</h2>

        <div className="ai-box">
          <div className="row" style={{ justifyContent: "space-between", marginBottom: "0.45rem" }}>
            <strong style={{ fontSize: "0.98rem" }}>Asistente inteligente de reservas (IA)</strong>
            <span className="badge" style={{ background: "rgba(224,83,31,0.22)", color: "#ffb08f" }}>
              Gemini / Groq
            </span>
          </div>
          <p style={{ color: "#94a3b8", fontSize: "0.86rem", margin: "0 0 0.75rem" }}>
            Escribe qué vehículo necesitas y en qué fechas; rellenaremos el formulario para que lo confirmes.
          </p>
          <div className="row" style={{ marginBottom: "0.65rem" }}>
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
          <div className="row" style={{ gap: "0.45rem" }}>
            {[
              "Quiero una camioneta del 12 al 15 de diciembre",
              "Necesito un Toyota Corolla por 2 días desde mañana",
            ].map((ej) => (
              <button key={ej} type="button" className="prompt-chip" onClick={() => setFraseIA(ej)}>
                {ej}
              </button>
            ))}
          </div>
          {infoIA && <div className="alert info" style={{ marginTop: "0.75rem", marginBottom: 0 }}>{infoIA}</div>}
          {errorIA && <div className="alert error" style={{ marginTop: "0.75rem", marginBottom: 0 }}>{errorIA}</div>}
        </div>

        <form onSubmit={crearReserva} className="row" style={{ alignItems: "flex-end" }}>
          <div className="field" style={{ flex: "1.4 1 210px" }}>
            <label htmlFor="res-vehiculo">Vehículo</label>
            <select id="res-vehiculo" value={vehiculoId} onChange={(e) => setVehiculoId(e.target.value)}>
              {vehiculos.map((v) => (
                <option key={v.ID} value={v.ID}>
                  {v.Marca} {v.Modelo} — ${v.PrecioDia}/día ({v.Tipo})
                </option>
              ))}
            </select>
          </div>
          <div className="field" style={{ flex: "0.6 1 90px" }}>
            <label htmlFor="res-cliente">Cliente ID</label>
            <input id="res-cliente" type="number" min={1} value={clienteId} onChange={(e) => setClienteId(e.target.value)} required />
          </div>
          <div className="field" style={{ flex: "1 1 140px" }}>
            <label htmlFor="res-inicio">Retiro</label>
            <input id="res-inicio" type="date" value={fechaInicio} onChange={(e) => setFechaInicio(e.target.value)} required />
          </div>
          <div className="field" style={{ flex: "1 1 140px" }}>
            <label htmlFor="res-fin">Devolución</label>
            <input id="res-fin" type="date" value={fechaFin} onChange={(e) => setFechaFin(e.target.value)} required />
          </div>
          <div className="field" style={{ flex: "0.8 1 110px" }}>
            <label htmlFor="res-total">Total ($)</label>
            <input id="res-total" type="number" step="0.01" min={1} value={total} onChange={(e) => setTotal(e.target.value)} required />
          </div>
          <div className="field">
            <button type="submit" className="dark">Confirmar reserva</button>
          </div>
        </form>
      </div>

      {/* Detalle y Pago de prueba (arriba de la tabla cuando está seleccionado) */}
      {seleccionada && (
        <div className="card" style={{ borderColor: "var(--accent-border)" }}>
          <div className="row" style={{ justifyContent: "space-between", marginBottom: "1rem" }}>
            <div>
              <h2 style={{ marginBottom: "0.2rem" }}>
                Reserva #{seleccionada.id} · {nombreVehiculo(seleccionada.vehiculo_id)}
              </h2>
              <span className="muted">
                {seleccionada.fecha_inicio} → {seleccionada.fecha_fin} · Estado actual:{" "}
                <strong>{seleccionada.estado}</strong>
              </span>
            </div>
            <button type="button" className="secondary sm" onClick={() => setSeleccionada(null)}>
              Cerrar panel
            </button>
          </div>

          {pagoActual && (
            <div
              className={`alert ${
                pagoActual.estado === "aprobado"
                  ? "success"
                  : pagoActual.estado === "rechazado"
                  ? "error"
                  : "info"
              }`}
            >
              <strong>Estado del pago: </strong>
              {pagoActual.estado === "pendiente" ? "Pago pendiente" : pagoActual.estado}
              {pagoActual.monto_cobrado > 0 &&
                ` · Monto cobrado: $${(pagoActual.monto_cobrado / 100).toFixed(2)}`}
              {pagoActual.cupon && ` · Cupón: ${pagoActual.cupon}`}
              {pagoActual.motivo && ` · Motivo: ${pagoActual.motivo}`}
            </div>
          )}

          {seleccionada.estado === "confirmada" && (!pagoActual || pagoActual.estado === "rechazado") && (
            <form onSubmit={enviarPago} className="payment-grid">
              <div>
                <h3 style={{ marginBottom: "0.35rem" }}>Pago de prueba</h3>
                <p className="muted" style={{ marginTop: 0 }}>
                  Pasarela simulada (nunca ingreses una tarjeta real). Elige una de las dos tarjetas fijas:
                </p>

                <div className="row" style={{ marginBottom: "0.9rem" }}>
                  <button
                    type="button"
                    className="secondary sm"
                    onClick={() => setTarjeta("4242 4242 4242 4242")}
                  >
                    Tarjeta aprobada (4242)
                  </button>
                  <button
                    type="button"
                    className="secondary sm"
                    onClick={() => setTarjeta("4000 0000 0000 0002")}
                  >
                    Tarjeta rechazada (0002)
                  </button>
                </div>

                <div className="field">
                  <label htmlFor="pago-tarjeta">Tarjeta de prueba</label>
                  <input
                    id="pago-tarjeta"
                    className="mono"
                    value={tarjeta}
                    onChange={(e) => setTarjeta(e.target.value)}
                    required
                  />
                </div>
                <div className="field">
                  <label htmlFor="pago-cupon">Cupón promocional (opcional)</label>
                  <input
                    id="pago-cupon"
                    className="mono"
                    value={cupon}
                    onChange={(e) => setCupon(e.target.value)}
                    placeholder="BIENVENIDA10"
                  />
                </div>
              </div>

              <div>
                <div className="sim-card">
                  <div className="row" style={{ justifyContent: "space-between" }}>
                    <span style={{ fontSize: "0.75rem", textTransform: "uppercase", letterSpacing: "0.08em", opacity: 0.8 }}>
                      RentCar Pay · Simulado
                    </span>
                    <span className="mono" style={{ fontSize: "0.78rem", opacity: 0.85 }}>
                      PAGO DE PRUEBA
                    </span>
                  </div>
                  <div className="sim-card-number">{tarjeta || "•••• •••• •••• ••••"}</div>
                  <div className="row" style={{ justifyContent: "space-between", fontSize: "0.82rem", opacity: 0.85 }}>
                    <span>{sesion.usuario.toUpperCase()}</span>
                    <span>12/29</span>
                  </div>
                </div>

                <div className="precio-box">
                  <div className="precio-line">
                    <span>Monto antes del cupón</span>
                    <strong className="mono">${montoAntes.toFixed(2)}</strong>
                  </div>
                  <div className="precio-line">
                    <span>Descuento aplicado ({cuponNormalizado || "sin cupón"})</span>
                    <strong className="mono" style={{ color: porcentajeDescuento > 0 ? "var(--success)" : "var(--muted)" }}>
                      -{porcentajeDescuento}%
                    </strong>
                  </div>
                  <div className="precio-line total">
                    <span>Monto después del cupón</span>
                    <span className="mono">${montoDespues.toFixed(2)}</span>
                  </div>
                </div>

                <button type="submit" style={{ width: "100%" }} disabled={pagando}>
                  {pagando ? "Enviando solicitud de pago..." : `Pagar $${montoDespues.toFixed(2)}`}
                </button>
              </div>
            </form>
          )}
        </div>
      )}

      {/* Tabla de reservas */}
      <div className="card">
        <h2>Listado de reservas</h2>
        {cargando ? (
          <div className="empty-state">Cargando reservas...</div>
        ) : reservas.length === 0 ? (
          <div className="empty-state">Todavía no tienes reservas registradas.</div>
        ) : (
          <div className="table-wrap">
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
                    <td className="mono">#{r.id}</td>
                    <td>
                      <strong>{nombreVehiculo(r.vehiculo_id)}</strong>
                    </td>
                    <td className="mono" style={{ fontSize: "0.84rem" }}>
                      {r.fecha_inicio} → {r.fecha_fin}
                    </td>
                    <td className="mono" style={{ fontWeight: 600 }}>
                      ${r.total.toFixed(2)}
                    </td>
                    <td>
                      <span
                        className={`badge ${
                          r.estado === "pagada" || r.estado === "finalizada"
                            ? "ok"
                            : r.estado === "cancelada"
                            ? "err"
                            : r.estado === "confirmada"
                            ? "info"
                            : "warn"
                        }`}
                      >
                        {r.estado}
                      </span>
                    </td>
                    <td>
                      <div className="row" style={{ gap: "0.4rem" }}>
                        <button type="button" className="secondary sm" onClick={() => abrirDetalle(r.id)}>
                          {r.estado === "confirmada" ? "Pagar / Ver" : "Detalle"}
                        </button>
                        {sesion.rol === "agente" && r.estado === "pendiente" && (
                          <button type="button" className="sm" onClick={() => cambiarEstado(r.id, "confirmada")}>
                            Confirmar
                          </button>
                        )}
                        {sesion.rol === "agente" && (r.estado === "confirmada" || r.estado === "pagada") && (
                          <button type="button" className="dark sm" onClick={() => cambiarEstado(r.id, "en_curso")}>
                            Iniciar
                          </button>
                        )}
                        {sesion.rol === "agente" && r.estado === "en_curso" && (
                          <button type="button" className="dark sm" onClick={() => cambiarEstado(r.id, "finalizada")}>
                            Finalizar
                          </button>
                        )}
                        {sesion.rol === "agente" && (
                          <>
                            <button type="button" className="secondary sm" onClick={() => actualizarReserva(r)}>
                              Guardar
                            </button>
                            <button type="button" className="danger sm" onClick={() => eliminarReserva(r.id)}>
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
          </div>
        )}
      </div>
    </div>
  );
}
