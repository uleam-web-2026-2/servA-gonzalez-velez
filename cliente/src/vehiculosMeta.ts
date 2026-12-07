import { Vehiculo } from "./api";

export interface VehiculoMeta {
  imagen: string;
  capacidad: number;
  transmision: string;
  maletas: number;
}

const METADATOS_VEHICULOS: Record<string, VehiculoMeta> = {
  "toyota corolla": {
    imagen: "/vehiculos/toyota-corolla.jpg",
    capacidad: 5,
    transmision: "Automático",
    maletas: 3,
  },
  "kia rio": {
    imagen: "/vehiculos/kia-rio.jpg",
    capacidad: 5,
    transmision: "Manual",
    maletas: 2,
  },
  "chevrolet colorado": {
    imagen: "/vehiculos/chevrolet-colorado.jpg",
    capacidad: 5,
    transmision: "4x4 Doble Cabina",
    maletas: 4,
  },
};

export function obtenerMetaVehiculo(v: Vehiculo): VehiculoMeta {
  const clave = `${v.Marca} ${v.Modelo}`.trim().toLowerCase();
  if (METADATOS_VEHICULOS[clave]) {
    return METADATOS_VEHICULOS[clave];
  }
  if (v.Tipo === "camioneta") {
    return {
      imagen: "/vehiculos/chevrolet-colorado.jpg",
      capacidad: 5,
      transmision: "4x4 Doble Cabina",
      maletas: 4,
    };
  }
  return {
    imagen: "/vehiculos/toyota-corolla.jpg",
    capacidad: 5,
    transmision: "Automático",
    maletas: 3,
  };
}

export function estaDisponibleEnFlota(v: Vehiculo): boolean {
  return (v.EstadoFlota || "").trim().toLowerCase() === "disponible";
}
