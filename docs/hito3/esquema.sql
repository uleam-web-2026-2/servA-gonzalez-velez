-- ============================================================================
-- Hito 3 · Esquema consolidado de RentCar (servA-gonzalez-reina)
-- Incluye:
--   1. Tablas de la API principal (base: rentcar, esquema: public)
--   2. Tabla de eventos del embudo de red social (eventos_embudo)
--   3. Esquema y tabla de cola de mensajes (cola.mensajes)
--   4. Tablas del microservicio de pagos (base: pagos)
--   5. Roles de mínimo privilegio y permisos GRANT
-- ============================================================================

-- ----------------------------------------------------------------------------
-- 1. Tablas de la API principal (base: rentcar)
-- ----------------------------------------------------------------------------
CREATE TABLE IF NOT EXISTS sucursals (
    id        bigserial PRIMARY KEY,
    nombre    text    NOT NULL,
    ciudad    text    NOT NULL,
    direccion text    NOT NULL,
    activa    boolean NOT NULL DEFAULT true
);

CREATE TABLE IF NOT EXISTS usuarios (
    id          bigserial PRIMARY KEY,
    sucursal_id bigint NOT NULL REFERENCES sucursals(id),
    nombre      text   NOT NULL,
    correo      text   NOT NULL,
    rol         text   NOT NULL
);

CREATE TABLE IF NOT EXISTS clientes (
    id       bigserial PRIMARY KEY,
    nombre   text NOT NULL,
    correo   text NOT NULL,
    telefono text DEFAULT '',
    cedula   text DEFAULT ''
);

CREATE TABLE IF NOT EXISTS vehiculos (
    id           bigserial PRIMARY KEY,
    sucursal_id  bigint           NOT NULL REFERENCES sucursals(id),
    marca        text             NOT NULL,
    modelo       text             NOT NULL,
    tipo         text             NOT NULL CHECK (tipo IN ('auto', 'camioneta')),
    precio_dia   double precision NOT NULL,
    estado_flota text             NOT NULL DEFAULT 'disponible'
);

CREATE TABLE IF NOT EXISTS reservas (
    id           bigserial PRIMARY KEY,
    cliente_id   bigint           NOT NULL REFERENCES clientes(id),
    vehiculo_id  bigint           NOT NULL REFERENCES vehiculos(id),
    fecha_inicio text             NOT NULL,
    fecha_fin    text             NOT NULL,
    total        double precision NOT NULL,
    estado       text             NOT NULL CHECK (estado IN ('pendiente', 'confirmada', 'pagada', 'en_curso', 'finalizada', 'cancelada')),
    creado_por   text             NOT NULL DEFAULT ''
);

CREATE TABLE IF NOT EXISTS pagos (
    id          bigserial PRIMARY KEY,
    reserva_id  bigint           NOT NULL REFERENCES reservas(id),
    monto       double precision NOT NULL,
    metodo      text             NOT NULL,
    estado_pago text             NOT NULL,
    referencia  text             DEFAULT '',
    creado      timestamptz      NOT NULL DEFAULT now()
);

CREATE TABLE IF NOT EXISTS solicitudes_pago (
    id            bigserial PRIMARY KEY,
    reserva_id    bigint      NOT NULL REFERENCES reservas(id),
    clave         text        NOT NULL UNIQUE, -- clave de idempotencia generada por la API
    monto         int         NOT NULL,        -- centavos antes del cupón
    cupon         text        NOT NULL DEFAULT '',
    estado        text        NOT NULL CHECK (estado IN ('pendiente', 'aprobado', 'rechazado')),
    monto_cobrado int         NOT NULL DEFAULT 0,
    motivo        text        NOT NULL DEFAULT '',
    creada_en     timestamptz NOT NULL DEFAULT now()
);

CREATE TABLE IF NOT EXISTS cuentas (
    id              bigserial PRIMARY KEY,
    nombre          text    NOT NULL UNIQUE,
    correo          text    NOT NULL DEFAULT '',
    rol             text    NOT NULL,
    origen_ref      text    NOT NULL DEFAULT '',
    acepta_contacto boolean NOT NULL DEFAULT false,
    clave_hash      text    NOT NULL
);

-- ----------------------------------------------------------------------------
-- 2. Tabla de eventos del embudo de red social (base: rentcar)
-- ----------------------------------------------------------------------------
CREATE TABLE IF NOT EXISTS eventos_embudo (
    id                bigserial PRIMARY KEY,
    usuario           text        NOT NULL UNIQUE,
    origen            text        NOT NULL DEFAULT 'directo',
    llego_en          timestamptz NOT NULL,
    registro_en       timestamptz NOT NULL,
    pago_con_cupon_en timestamptz
);

-- ----------------------------------------------------------------------------
-- 3. Cola de mensajes entre la API y el microservicio de pagos (base: rentcar)
-- ----------------------------------------------------------------------------
CREATE SCHEMA IF NOT EXISTS cola;

CREATE TABLE IF NOT EXISTS cola.mensajes (
    id           bigserial PRIMARY KEY,
    tema         text        NOT NULL,
    cuerpo       jsonb       NOT NULL,
    creado_en    timestamptz NOT NULL DEFAULT now(),
    procesado_en timestamptz
);

CREATE INDEX IF NOT EXISTS cola_mensajes_pendientes_idx
    ON cola.mensajes (tema, id)
    WHERE procesado_en IS NULL;

-- ----------------------------------------------------------------------------
-- 4. Tablas del microservicio de pagos (base independiente: pagos)
--    La API principal NUNCA lee ni escribe estas tablas.
-- ----------------------------------------------------------------------------
CREATE TABLE IF NOT EXISTS cobros (
    clave         text PRIMARY KEY, -- clave de idempotencia: garantiza un solo cobro
    reserva_id    bigint      NOT NULL,
    monto         int         NOT NULL CHECK (monto > 0),
    cupon         text        NOT NULL DEFAULT '',
    monto_cobrado int         NOT NULL,
    tarjeta_final text        NOT NULL, -- solo los últimos 4 dígitos
    estado        text        NOT NULL CHECK (estado IN ('procesando', 'aprobado', 'rechazado')),
    motivo        text        NOT NULL DEFAULT '',
    creado_en     timestamptz NOT NULL DEFAULT now()
);

CREATE TABLE IF NOT EXISTS cupones (
    codigo    text PRIMARY KEY,
    descuento int     NOT NULL CHECK (descuento BETWEEN 1 AND 100),
    activo    boolean NOT NULL DEFAULT true
);

INSERT INTO cupones (codigo, descuento, activo)
VALUES ('BIENVENIDA10', 10, true)
ON CONFLICT (codigo) DO NOTHING;

-- ----------------------------------------------------------------------------
-- 5. Roles de mínimo privilegio (sin SUPERUSER ni CREATEROLE) y GRANT
-- ----------------------------------------------------------------------------
-- Ejecutar como dueño de la base (reemplazar <clave_api> y <clave_cola> por secretos reales):
CREATE ROLE rentcar_api WITH LOGIN PASSWORD '<clave_api>' NOSUPERUSER NOCREATEDB NOCREATEROLE NOINHERIT;
CREATE ROLE pagos_cola  WITH LOGIN PASSWORD '<clave_cola>' NOSUPERUSER NOCREATEDB NOCREATEROLE NOINHERIT;

REVOKE ALL ON ALL TABLES IN SCHEMA public FROM rentcar_api;
REVOKE ALL ON ALL SEQUENCES IN SCHEMA public FROM rentcar_api;
GRANT USAGE ON SCHEMA public TO rentcar_api;
GRANT SELECT ON TABLE sucursals, usuarios, vehiculos, pagos TO rentcar_api;
GRANT SELECT, INSERT, UPDATE, DELETE ON TABLE reservas, solicitudes_pago, cuentas, clientes, eventos_embudo TO rentcar_api;
GRANT USAGE, SELECT ON ALL SEQUENCES IN SCHEMA public TO rentcar_api;

GRANT USAGE ON SCHEMA cola TO rentcar_api, pagos_cola;
GRANT SELECT, INSERT, UPDATE ON TABLE cola.mensajes TO rentcar_api, pagos_cola;
GRANT USAGE, SELECT ON SEQUENCE cola.mensajes_id_seq TO rentcar_api, pagos_cola;
