# Plan de Trabajo Completo — Hito 3 (RentCar · `servA-gonzalez-reina`)

Este documento detalla el plan completo, fase por fase, para culminar el **Hito 3** del proyecto **RentCar** (`github.com/uleam-web-2026-2/servA-gonzalez-reina`), cubriendo los **3 pilares (100 puntos)**, las guías técnicas de despliegue, pagos, IA y MCP, las pruebas con usuarios reales, la campaña en redes sociales, el cambio anunciado y la defensa.

---

## 1. Decisiones de arquitectura y stack confirmadas

1. **Infraestructura de despliegue:** **VPS propia con Dokploy** (PostgreSQL 16 + contenedores independientes para API, `pagos/` y `cliente/` con dominios públicos HTTPS vía Traefik / Let's Encrypt).
2. **Cliente (`cliente/`):** Aplicación web en **Vite + React + TypeScript**, gestionada y construida con **`bun`**.
3. **Cola de pagos:** Tabla de pendientes en PostgreSQL (**`cola.mensajes`**) dentro de la base de datos de la API, accedida por `pagos/` mediante el rol restringido `pagos_cola` (patrón *Transactional Outbox*, sin llamadas HTTP entre servicios).
4. **Función de IA:** **`POST /reservas/interpretar`** (interpreta una frase en lenguaje natural para sugerir vehículo y fechas de reserva sin guardar nada automáticamente), usando una interfaz `Modelo` y dos adaptadores (**Google Gemini** y **Groq**) intercambiables mediante `PROVEEDOR_IA`.
5. **Servidor MCP:** Montado dentro de la misma API en **`/mcp`** con el SDK oficial `github.com/modelcontextprotocol/go-sdk v1.8.0` (transporte Streamable HTTP, `Stateless: true`, `DisableLocalhostProtection: true`), reutilizando las reglas de negocio y disparando avisos por WebSocket.

---

## 2. Diagnóstico del estado actual (`taller13`) y correcciones críticas

### Lo que ya existe
- API en Go (`chi`, `GORM`, `sqlc`, `coder/websocket`, `httprate`, `cors`, `jwt/v5`).
- 6 entidades (`Sucursal`, `Usuario`, `Cliente`, `Vehiculo`, `Reserva`, `Pago`) y máquina de estados (`pendiente`, `confirmada`, `en_curso`, `finalizada`, `cancelada`).
- Autenticación con JWT y roles (`cliente`, `agente`), WebSocket en `/ws`, `Dockerfile`, `compose.yaml`, `docs/openapi.yaml` (sin `(plan)`) y flujo básico de CI en `.github/workflows/pruebas.yml`.

### Hallazgos críticos a corregir antes del cierre
- [ ] **Dato prohibido (`Cedula`):** `internal/reservas/modelos.go` tiene `Cedula` en `Cliente`. El enunciado prohíbe pedir datos innecesarios (*«nunca la cédula»*). No solicitarla en registro ni formularios y retirar su obligatoriedad.
- [ ] **Revisión estática SQL (`fmt.Sprintf` + `db.Exec`):** `aplicarPermisosMinimos` en `main.go` arma SQL con `fmt.Sprintf` y llama `db.Exec(sql)`. El criterio **2.5 [R]** prohíbe concatenar SQL con `+` o `fmt.Sprintf` en `Raw`, `Exec`, `Query`, `QueryRow` o `Where`. Reemplazar por sentencias fijas sin `fmt.Sprintf` (y creación de roles vía script SQL).
- [ ] **Versión de `pgx/v5`:** `go.mod` tiene `v5.10.0` (indirect); actualizar a `@latest` para compatibilidad completa con `channel_binding=require`.
- [ ] **Configuración fija para local:** Desacoplar `origenFront`, `ClientIPFromRemoteAddr` y `PUERTO`/`PORT` mediante variables de entorno.

---

## 3. Fases de ejecución

### Fase 0 · Saneamiento, Despliegue Base (VPS + Dokploy) y Observabilidad
*Criterios cubiertos: base de 1.2, 2.5 y 3.4.*

- [ ] Unir `taller13` a `main` y crear la rama `despliegue`.
- [ ] Actualizar driver PostgreSQL: `go get github.com/jackc/pgx/v5@latest` y comprobar `go build ./... && go test ./...`.
- [ ] Actualizar `internal/config/config.go` y `main.go`:
  - [ ] Leer `PUERTO` con respaldo en `PORT` y valor por defecto `8080`.
  - [ ] Leer `ORIGENES_PERMITIDOS` (separados por comas, sin `*`, sin barra final) y pasarlo a CORS y a `transporte.NuevosAvisos`.
  - [ ] Leer `CABECERA_IP` (vacía en local; en VPS la cabecera confiable del proxy: `CF-Connecting-IP` si hay Cloudflare o cabecera del proxy de Traefik) con helper `ipDelCliente` para `httprate`.
  - [ ] Agregar ruta pública `GET /salud` que responda `200` (`ok`).
  - [ ] Inicializar `slog.SetDefault(slog.New(slog.NewJSONHandler(os.Stdout, nil)))` como primera línea de `main`, asegurando que nunca se registren `password`, `contrasena`, `token`, `authorization` ni `secreto`.
  - [ ] Corregir `aplicarPermisosMinimos` para no usar `fmt.Sprintf` en `db.Exec`.
  - [ ] Retirar la exigencia de `Cedula` en `Cliente` y formularios.
- [ ] Configurar PostgreSQL 16 en **Dokploy**:
  - [ ] Crear dos bases separadas: `rentcar` (API) y `pagos` (microservicio de pagos).
  - [ ] Crear roles de mínimo privilegio por SQL (`rentcar_api` y `pagos_cola`, sin `SUPERUSER` ni `CREATEROLE`).
  - [ ] Correr migración (`DATABASE_URL_MIGRACION=... go run . -migrar`).
  - [ ] Cambiar o retirar contraseñas débiles de semilla en producción (documentando los usuarios de prueba en `docs/hito3_hoja.md`).
- [ ] Desplegar la **API** en **Dokploy** (Docker, dominio HTTPS con Traefik/Let's Encrypt):
  - [ ] Variables de entorno: `DATABASE_URL` (con `rentcar_api`), `CLAVE_FIRMA` (nueva para producción), `ORIGENES_PERMITIDOS`, `CABECERA_IP`.
  - [ ] Comprobar desde afuera: `GET /salud` -> `200` por HTTPS, CORS (`docs/despliegue/cors.txt`) y ráfaga `429` variando `X-Forwarded-For` (`docs/despliegue/rafaga.txt`).
  - [ ] Redactar `docs/despliegue.md` (secciones D1–D3 explicando VPS + Dokploy).
  - [ ] Unir `despliegue` a `main` y configurar Dokploy en la rama `main`.

---

### Fase 1 · Registro Público, Embudo y Cliente Web (`cliente/`)
*Criterios cubiertos: 1.1, 1.2, 1.4.*

- [ ] **Backend para usuarios reales y embudo:**
  - [ ] Crear tabla `eventos_embudo` (`usuario`, `origen`, `llego_en`, `registro_en`, `pago_con_cupon_en`) con sus permisos `GRANT` para `rentcar_api`.
  - [ ] Implementar `POST /registro` (crea cuenta rol `cliente` y registro `Cliente` **sin cédula**, guarda `origen_ref` y `acepta_contacto` opcional: *«¿Podemos escribirte para una pregunta corta sobre tu experiencia?»*).
  - [ ] Verificar que todas las rutas de `docs/openapi.yaml` y la matriz rol×ruta existan y respondan correctamente.
- [ ] **Cliente web en `cliente/` (Vite + React + TypeScript con `bun`):**
  - [ ] Inicializar proyecto en `cliente/` usando `bun` (`bun install`, `bun run dev`, `bun run build`).
  - [ ] **Embudo y cupón:** detectar `?ref=<origen>` en la URL, guardarlo en `localStorage` y mostrar el cupón (`BIENVENIDA10`) en un elemento visible con atributo `data-cupon`.
  - [ ] **Open Graph:** incluir `og:title`, `og:description` y `og:image` (imagen pública accesible por HTTPS) en `cliente/index.html`.
  - [ ] **Analítica web de terceros:** integrar **Cloudflare Web Analytics** (o GA4 / Umami Cloud / Plausible) desde antes de publicar en redes sociales.
  - [ ] **Aviso de privacidad (`/privacidad`):** enlazado desde `/registro`, con los **6 títulos exactos**:
    1. `Qué datos pedimos`
    2. `Para qué los usamos`
    3. `Quién los ve`
    4. `Analítica`
    5. `Inteligencia artificial`
    6. `Contacto`
  - [ ] **Pantallas de ambos roles (`cliente` y `agente`):**
    - [ ] Cubrir cada ruta de la matriz rol×ruta en al menos una pantalla.
    - [ ] Implementar los **3 estados obligatorios** por pantalla: cargando, sin datos y error (en lenguaje humano, nunca error técnico), anotando los textos exactos para `docs/hito3_hoja.md`.
    - [ ] Verificar que no aparezca ninguna palabra prohibida (*prueba, test, asdf, qwerty, lorem, ipsum, xxx*) en el texto visible.
  - [ ] Crear `cliente/LEEME.md` con instrucciones de uso y URL pública.
- [ ] **Publicación en Dokploy:**
  - [ ] Crear `cliente/Dockerfile` (build con `bun` + servidor estático Nginx/Caddy para SPA) y desplegar en Dokploy con dominio HTTPS y variable `VITE_URL_API`.
  - [ ] Publicar `docs/api.html` en una dirección HTTPS pública.
  - [ ] Actualizar `ORIGENES_PERMITIDOS` en la API con la URL del cliente publicado.

---

### Fase 2 · Microservicio de Pagos y Resiliencia (Guía 1)
*Criterios cubiertos: 2.1, 2.2, 1.2, 3.3.*

- [ ] **Declaración previa (Paso 0.2):** completar la declaración en `docs/hito3_hoja.md` (plataforma del cliente + contrato de mensajes `cobro_pedido` y `cobro_resuelto`, cola `cola.mensajes`, clave de idempotencia `clave`).
- [ ] **Rama `pagos` — Parte A (API principal pide el cobro):**
  - [ ] Agregar estado `pagada` en `internal/reservas/modelos.go` y máquina de estados (prohibir pasar manualmente a `pagada` vía `PATCH`, devolviendo `422`).
  - [ ] Crear `internal/reservas/pago.go` (`SolicitudPago`, `PedidoCobro`, `CobroResuelto`, `RepositorioPagos`; montos en centavos `int`).
  - [ ] Crear `internal/reservas/pagar.go` y `pagar_test.go` (`Pagar`, `VerPago`, `ResolverPago`, clave de idempotencia con `crypto/rand.Text()`).
  - [ ] Crear `internal/almacen/pagos.go` con `PedirCobro` transaccional (`SolicitudPago` + `INSERT INTO cola.mensajes`) y `ResolverSolicitud`.
  - [ ] Crear `internal/cola/cola.go` (`Publicar` y `Escuchar` cada 2 s con `FOR UPDATE SKIP LOCKED`).
  - [ ] Crear `internal/transporte/pagos.go` y `pagos_test.go` (`POST /reservas/{id}/pago` -> `202`/`403`/`409`/`422`, `GET /reservas/{id}/pago` -> `200`, y `AtenderCobros`).
  - [ ] Conectar `servicio.CobrarCon(...)`, `RutasDePago(...)` y `go cola.Escuchar(...)` en `main.go`.
  - [ ] Agregar `SolicitudPago`, esquema `cola`, tabla `cola.mensajes` y permisos `GRANT` para `rentcar_api` y `pagos_cola` en migración.
  - [ ] Actualizar `eventos_embudo.pago_con_cupon_en` cuando se apruebe un pago con cupón.
- [ ] **Rama `pagos` — Parte B (Microservicio `pagos/`):**
  - [ ] Inicializar módulo independiente `pagos/go.mod` (`module pagos`, `pgx/v5@latest`), `pagos/Dockerfile` (multietapa distroless) y `pagos/.dockerignore`.
  - [ ] Copiar `cola.go` en `pagos/internal/cola/` (sin importar ningún paquete de la API).
  - [ ] Crear `pagos/db/esquema.sql` y `pagos/db/db.go` (`//go:embed`) con tablas `cobros` (`clave text PRIMARY KEY`) y `cupones` (`BIENVENIDA10` con 10% de descuento).
  - [ ] Crear `pagos/internal/cobros/cobros.go` y `pasarela.go` (tarjetas fijas: `4242 4242 4242 4242` aprueba; `4000 0000 0000 0002` rechaza).
  - [ ] Crear `pagos/internal/cobros/cobros_test.go` con `TestMismoPagoDosVecesSeCobraUnaVez`.
  - [ ] Crear `pagos/internal/almacen/almacen.go` (`ON CONFLICT (clave) DO NOTHING RETURNING clave`) y `almacen_test.go`.
  - [ ] Crear `pagos/main.go` (conexión `DATABASE_URL` + `COLA_URL`, creación de tablas, escucha de `cobro_pedido` y `GET /salud`).
- [ ] **Rama `pagos` — Parte C (Compose, CI, Cliente y Despliegue):**
  - [ ] Agregar servicio `pagos` y script `db/inicio/02_pagos.sh` en `compose.yaml`.
  - [ ] Agregar job de pruebas de `pagos/` (con PostgreSQL de servicio) en `.github/workflows/pruebas.yml`.
  - [ ] Integrar en `cliente/` el formulario **«Pago de prueba»** mostrando las dos tarjetas fijas, **el monto antes y después del cupón claramente visible en pantalla** (requerido en Paso 1 de la demo), estado «Pago pendiente» en texto, cupón prellenado desde `?ref=` y actualización en vivo por WebSocket (`pago_aprobado` / `pago_rechazado`).
  - [ ] Probar resiliencia (apagar `pagos`, pagar, encender `pagos`, verificar cobro automático en <1 min) y mensaje duplicado en `cola.mensajes`; guardar capturas en `docs/hito3/capturas/`.
  - [ ] Desplegar `pagos/` en **Dokploy** como servicio independiente (contexto `pagos`, dominio HTTPS propio, `DATABASE_URL` hacia base `pagos` y `COLA_URL` hacia base `rentcar` con usuario `pagos_cola`).
  - [ ] Unir `pagos` a `main`.

---

### Fase 3 · Reportes con GraphQL
*Criterio cubierto: 2.4.*

- [ ] Diseñar y escribir `docs/esquema.graphql` con al menos **2 consultas de reportes** de RentCar (por ejemplo, `reservasPorEstado` y `vehiculosMasReservados` / `ingresosPorSucursal`).
- [ ] Implementar endpoint `/graphql` en la API:
  - [ ] Rechazar peticiones sin token (`401` o `errors` sin datos) y con rol `cliente` (`403` o `errors` sin datos); permitir solo rol `agente`.
  - [ ] Configurar **límite de profundidad (`<= 8`) o complejidad** explícito en código.
  - [ ] Escribir pruebas automáticas cubriendo las 2 consultas, rechazo sin token, rechazo con rol incorrecto y rechazo por exceder el límite.
- [ ] Crear pantalla de **Reportes** en `cliente/` (visible para `agente`) que ejecute exactamente las 2 consultas documentadas en `docs/hito3_hoja.md`.

---

### Fase 4 · Integración de IA con Dos Proveedores (Guía 2)
*Criterio cubierto: 2.6.*

- [ ] Obtener claves gratuitas (sin tarjeta) en **Google AI Studio (Gemini)** y **Groq** (guardarlas solo en `.env` local y en Dokploy, nunca en el repositorio).
- [ ] **Rama `ia` — Negocio y Adaptadores:**
  - [ ] Crear `internal/asistente/asistente.go` con interfaz `Modelo`, timeout (`context.WithTimeout`), zona horaria fija `time.FixedZone("Ecuador", -5*60*60)`, instrucciones con fecha actual + catálogo de vehículos disponibles y validación estricta del JSON devuelto.
  - [ ] Crear `internal/asistente/asistente_test.go` (modelo falso, timeout, fallo del proveedor, respuestas inválidas).
  - [ ] Crear `internal/modelos/gemini.go`, `groq.go`, `elegir.go` (`PROVEEDOR_IA=gemini|groq`, `GEMINI_API_KEY`, `GROQ_API_KEY`, `GEMINI_MODELO`, `GROQ_MODELO`) y `modelos_test.go` con `httptest`.
  - [ ] Confirmar con `go list` que `internal/asistente` no importa `net/http` ni `internal/modelos`.
- [ ] **Rama `ia` — Transporte, Límite y Cliente:**
  - [ ] Actualizar `internal/config/config.go` (`TiempoIA = TiempoEspera - 1s`, `LimiteIA = 10` por hora).
  - [ ] Crear `internal/transporte/asistente.go` y `asistente_test.go`: ruta `POST /reservas/interpretar` tras `tokens.Autenticar` + `httprate` por usuario (`429` al pasar el límite), `503` amigable si el proveedor falla o tarda (>4 s) y registro `slog` sin claves.
  - [ ] Conectar en `main.go` y actualizar `.env.example` (sin valores reales).
  - [ ] Integrar el asistente en el formulario de reserva de `cliente/`.
  - [ ] Configurar `PROVEEDOR_IA`, `GEMINI_API_KEY` y `GROQ_API_KEY` en **Dokploy**, probar ambos proveedores y fallo controlado (`503`).
  - [ ] Unir `ia` a `main`.

---

### Fase 5 · Servidor MCP y Permisos en Negocio (Guía 3)
*Criterios cubiertos: 2.7, 1.2, 3.3.*

- [ ] **Rama `mcp` — Parte A (Bajar reglas de permiso al negocio):**
  - [ ] Crear `internal/reservas/quien.go` (`Quien{Nombre, Administra}`) y métodos `ListarPara`, `VerPara`, `CrearPor`, `CambiarEstadoPor` + `quien_test.go`.
  - [ ] Agregar `ListarDe(creadoPor, estado)` en `repositorio.go` y `internal/almacen/`.
  - [ ] Agregar `Administra() bool` en `internal/sesion/tokens.go` (`s.Rol == RolAgente`).
  - [ ] Actualizar `internal/reservas/manejadores.go` para delegar permisos en el servicio usando `quien(r)`.
- [ ] **Rama `mcp` — Parte B (Servidor MCP en `/mcp`):**
  - [ ] Instalar SDK oficial: `go get github.com/modelcontextprotocol/go-sdk@v1.8.0`.
  - [ ] Crear `internal/herramientas/herramientas.go` exponiendo herramientas: `mis_reservas`, `ver_reserva`, `crear_reserva`, `cancelar_mi_reserva` (el `cliente` puede cancelar su propia reserva y **dispara aviso por WebSocket al `agente`/dueño**, clave para el Paso 3 de la demo) y `cambiar_estado` (solo `agente`, para que la prueba `[A]` de `403` con `cliente` pase). Dejar fuera `borrar` y `pagar`.
  - [ ] Verificar que el aviso WebSocket de cambio de estado llegue tanto al dueño de la reserva como al `agente` conectado (en Paso 3 de la demo, Claude actúa como `cliente` cancelando su reserva y la ventana del `agente` debe mostrar el aviso sin recargar).
  - [ ] Verificar con `go list` que `internal/herramientas` **no importa** `gorm.io/gorm`, `database/sql` ni `internal/almacen/filas`.
  - [ ] Registrar cada llamada en `log/slog` (`herramienta`, `usuario`, `resultado`; nunca el token).
  - [ ] Crear `internal/herramientas/puerta.go` (`auth.RequireBearerToken`, wrapper `tokenEnLaDireccion` para `?token=`, `mcp.NewStreamableHTTPHandler` con `Stateless: true` y `DisableLocalhostProtection: true`).
  - [ ] Montar `r.Handle("/mcp", ...)` en `main.go` fuera del middleware `Autenticar`.
  - [ ] Crear `internal/herramientas/herramientas_test.go` usando el cliente MCP del SDK.
- [ ] **Rama `mcp` — Parte C (Verificación con Inspector y Claude):**
  - [ ] Unir `mcp` a `main` y desplegar en Dokploy.
  - [ ] Probar contra la URL publicada con `bunx @modelcontextprotocol/inspector` (Bearer y `?token=`).
  - [ ] Configurar conector personalizado en **Claude** (plan gratuito) con `https://<api-dominio>/mcp?token=<token>` («No sign-in») y verificar que cambiar estado desde lenguaje natural dispare el aviso por WebSocket en `cliente/`.
  - [ ] Guardar capturas de respaldo en `docs/hito3/capturas/`.

---

### Fase 6 · Pruebas con Usuarios Reales y Campaña en Red Social
*Criterios cubiertos: 1.3 y 1.4.*

- [ ] **Pruebas con usuarios (`docs/hito3/pruebas/`):**
  - [ ] Crear y subir `docs/hito3/pruebas/guion.md` (3–4 tareas en lenguaje del cliente) **antes** de la fecha de la primera prueba.
  - [ ] Ejecutar pruebas sobre el producto publicado con **5 personas reales** fuera del curso (`P1`–`P5`, con consentimiento, sin datos personales ni caras).
  - [ ] Aplicar el cuestionario **SUS** (10 preguntas del 1 al 5) y recalcular el puntaje exacto.
  - [ ] Resolver al menos **3 problemas** reales encontrados (commits posteriores a la fecha de cada prueba tocando archivos fuera de `docs/` + capturas del antes y después).
  - [ ] Completar las 3 tablas obligatorias del Anexo B (Resultados, SUS y Problemas, copiando literalmente el texto de «Dónde se trabó» en «Problema»).
- [ ] **Red social y embudo (`docs/hito3/red_social/`):**
  - [ ] Publicar video/post en TikTok, Instagram, Facebook o LinkedIn con el enlace `https://<cliente-dominio>/?ref=<red>`.
  - [ ] Guardar enlace, fecha de publicación, capturas de estadísticas de la red social, capturas de analítica web de terceros y resultado de la consulta SQL de `eventos_embudo`, verificando que los números cuadren entre las 3 fuentes.

---

### Fase 7 · Auditoría, CI/CD, Documentación y Cierre (Antes del Domingo 6 dic 23:59)
*Criterios cubiertos: 1.1, 2.5, 3.3, 3.4 y checklist de cierre.*

- [ ] **GitHub Actions (`.github/workflows/pruebas.yml`):**
  - [ ] Ejecutar `go test ./...` en la raíz y en `pagos/` (con servicio PostgreSQL).
  - [ ] Instalar y ejecutar `govulncheck ./...` en la raíz y en `pagos/` sin vulnerabilidades alcanzables.
- [ ] **Contratos y esquemas:**
  - [ ] Completar `docs/openapi.yaml` con todas las rutas nuevas (`/salud`, `/registro`, `/reservas/{id}/pago`, `/reservas/interpretar`, etc.), `example` válido en cada `POST`, sin `(plan)`, y validar con `redocly lint` (0 errores, 0 avisos).
  - [ ] Regenerar `docs/api.html` y verificar acceso público por HTTPS.
  - [ ] Consolidar `docs/hito3/esquema.sql` con tablas de API, `eventos_embudo`, `cola.mensajes`, tablas de `pagos` (`cobros`, `cupones`) y `CREATE ROLE` / `GRANT` de mínimo privilegio.
- [ ] **Documentación obligatoria:**
  - [ ] Completar `docs/decisiones.md`, sección **«Hito 3»**, con las **8 preguntas** obligatorias (cada una con *«Qué elegimos»*, *«Qué descartamos»* y *«Por qué»*; en la 6: *«Qué cambiamos»* y *«Por qué»*):
    1. Broker o tabla de pendientes para la cola.
    2. Cómo evitan cobrar dos veces.
    3. WebSocket frente a SSE y sondeo.
    4. Por qué los reportes van por GraphQL y el resto por REST.
    5. La plataforma del cliente.
    6. Qué cambiaron por las pruebas con usuarios que no habrían visto solos.
    7. Los dos proveedores de IA y cómo se cambia de uno a otro.
    8. Qué herramientas expone el servidor MCP y cuáles dejaron fuera, y por qué.
  - [ ] Completar las **10 partes** de `docs/hito3_hoja.md` (URLs, usuarios de ejemplo por rol + 2do cliente, peticiones de prueba, tabla de pantallas y textos exactos, matriz rol×ruta, mensajes de pagos, avisos WebSocket, consultas GraphQL + consulta que supera límite, IA + MCP, tabla del embudo, recuadro de cumplimiento).
  - [ ] Verificar que `docs/hito3/capturas/` tenga respaldo de cada demostración en vivo.
- [ ] **Auditoría final pre-cierre:**
  - [ ] Correr `gitleaks` sobre el repositorio (0 secretos).
  - [ ] Verificar `docker compose down -v && docker compose up --build` levantando BD, migrador, API y `pagos`.
  - [ ] Verificar que ambos integrantes tengan commits, que la IA esté declarada en los commits y que lo desplegado en Dokploy corresponda al último commit en `main` antes del **domingo 6 de diciembre a las 23:59**.

---

### Fase 8 · Cambio Anunciado (Domingo 6 – Lunes 7) y Defensa (Semana 15)
*Criterios cubiertos: 3.1, 3.2 y defensa oral.*

- [ ] **Cambio anunciado (Domingo 6, 08:00 -> Lunes 7, 23:59):**
  - [ ] No volver a tocar `main` después del cierre del domingo.
  - [ ] Crear la rama `cambio-del-cliente`.
  - [ ] **Primer commit exclusivo:** crear `docs/hito3/prediccion.md` listando exactamente los archivos a tocar y por qué, hacer commit y push.
  - [ ] Implementar el cambio agregando código (borrando menos de la mitad de lo agregado), **sin tocar `pagos/`** ni modificar `_test.go` existentes.
  - [ ] Actualizar `docs/openapi.yaml` y agregar una prueba `TestCriterio<número>` por cada criterio marcado «con prueba».
  - [ ] Abrir Pull Request llamado **«Cambio del cliente»** hacia `main`, confirmar CI en verde y completar la parte 9 de `docs/hito3_hoja.md`.
- [ ] **Demostración (Grupo S · Jueves 10 de diciembre, 09:28 — llegar 09:18) y Defensa:**
  - *Duración estricta:* **9 minutos y 30 segundos** (11 min total con entrada/salida). Si no están listos al ser llamados, el tiempo se descuenta.
  - [ ] **Preparar las 10 cosas encendidas antes de entrar:**
    1. Terminal en el repo en `main`.
    2. Cliente publicado abierto 2 veces (sesión `cliente` y sesión `agente` en ventana privada/otro navegador).
    3. Panel de Dokploy (o terminal `docker compose`) listo para detener/encender `pagos`.
    4. Claude (`claude.ai` gratis) con conector MCP recién autenticado con token del rol `cliente` (`.../mcp?token=<token>`, «No sign-in»).
    5. Rama `cambio-del-cliente` corriendo en local con `docker compose` y **clave de IA inválida**.
    6. Bruno con peticiones de Pasos 4 y 5 + vista de avisos WebSocket local.
    7. Un pago DeUna ya vencido preparado en la base local (para Paso 5).
    8. Pull Request «Cambio del cliente» abierto en GitHub.
    9. Editor abierto con el proyecto (para Pasos 6 y 7).
    10. Carpeta `docs/hito3/capturas/` abierta con capturas de respaldo de cada paso (subidas antes del cierre).
  - [ ] **Ensayar los 7 pasos exactos en <= 9:00 min:**
    - **Paso 0 (0:00–0:20):** `git status` y `git log -1`. Sorteo: uno hace pasos 1–4, otro pasos 5–6.
    - **Paso 1 (0:20–1:20) · Pagar:** Rol `cliente`, elegir reserva sin pagar, aplicar cupón (**mostrar monto antes y después**), pagar con tarjeta aprobada, mostrar estado `pagada`.
    - **Paso 2 (1:20–2:20) · Pagos caído:** Detener `pagos`, pagar otra reserva (mostrar `pendiente`), abrir otra pantalla (API viva), encender `pagos` y **no tocar nada más**.
    - **Paso 3 (2:20–3:20) · Claude y el aviso:** Claude (lado a lado con ventana `agente` sin recargar) pide cancelar reserva en lenguaje natural -> llega aviso WebSocket al `agente` -> luego abrir en ventana `cliente` la reserva del Paso 2 para mostrar que ya se aprobó sola.
    - **Paso 4 (3:20–4:20) · IA fallando:** En copia local (clave inválida), llamar IA (cliente o Bruno) y mostrar respuesta amigable (`503`) y tiempo (<15 s).
    - **Paso 5 (4:20–6:20) · Cambio anunciado:** Mostrar PR; en copia local demostrar criterios (1) pago DeUna, (3) confirmación por `agente` con comprobante + aviso WS, (6) re-pago de registro con DeUna vencido, (7) reporte GraphQL mostrando medio de pago.
    - **Paso 6 (6:20–7:20) · Cambio sorpresa:** Sorteo A, B o C en el editor (abrir archivo, señalar línea, decir si agrega o modifica).
    - **Paso 7 (7:20–9:30) · Defensa:** 1 pregunta sorteada por integrante (60 s sin ayuda):
      1. Dónde la API deja el mensaje de cobro en la cola (`PedirCobro`).
      2. Dónde `pagos` revisa la clave de idempotencia (`Procesar` / `Registrar`).
      3. Dónde se decide quién recibe cada aviso WebSocket.
      4. El resolvedor de un reporte GraphQL y dónde revisa el rol.
      5. Dónde se configura el límite de profundidad/complejidad de GraphQL.
      6. Configuración de CORS y límite de tasa `429`.
      7. El commit y diff del problema de pruebas con usuarios cuya raíz estaba en la API.
      8. Dónde la herramienta MCP pasa el token/identidad (`Quien`) a la capa de negocio.
      9. La interfaz `Modelo` y dónde se elige el adaptador con `PROVEEDOR_IA`.
