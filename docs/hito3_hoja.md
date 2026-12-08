# Hoja del Hito 3 — RentCar (`servA-gonzalez-reina`)

Pareja: `Gonzalez Reina Isaac Mateo` y `Velez Briones Jipson Jordan` · Producto: **RentCar**

---

## 1. Direcciones y acceso

- **API:** `https://rentcar-api.codidevs.com` (`GET /salud` -> `200`)
- **Microservicio de pagos:** `https://rentcar-pagos.codidevs.com` (`GET /salud` -> `200`)
- **Cliente web:** `https://rentcar.codidevs.com`
- **Servidor MCP:** `https://rentcar-api.codidevs.com/mcp` (`GET /salud` en la misma API -> `200`)
- **Contrato publicado:** `https://rentcar-api.codidevs.com/docs`
- **Ruta del registro:** `https://rentcar.codidevs.com/registro`
- **Ruta del aviso de privacidad:** `https://rentcar.codidevs.com/privacidad`

### Usuarios de demostración (inventados, activos hasta el viernes 11)
| Rol | Usuario | Clave | Uso |
| --- | --- | --- | --- |
| `cliente` | `ana` | `ana-2026` | Dueña de reservas (solo ve lo suyo) |
| `cliente` (segundo usuario) | `eva` | `eva-2026` | Comprobación de aislamiento (no recibe avisos ni ve reservas de `ana`) |
| `agente` | `luis` | `luis-2026` | Dueño del negocio (ve todas las reservas, confirma, reportes GraphQL) |

- **Petición que cambia el estado de un registro:** `PATCH /reservas/{id}` con cuerpo `{"estado": "confirmada"}`, rol permitido: `agente` (`luis`).
- **Ruta que un rol no puede usar (403):** `PATCH /reservas/1` con rol `cliente` (`ana`).
- **Palabras legítimas de la lista «Datos creíbles»:** `prueba` (utilizada únicamente en «Pago de prueba» y «Tarjeta de prueba» según lo exigido por el apartado 4.1 del enunciado).

---

## 2. El cliente

- **Plataforma:** Aplicación web responsiva en **Vite + React + TypeScript** (gestionada con `bun`), desplegada en Dokploy (Nginx SPA).
- **Cómo se abre o ejecuta:** Abrir la dirección HTTPS publicada en cualquier navegador moderno; en local, `cd cliente && bun install && bun run dev` (`http://localhost:5173`).

| Rol | Pantalla (ruta) | Rutas de la API que llama | Mensaje de carga | Mensaje de «no hay datos» | Mensaje de error |
| --- | --- | --- | --- | --- | --- |
| Público / ambos | Catálogo (`/vehiculos`) | `GET /vehiculos` | `Cargando vehículos disponibles...` | `No hay vehículos disponibles en este momento.` | `No pudimos cargar el catálogo de vehículos. Intenta recargar la página.` |
| Público | Iniciar sesión (`/login`) | `POST /login` | `Verificando credenciales...` | N/A | `No pudimos iniciar tu sesión. Verifica tus datos.` |
| Público | Crear cuenta (`/registro`) | `POST /registro` | `Creando cuenta...` | N/A | `No pudimos crear tu cuenta en este momento.` |
| Público | Aviso de privacidad (`/privacidad`) | — | — | — | — |
| `cliente` y `agente` | Sucursales (`/sucursales`) | `GET /sucursales` | `Cargando sucursales...` | `No hay sucursales registradas todavía.` | `No pudimos cargar las sucursales en este momento.` |
| `cliente` y `agente` | Reservas (`/reservas`) | `GET /reservas`, `POST /reservas`, `GET /reservas/{id}`, `PUT /reservas/{id}`, `PATCH /reservas/{id}`, `DELETE /reservas/{id}`, `POST /reservas/{id}/pago`, `GET /reservas/{id}/pago`, `POST /reservas/interpretar`, `WS /ws` | `Cargando reservas...` | `Todavía no tienes reservas registradas.` | `No pudimos cargar tus reservas en este momento.` |
| `agente` | Gestión (`/gestion`) | `GET /clientes`, `GET /usuarios`, `GET /pagos` | `Cargando datos de gestión...` | `No hay clientes registrados.` / `No hay personal registrado.` / `No hay comprobantes registrados.` | `No pudimos cargar el panel de gestión en este momento.` |
| `agente` | Reportes (`/reportes`) | `POST /graphql` | `Cargando reportes de negocio...` | `No existen reservas para resumir todavía.` / `No existen vehículos con historial para reportar.` | `No pudimos cargar los reportes. Verifica que tengas permiso de agente.` |

---

## 3. Matriz rol × ruta

| Ruta | Método | Público | `cliente` | `agente` |
| --- | --- | --- | --- | --- |
| `/salud` | `GET` | 200 | 200 | 200 |
| `/docs` | `GET` | 200 | 200 | 200 |
| `/login` | `POST` | 200 / 401 / 429 | 200 | 200 |
| `/registro` | `POST` | 201 / 409 / 422 | 201 | 201 |
| `/vehiculos` | `GET` | 200 | 200 | 200 |
| `/sucursales` | `GET` | 401 | 200 | 200 |
| `/reservas` | `GET` | 401 | 200 (solo propias) | 200 (todas) |
| `/reservas` | `POST` | 401 | 201 | 201 |
| `/reservas/{id}` | `GET` | 401 | 200 (si es suya) / 403 | 200 |
| `/reservas/{id}` | `PUT` | 401 | 403 | 200 |
| `/reservas/{id}` | `PATCH` | 401 | 403 | 200 / 422 |
| `/reservas/{id}` | `DELETE` | 401 | 403 | 200 |
| `/reservas/{id}/pago` | `POST` | 401 | 202 (si es suya) / 403 / 409 / 422 | 202 / 403 |
| `/reservas/{id}/pago` | `GET` | 401 | 200 (si es suya) / 403 | 200 |
| `/reservas/interpretar` | `POST` | 401 | 200 / 422 / 429 / 503 | 200 / 422 / 429 / 503 |
| `/clientes` | `GET` | 401 | 200 | 200 |
| `/usuarios` | `GET` | 401 | 200 | 200 |
| `/pagos` | `GET` | 401 | 200 | 200 |
| `/graphql` | `POST` | 401 | 403 | 200 |
| `/ws` | `GET` (WS) | 401 | 101 | 101 |
| `/mcp` | `POST` | 401 | 200 (permisos de cliente) | 200 (permisos de agente) |

---

## 4. Los mensajes de pagos

- **Cola:** tabla de pendientes en PostgreSQL `cola.mensajes` (esquema `cola` en la base de la API, accedida por `pagos` con el usuario restringido `pagos_cola`).
- **Clave de idempotencia:** `clave` (`PRIMARY KEY` de la tabla `cobros` en la base `pagos`, y `UNIQUE` en `solicitudes_pago`).
- **Prueba automática de idempotencia:** `TestMismoPagoDosVecesSeCobraUnaVez` en `pagos/internal/cobros/cobros_test.go`.

| Mensaje (`tema`) | Campos (`nombre: tipo`) | Lo publica | Lo consume |
| --- | --- | --- | --- |
| `cobro_pedido` | `clave: string` · `reserva_id: uint` · `monto: int (centavos)` · `cupon: string` · `tarjeta: string` | API (`internal/almacen/pagos.go`) | `pagos` (`pagos/main.go`) |
| `cobro_resuelto` | `clave: string` · `reserva_id: uint` · `estado: string (aprobado\|rechazado)` · `monto_cobrado: int` · `motivo: string` | `pagos` (`pagos/internal/cobros/cobros.go`) | API (`internal/transporte/pagos.go`) |

---

## 5. Los avisos del WebSocket

- **Dirección:** `wss://rentcar-api.codidevs.com/ws?token=<token>`

| `tipo` | Cuándo se emite | Quién lo recibe |
| --- | --- | --- |
| `reserva_nueva` | Al crearse una reserva (`POST /reservas` o MCP `crear_reserva`) | Todos los `agente` conectados |
| `estado_cambiado` | Al cambiar el estado (`PATCH /reservas/{id}` o MCP `cancelar_mi_reserva` / `cambiar_estado`) | El dueño (`creado_por`) de la reserva y, en cancelaciones, los `agente` conectados |
| `pago_aprobado` | Cuando llega `cobro_resuelto` aprobado desde `pagos` | El dueño (`creado_por`) de la reserva y los `agente` conectados |
| `pago_rechazado` | Cuando llega `cobro_resuelto` rechazado desde `pagos` | El dueño (`creado_por`) de la reserva y los `agente` conectados |

---

## 6. Los reportes de GraphQL

- **Endpoint:** `POST /graphql` · **Rol permitido:** `agente` (`luis`) · **Límite configurado:** `MaxProfundidad = 5` (`internal/reportes/graphql.go`).
- **Consulta 1 (reservas por estado):**
  ```graphql
  { reservasPorEstado { estado cantidad total } }
  ```
- **Consulta 2 (vehículos más reservados):**
  ```graphql
  { vehiculosMasReservados(limite: 5) { vehiculoId marca modelo tipo cantidadReservas ingresosTotales } }
  ```
- **Consulta que supera el límite (profundidad 6 > 5, rechazada con 400 + `errors`):**
  ```graphql
  { vehiculosMasReservados { reservas { vehiculo { reservas { vehiculo { marca } } } } } }
  ```

---

## 7. La IA

### Función de negocio con modelo
- **Función:** Interpretar una frase en lenguaje natural para sugerir un vehículo y fechas de reserva (sin guardar nada).
- **Ruta:** `POST /reservas/interpretar`
- **Cuerpo de ejemplo:** `{"texto": "Quiero una camioneta del 12 al 15 de diciembre"}`
- **Proveedores configurados:** Google Gemini y Groq.
- **Variable de entorno que los cambia:** `PROVEEDOR_IA` (`gemini` o `groq`).
- **Límite de uso:** `10` llamadas por hora por usuario (`LIMITE_IA_POR_HORA`, responde `429` al superarlo).

### Herramientas del servidor MCP (`/mcp`)
| Herramienta | Qué hace | ¿Cambia estado? | Argumentos de ejemplo | Rol que no puede usarla |
| --- | --- | --- | --- | --- |
| `mis_reservas` | Lista las reservas visibles para el usuario | No | `{}` | — |
| `ver_reserva` | Muestra una reserva por su ID | No | `{"id": 1}` | Otro `cliente` (`403`) |
| `crear_reserva` | Crea una reserva pendiente a nombre del usuario | Sí | `{"vehiculo_id": 1, "fecha_inicio": "2026-12-12", "fecha_fin": "2026-12-14", "total": 70}` | — |
| `cancelar_mi_reserva` | Cancela una reserva propia y avisa al negocio por WS | Sí | `{"id": 1}` | Otro `cliente` (`403`) |
| `cambiar_estado` | Cambia el estado administrativo de una reserva | Sí | `{"id": 1, "estado": "confirmada"}` | `cliente` (`403`) |

---

## 8. El embudo

- **Fecha de publicación en red social:** *(completar al publicar)*
- **Analítica de terceros:** Cloudflare Web Analytics

| Etapa | Tabla `eventos_embudo` | Analítica web (Cloudflare) | Red social |
| --- | --- | --- | --- |
| Llegaron (`?ref=...`) | 0 | 0 | 0 |
| Se registraron | 0 | — | — |
| Completaron pago con cupón | 0 | — | — |

---

## 9. El cambio anunciado

- **Enlace al Pull Request («Cambio del cliente»):** *(pegar URL del PR de `cambio-del-cliente` → `main` al abrirlo en GitHub)*

### Comparación predicho vs. tocado de verdad (Criterios 8 y 9, hasta `docs/hito3/listos-8-9.md`)

| Archivo | Predicho en `prediccion.md` | Tocado en el PR (8 y 9) |
| --- | --- | --- |
| `internal/reservas/pago.go` | Sí | Sí |
| `internal/reservas/servicio.go` | Sí | Sí |
| `internal/reservas/quien.go` | Sí | Sí |
| `internal/reservas/pagar.go` | Sí | Sí |
| `internal/almacen/pagos.go` | Sí | Sí |
| `internal/transporte/pagos.go` | Sí | Sí |
| `internal/reservas/criterios_8_9_test.go` | Sí | Sí |
| `internal/transporte/criterios_8_9_test.go` | Sí | Sí |

- **Precisión:** 8/8 archivos tocados estaban en la predicción (**100%** ≥ 80%) y 8/8 archivos predichos se tocaron (**100%** ≥ 50%).
- **Líneas borradas vs. agregadas (8 y 9):** 35 borradas frente a 802 agregadas (**4.4%** < 50%).

---

## 10. Recuadro de cumplimiento

- ☑ Todo publicado con HTTPS
- ☑ Contrato sin «(plan)» (`redocly lint` 0 errores, 0 avisos)
- ☑ Cliente completo de los dos roles
- ☐ Cinco pruebas con sus cambios
- ☐ Embudo medido con analítica de un tercero
- ☑ Pagos aparte, con su cola
- ☑ Pendiente con pagos caído y cobro una sola vez
- ☑ WebSocket con sesión
- ☑ Reportes por GraphQL con límite
- ☑ 401, 403, CORS y 429
- ☑ IA desde el servidor, con dos proveedores
- ☑ Servidor MCP con los permisos del usuario
- ☐ Pull request del cambio con su predicción
- ☑ Integración continua en verde
