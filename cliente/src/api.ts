export const API_URL = (import.meta.env.VITE_URL_API || "http://localhost:8080").replace(/\/$/, "");

export interface SesionGuardada {
  token: string;
  usuario: string;
  rol: "cliente" | "agente";
}

export interface Vehiculo {
  ID: number;
  SucursalID: number;
  Marca: string;
  Modelo: string;
  Tipo: string;
  PrecioDia: number;
  EstadoFlota: string;
}

export interface Sucursal {
  ID: number;
  Nombre: string;
  Ciudad: string;
  Direccion: string;
  Activa: boolean;
}

export interface Reserva {
  id: number;
  cliente_id: number;
  vehiculo_id: number;
  fecha_inicio: string;
  fecha_fin: string;
  total: number;
  estado: string;
  creado_por?: string;
}

export function normalizarReserva(raw: Record<string, unknown>): Reserva {
  return {
    id: Number(raw.id ?? raw.ID ?? 0),
    cliente_id: Number(raw.cliente_id ?? raw.ClienteID ?? 0),
    vehiculo_id: Number(raw.vehiculo_id ?? raw.VehiculoID ?? 0),
    fecha_inicio: String(raw.fecha_inicio ?? raw.FechaInicio ?? ""),
    fecha_fin: String(raw.fecha_fin ?? raw.FechaFin ?? ""),
    total: Number(raw.total ?? raw.Total ?? 0),
    estado: String(raw.estado ?? raw.Estado ?? ""),
    creado_por: String(raw.creado_por ?? raw.CreadoPor ?? ""),
  };
}

export interface SolicitudPago {
  id?: number;
  reserva_id: number;
  monto: number;
  cupon: string;
  estado: string;
  monto_cobrado: number;
  motivo: string;
}

export function cargarSesion(): SesionGuardada | null {
  try {
    const raw = localStorage.getItem("rentcar_sesion");
    return raw ? (JSON.parse(raw) as SesionGuardada) : null;
  } catch {
    return null;
  }
}

export function guardarSesion(s: SesionGuardada | null) {
  if (!s) {
    localStorage.removeItem("rentcar_sesion");
  } else {
    localStorage.setItem("rentcar_sesion", JSON.stringify(s));
  }
}

export async function apiFetch<T>(
  ruta: string,
  opciones: RequestInit = {},
  token?: string
): Promise<T> {
  const headers: Record<string, string> = {
    "Content-Type": "application/json",
    ...(opciones.headers as Record<string, string> | undefined),
  };
  if (token) {
    headers["Authorization"] = `Bearer ${token}`;
  }
  const resp = await fetch(`${API_URL}${ruta}`, { ...opciones, headers });
  const texto = await resp.text();
  let datos: unknown = null;
  try {
    datos = texto ? JSON.parse(texto) : null;
  } catch {
    datos = texto;
  }
  if (!resp.ok) {
    let msg = "No pudimos completar esta acción en este momento. Intenta de nuevo.";
    if (datos && typeof datos === "object") {
      const obj = datos as Record<string, unknown>;
      if (typeof obj.error === "string") {
        msg = obj.error;
      } else if (obj.error && typeof obj.error === "object" && typeof (obj.error as Record<string, unknown>).mensaje === "string") {
        msg = (obj.error as Record<string, unknown>).mensaje as string;
      } else if (typeof obj.mensaje === "string") {
        msg = obj.mensaje;
      }
    }
    throw new Error(msg);
  }
  if (datos && typeof datos === "object" && "ok" in datos && "datos" in datos) {
    return (datos as { datos: T }).datos;
  }
  return datos as T;
}

export function urlWebSocket(token: string): string {
  const base = API_URL.replace(/^http/, "ws");
  return `${base}/ws?token=${encodeURIComponent(token)}`;
}
