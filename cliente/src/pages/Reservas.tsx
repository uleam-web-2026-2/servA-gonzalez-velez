import { FormEvent, useCallback, useEffect, useRef, useState } from "react";
import { useSearchParams } from "react-router-dom";
import { apiFetch, normalizarReserva, Reserva, SesionGuardada, SolicitudPago, Vehiculo } from "../api";
import { estaDisponibleEnFlota, obtenerMetaVehiculo } from "../vehiculosMeta";

interface Props {
  sesion: SesionGuardada;
  wsTick: number;
}

interface ClienteItem {
  ID: number;
  Nombre: string;
  Correo: string;
}

const CUPONES_CONOCIDOS: Record<string, number> = {
  BIENVENIDA10: 10,
};

function calcularDias(inicio: string, fin: string): number {
  if (!inicio || !fin) return 0;
  const d1 = new Date(inicio + "T00:00:00");
  const d2 = new Date(fin + "T00:00:00");
  const diff = Math.round((d2.getTime() - d1.getTime()) / (1000 * 60 * 60 * 24));
  return Number.isFinite(diff) ? diff : 0;
}

function fechasSeSolapan(inicioA: string, finA: string, inicioB: string, finB: string): boolean {
  return inicioA < finB && finA > inicioB;
}

export function ReservasPage({ sesion, wsTick }: Props) {
  const [searchParams] = useSearchParams();
  const [reservas, setReservas] = useState<Reserva[]>([]);
  const [vehiculos, setVehiculos] = useState<Vehiculo[]>([]);
  const [clientes, setClientes] = useState<ClienteItem[]>([]);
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
  const [creando, setCreando] = useState(false);

  // Detalle y Pasarela de pago de prueba
  const [seleccionada, setSeleccionada] = useState<Reserva | null>(null);
  const [pagoActual, setPagoActual] = useState<SolicitudPago | null>(null);
  const [titularTarjeta, setTitularTarjeta] = useState(() => sesion.usuario.toUpperCase());
  const [tarjeta, setTarjeta] = useState("4242 4242 4242 4242");
  const [vencimiento, setVencimiento] = useState("12/29");
  const [cvv, setCvv] = useState("424");
  const [cupon, setCupon] = useState(() =>
    localStorage.getItem("rentcar_ref") ? "BIENVENIDA10" : ""
  );
  const [pagando, setPagando] = useState(false);
  const pasarelaRef = useRef<HTMLDivElement | null>(null);

  const cargarTodo = useCallback(async () => {
    setError("");
    try {
      const [resLista, vehLista, cliLista] = await Promise.all([
        apiFetch<Record<string, unknown>[]>("/reservas", {}, sesion.token),
        apiFetch<Vehiculo[]>("/vehiculos"),
        apiFetch<ClienteItem[]>("/clientes", {}, sesion.token).catch(() => []),
      ]);
      const listaRes = Array.isArray(resLista) ? resLista.map(normalizarReserva) : [];
      const listaVeh = Array.isArray(vehLista) ? vehLista : [];
      const listaCli = Array.isArray(cliLista) ? cliLista : [];

      setReservas(listaRes);
      setVehiculos(listaVeh);
      setClientes(listaCli);

      // Si el usuario tiene rol cliente, asociar automáticamente su perfil de cliente (no editable)
      if (sesion.rol === "cliente" && listaCli.length > 0) {
        const propio = listaCli.find(
          (c) =>
            c.Nombre.trim().toLowerCase() === sesion.usuario.trim().toLowerCase() ||
            c.Correo.trim().toLowerCase().startsWith(sesion.usuario.trim().toLowerCase() + "@")
        );
        if (propio) {
          setClienteId(String(propio.ID));
        } else {
          setClienteId(String(listaCli[0].ID));
        }
      }

      // Si no se pasó ?vehiculo= y el actual no existe o no está disponible, elegir el primero disponible
      if (!searchParams.get("vehiculo") && listaVeh.length > 0) {
        const actual = listaVeh.find((v) => String(v.ID) === vehiculoId);
        if (!actual || !estaDisponibleEnFlota(actual)) {
          const primeroDisp = listaVeh.find(estaDisponibleEnFlota) || listaVeh[0];
          setVehiculoId(String(primeroDisp.ID));
        }
      }
    } catch (err) {
      setError(err instanceof Error ? err.message : "No pudimos cargar tus reservas en este momento.");
    } finally {
      setCargando(false);
    }
  }, [sesion.token, sesion.rol, sesion.usuario, searchParams, vehiculoId]);

  useEffect(() => {
    cargarTodo();
  }, [cargarTodo, wsTick]);

  const vehiculoSeleccionado = vehiculos.find((x) => String(x.ID) === vehiculoId) || vehiculos[0];
  const metaSeleccionado = vehiculoSeleccionado ? obtenerMetaVehiculo(vehiculoSeleccionado) : null;
  const diasCalculados = calcularDias(fechaInicio, fechaFin);
  const fechasValidas = diasCalculados > 0;
  const totalCalculado =
    vehiculoSeleccionado && fechasValidas ? diasCalculados * vehiculoSeleccionado.PrecioDia : 0;

  // Verificar disponibilidad de flota + choque de fechas con reservas activas
  const conflictoFechas =
    vehiculoSeleccionado && fechasValidas
      ? reservas.some(
          (r) =>
            r.vehiculo_id === vehiculoSeleccionado.ID &&
            r.estado !== "cancelada" &&
            r.estado !== "finalizada" &&
            fechasSeSolapan(fechaInicio, fechaFin, r.fecha_inicio, r.fecha_fin)
        )
      : false;
  const vehiculoDisponible =
    Boolean(vehiculoSeleccionado) &&
    estaDisponibleEnFlota(vehiculoSeleccionado!) &&
    !conflictoFechas;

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
      setInfoIA(`Sugerencia lista en ${ms} ms. Revisa el vehículo, fechas y total calculado para confirmar.`);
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

    if (!fechasValidas) {
      setError("La fecha de devolución debe ser posterior a la fecha de retiro.");
      return;
    }
    if (!vehiculoDisponible) {
      setError("El vehículo seleccionado no está disponible para esas fechas. Elige otro vehículo o rango.");
      return;
    }

    setCreando(true);
    try {
      const nuevaRaw = await apiFetch<Record<string, unknown>>(
        "/reservas",
        {
          method: "POST",
          body: JSON.stringify({
            cliente_id: Number(clienteId),
            vehiculo_id: Number(vehiculoId),
            fecha_inicio: fechaInicio,
            fecha_fin: fechaFin,
            total: Number(totalCalculado.toFixed(2)),
          }),
        },
        sesion.token
      );
      const nueva = normalizarReserva(nuevaRaw);
      setSeleccionada(nueva);
      setPagoActual(null);
      setMensaje(`Reserva #${nueva.id} confirmada. Completa ahora el pago de prueba abajo.`);
      await cargarTodo();
      setTimeout(() => {
        pasarelaRef.current?.scrollIntoView({ behavior: "smooth", block: "start" });
      }, 100);
    } catch (err) {
      setError(err instanceof Error ? err.message : "No pudimos crear la reserva.");
    } finally {
      setCreando(false);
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
  const puedePagarSeleccionada =
    Boolean(seleccionada) &&
    (seleccionada!.estado === "pendiente" || seleccionada!.estado === "confirmada") &&
    (!pagoActual || pagoActual.estado === "rechazado");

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
          <div className="kpi-label">Confirmadas</div>
          <div className="kpi-value" style={{ color: "var(--info)" }}>{countConf}</div>
        </div>
        <div className="kpi-card">
          <div className="kpi-label">Pagadas</div>
          <div className="kpi-value" style={{ color: "var(--success)" }}>{countPag}</div>
        </div>
      </div>

      {/* Nueva reserva + Asistente IA */}
      <div className="card">
        <div className="row" style={{ justifyContent: "space-between", marginBottom: "0.75rem" }}>
          <h2 style={{ margin: 0 }}>Nueva reserva</h2>
          <span className="badge info">
            Titular: {sesion.usuario} ({sesion.rol})
          </span>
        </div>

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

        {/* Vista previa del vehículo seleccionado con capacidad y disponibilidad */}
        {vehiculoSeleccionado && metaSeleccionado && (
          <div
            style={{
              display: "grid",
              gridTemplateColumns: "minmax(150px, 210px) 1fr",
              gap: "1rem",
              alignItems: "center",
              padding: "0.9rem",
              marginBottom: "1rem",
              borderRadius: "12px",
              border: "1px solid var(--border)",
              background: "var(--surface-soft, #f8fafc)",
            }}
          >
            <img
              src={metaSeleccionado.imagen}
              alt={`${vehiculoSeleccionado.Marca} ${vehiculoSeleccionado.Modelo}`}
              style={{
                width: "100%",
                height: "120px",
                objectFit: "cover",
                borderRadius: "10px",
              }}
            />
            <div>
              <div className="row" style={{ justifyContent: "space-between", marginBottom: "0.3rem" }}>
                <strong style={{ fontSize: "1.08rem" }}>
                  {vehiculoSeleccionado.Marca} {vehiculoSeleccionado.Modelo}
                </strong>
                <span className={`badge ${vehiculoDisponible ? "ok" : "err"}`}>
                  {!estaDisponibleEnFlota(vehiculoSeleccionado)
                    ? `Flota: ${vehiculoSeleccionado.EstadoFlota}`
                    : conflictoFechas
                    ? "Ocupado en esas fechas"
                    : "Disponible"}
                </span>
              </div>
              <div className="vehicle-specs" style={{ marginBottom: "0.45rem" }}>
                <span className="spec-chip">Admite {metaSeleccionado.capacidad} personas</span>
                <span className="spec-chip" style={{ textTransform: "capitalize" }}>
                  {vehiculoSeleccionado.Tipo}
                </span>
                <span className="spec-chip">{metaSeleccionado.transmision}</span>
                <span className="spec-chip">{metaSeleccionado.maletas} maletas</span>
              </div>
              <div className="muted" style={{ fontSize: "0.9rem" }}>
                Tarifa: <strong className="mono">${vehiculoSeleccionado.PrecioDia.toFixed(2)}/día</strong>
                {fechasValidas && (
                  <>
                    {" "}
                    · {diasCalculados} {diasCalculados === 1 ? "día" : "días"} ={" "}
                    <strong className="mono" style={{ color: "var(--text)" }}>
                      ${totalCalculado.toFixed(2)}
                    </strong>
                  </>
                )}
              </div>
            </div>
          </div>
        )}

        <form onSubmit={crearReserva} className="row" style={{ alignItems: "flex-end" }}>
          <div className="field" style={{ flex: "1.6 1 240px" }}>
            <label htmlFor="res-vehiculo">Vehículo</label>
            <select id="res-vehiculo" value={vehiculoId} onChange={(e) => setVehiculoId(e.target.value)}>
              {vehiculos.map((v) => {
                const meta = obtenerMetaVehiculo(v);
                const disp = estaDisponibleEnFlota(v);
                return (
                  <option key={v.ID} value={v.ID} disabled={!disp}>
                    {v.Marca} {v.Modelo} ({v.Tipo} · {meta.capacidad} personas) — ${v.PrecioDia}/día
                    {disp ? "" : ` [${v.EstadoFlota}]`}
                  </option>
                );
              })}
            </select>
          </div>

          {sesion.rol === "agente" && clientes.length > 0 && (
            <div className="field" style={{ flex: "1 1 160px" }}>
              <label htmlFor="res-cliente">Cliente</label>
              <select id="res-cliente" value={clienteId} onChange={(e) => setClienteId(e.target.value)}>
                {clientes.map((c) => (
                  <option key={c.ID} value={c.ID}>
                    {c.Nombre} (#{c.ID})
                  </option>
                ))}
              </select>
            </div>
          )}

          <div className="field" style={{ flex: "1 1 140px" }}>
            <label htmlFor="res-inicio">Retiro</label>
            <input
              id="res-inicio"
              type="date"
              value={fechaInicio}
              onChange={(e) => setFechaInicio(e.target.value)}
              required
            />
          </div>
          <div className="field" style={{ flex: "1 1 140px" }}>
            <label htmlFor="res-fin">Devolución</label>
            <input
              id="res-fin"
              type="date"
              min={fechaInicio}
              value={fechaFin}
              onChange={(e) => setFechaFin(e.target.value)}
              required
            />
          </div>
          <div className="field" style={{ flex: "0.9 1 130px" }}>
            <label htmlFor="res-total">Total calculado</label>
            <input
              id="res-total"
              className="mono"
              value={fechasValidas ? `$${totalCalculado.toFixed(2)}` : "Fechas inválidas"}
              readOnly
              disabled
              style={{ fontWeight: 700 }}
            />
          </div>
          <div className="field">
            <button
              type="submit"
              className="dark"
              disabled={creando || !fechasValidas || !vehiculoDisponible}
            >
              {creando ? "Confirmando..." : "Confirmar y pasar a pago"}
            </button>
          </div>
        </form>
      </div>

      {/* Detalle y Pasarela de pago de prueba */}
      {seleccionada && (
        <div ref={pasarelaRef} className="card" style={{ borderColor: "var(--accent-border)" }}>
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

          {puedePagarSeleccionada && (
            <form onSubmit={enviarPago} className="payment-grid">
              <div>
                <h3 style={{ marginBottom: "0.35rem" }}>Pago de prueba · Pasarela simulada</h3>
                <p className="muted" style={{ marginTop: 0 }}>
                  Pasarela ficticia para demostración (nunca ingreses una tarjeta real). Elige una de las dos tarjetas de prueba:
                </p>

                <div className="row" style={{ marginBottom: "0.9rem" }}>
                  <button
                    type="button"
                    className="secondary sm"
                    onClick={() => {
                      setTarjeta("4242 4242 4242 4242");
                      setVencimiento("12/29");
                      setCvv("424");
                    }}
                  >
                    Tarjeta aprobada (4242)
                  </button>
                  <button
                    type="button"
                    className="secondary sm"
                    onClick={() => {
                      setTarjeta("4000 0000 0000 0002");
                      setVencimiento("08/28");
                      setCvv("002");
                    }}
                  >
                    Tarjeta rechazada (0002)
                  </button>
                </div>

                <div className="field">
                  <label htmlFor="pago-titular">Nombre en la tarjeta (ficticio)</label>
                  <input
                    id="pago-titular"
                    value={titularTarjeta}
                    onChange={(e) => setTitularTarjeta(e.target.value)}
                    placeholder="Nombre del titular"
                    required
                  />
                </div>

                <div className="field">
                  <label htmlFor="pago-tarjeta">Número de tarjeta de prueba</label>
                  <input
                    id="pago-tarjeta"
                    className="mono"
                    value={tarjeta}
                    onChange={(e) => setTarjeta(e.target.value)}
                    required
                  />
                </div>

                <div className="row">
                  <div className="field" style={{ flex: 1 }}>
                    <label htmlFor="pago-vencimiento">Vencimiento (MM/AA)</label>
                    <input
                      id="pago-vencimiento"
                      className="mono"
                      maxLength={5}
                      value={vencimiento}
                      onChange={(e) => setVencimiento(e.target.value)}
                      placeholder="12/29"
                      required
                    />
                  </div>
                  <div className="field" style={{ flex: 1 }}>
                    <label htmlFor="pago-cvv">CVV (ficticio)</label>
                    <input
                      id="pago-cvv"
                      className="mono"
                      maxLength={4}
                      value={cvv}
                      onChange={(e) => setCvv(e.target.value)}
                      placeholder="424"
                      required
                    />
                  </div>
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
                    <span>{(titularTarjeta || sesion.usuario).toUpperCase()}</span>
                    <span className="mono">
                      {vencimiento || "12/29"} · CVV {cvv || "•••"}
                    </span>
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
                  {pagando ? "Procesando pago de prueba..." : `Pagar $${montoDespues.toFixed(2)} ahora`}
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
                        <button
                          type="button"
                          className={r.estado === "pendiente" || r.estado === "confirmada" ? "sm" : "secondary sm"}
                          onClick={() => abrirDetalle(r.id)}
                        >
                          {r.estado === "pendiente" || r.estado === "confirmada" ? "Pagar / Ver" : "Detalle"}
                        </button>
                        {sesion.rol === "agente" && r.estado === "pendiente" && (
                          <button type="button" className="secondary sm" onClick={() => cambiarEstado(r.id, "confirmada")}>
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
