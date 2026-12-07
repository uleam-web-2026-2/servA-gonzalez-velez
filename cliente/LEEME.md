# Cliente Web — RentCar (`cliente/`)

Aplicación web desarrollada con **Vite + React + TypeScript** y gestionada con **`bun`**.

## Requisitos
- [Bun](https://bun.sh) 1.1+

## Ejecución local
```bash
cd cliente
bun install
VITE_URL_API=http://localhost:8080 bun run dev
```
Abre `http://localhost:5173`.

## Compilación para producción
```bash
VITE_URL_API=https://api.tu-dominio.com bun run build
```

## Despliegue en Dokploy
El archivo `cliente/Dockerfile` compila la aplicación con `bun` y sirve los archivos estáticos en Nginx con soporte para rutas SPA (`/privacidad`, `/registro`, `/reservas`, `/reportes`, etc.). Configura el argumento de compilación `VITE_URL_API` apuntando a la dirección HTTPS de tu API.
