package main

import (
	"context"
	_ "embed"
	"flag"
	"log"
	"log/slog"
	"net/http"
	"os"
	"time"

	"github.com/go-chi/chi/v5"
	chimiddleware "github.com/go-chi/chi/v5/middleware"
	"github.com/go-chi/cors"
	"github.com/go-chi/httprate"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"

	"github.com/uleam-web-2026-2/servA-gonzalez-reina/internal/almacen"
	"github.com/uleam-web-2026-2/servA-gonzalez-reina/internal/asistente"
	"github.com/uleam-web-2026-2/servA-gonzalez-reina/internal/cola"
	"github.com/uleam-web-2026-2/servA-gonzalez-reina/internal/config"
	"github.com/uleam-web-2026-2/servA-gonzalez-reina/internal/herramientas"
	"github.com/uleam-web-2026-2/servA-gonzalez-reina/internal/middleware"
	"github.com/uleam-web-2026-2/servA-gonzalez-reina/internal/modelos"
	"github.com/uleam-web-2026-2/servA-gonzalez-reina/internal/reportes"
	"github.com/uleam-web-2026-2/servA-gonzalez-reina/internal/reservas"
	"github.com/uleam-web-2026-2/servA-gonzalez-reina/internal/respuesta"
	"github.com/uleam-web-2026-2/servA-gonzalez-reina/internal/sesion"
	"github.com/uleam-web-2026-2/servA-gonzalez-reina/internal/transporte"
)

//go:embed docs/api.html
var contratoHTML []byte

func main() {
	slog.SetDefault(slog.New(slog.NewJSONHandler(os.Stdout, nil)))

	reset := flag.Bool("reset", false, "borra las tablas y arranca con la base vacía (requiere usuario migrador)")
	migrar := flag.Bool("migrar", false, "ejecuta migraciones, siembra y permisos mínimos con DATABASE_URL_MIGRACION y termina")
	flag.Parse()

	cfg, err := config.Cargar()
	if err != nil {
		log.Fatal("configuración: ", err)
	}

	if *migrar || *reset {
		ejecutarMigracion(cfg.DatabaseURL, *reset)
		if *migrar {
			return
		}
	}

	db, err := gorm.Open(postgres.Open(cfg.DatabaseURL), &gorm.Config{})
	if err != nil {
		log.Fatal("no se pudo conectar: ", err)
	}

	r := chi.NewRouter()
	// CORS arriba de todo: responde las peticiones previas (OPTIONS).
	// Mínimo privilegio: solo los orígenes configurados en ORIGENES_PERMITIDOS, nunca "*".
	r.Use(cors.Handler(cors.Options{
		AllowedOrigins: cfg.Origenes,
		AllowedMethods: []string{"GET", "POST", "PUT", "PATCH", "DELETE"},
		AllowedHeaders: []string{"Authorization", "Content-Type"},
		MaxAge:         300,
	}))
	r.Use(ipDelCliente(cfg.CabeceraIP))
	r.Use(middleware.Registro)
	r.Use(middleware.Recuperacion)

	r.NotFound(func(w http.ResponseWriter, _ *http.Request) {
		respuesta.Error(w, http.StatusNotFound, "ruta_inexistente", "la ruta no existe")
	})
	r.MethodNotAllowed(func(w http.ResponseWriter, _ *http.Request) {
		respuesta.Error(w, http.StatusMethodNotAllowed, "metodo_no_permitido",
			"el método no está permitido en esta ruta")
	})

	// Salud y contrato publicado
	r.Get("/salud", func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write([]byte("ok"))
	})
	r.Get("/docs", func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write(contratoHTML)
	})

	tokens := sesion.NuevosTokens(cfg.ClaveFirma)
	cuentas := &sesion.Manejador{DB: db, Tokens: tokens}
	// Públicas con límite por IP: 5 intentos por minuto en login (el 6to responde 429).
	r.With(httprate.LimitBy(5, time.Minute, porIP)).Post("/login", cuentas.Login)
	r.With(httprate.LimitBy(10, time.Minute, porIP)).Post("/registro", cuentas.Registro)

	conexion, err := db.DB()
	if err != nil {
		log.Fatal("no se pudo obtener la conexión SQL: ", err)
	}
	repo := almacen.NuevoReservasSqlc(almacen.NuevoReservas(db), conexion)
	servicio := reservas.NuevoServicio(repo)
	almacenPagos := &almacen.Pagos{DB: db}
	servicio.CobrarCon(almacenPagos)
	servicio.RegistrarPagoConCuponEn(func(usuario string) {
		sesion.MarcarPagoConCupon(db, usuario)
	})

	avisos := transporte.NuevosAvisos(tokens, cfg.Origenes...)
	servicio.AvisarCon(avisos)

	(&reservas.Manejador{Repo: repo, Servicio: servicio}).Rutas(r, tokens)
	(&transporte.Pagos{Servicio: servicio}).Rutas(r, tokens)
	r.Get("/ws", avisos.Conectar)

	// Consumidor de respuestas del microservicio de pagos desde cola.mensajes
	go cola.Escuchar(context.Background(), conexion, reservas.TemaCobroResuelto, 2*time.Second,
		transporte.AtenderCobros(servicio))

	// Reportes con GraphQL (/graphql, solo agente, con límite de profundidad)
	gql, err := reportes.NuevoManejador(repo)
	if err != nil {
		log.Fatal("graphql: ", err)
	}
	gql.ConPagos(almacenPagos)
	gql.Rutas(r, tokens)

	// Función de negocio asistida por IA (Gemini / Groq según PROVEEDOR_IA)
	modeloIA, err := modelos.Elegir(os.Getenv)
	if err != nil {
		log.Fatal("configuración IA: ", err)
	}
	ayudante := asistente.Nuevo(modeloIA, servicio.ListarVehiculos, cfg.TiempoIA)
	(&transporte.Asistente{Asistente: ayudante, Limite: cfg.LimiteIA}).Rutas(r, tokens)

	// Servidor MCP (/mcp): Streamable HTTP con los mismos permisos del usuario
	r.Handle("/mcp", herramientas.Manejador(herramientas.Nuevo(servicio), tokens))

	servidor := &http.Server{
		Addr:         ":" + cfg.Puerto,
		Handler:      r,
		ReadTimeout:  cfg.TiempoEspera,
		WriteTimeout: cfg.TiempoEspera,
	}
	slog.Info("servidor iniciado", "puerto", cfg.Puerto)
	log.Fatal(servidor.ListenAndServe())
}

// ipDelCliente elige de dónde sale la IP: en local desde RemoteAddr;
// detrás de un proxy confiable (Cloudflare/Traefik), desde la cabecera configurada.
func ipDelCliente(cabecera string) func(http.Handler) http.Handler {
	if cabecera == "" {
		return chimiddleware.ClientIPFromRemoteAddr
	}
	return chimiddleware.ClientIPFromHeader(cabecera)
}

func porIP(r *http.Request) (string, error) {
	ip := chimiddleware.GetClientIP(r.Context())
	return httprate.CanonicalizeIP(ip), nil
}

func ejecutarMigracion(fallbackURL string, reset bool) {
	dsnMigracion := os.Getenv("DATABASE_URL_MIGRACION")
	if dsnMigracion == "" {
		dsnMigracion = fallbackURL
	}
	dbMig, err := gorm.Open(postgres.Open(dsnMigracion), &gorm.Config{})
	if err != nil {
		log.Fatal("no se pudo conectar para migrar: ", err)
	}

	if reset {
		_ = dbMig.Migrator().DropTable(
			&sesion.EventoEmbudo{},
			&sesion.Usuario{},
			&reservas.SolicitudPago{},
			&reservas.Pago{},
			&reservas.Reserva{},
			&reservas.Vehiculo{},
			&reservas.Cliente{},
			&reservas.Usuario{},
			&reservas.Sucursal{},
		)
	}

	if err := dbMig.AutoMigrate(
		&reservas.Sucursal{},
		&reservas.Usuario{},
		&reservas.Cliente{},
		&reservas.Vehiculo{},
		&reservas.Reserva{},
		&reservas.Pago{},
		&reservas.SolicitudPago{},
		&sesion.Usuario{},
		&sesion.EventoEmbudo{},
	); err != nil {
		log.Fatal("no se pudo migrar: ", err)
	}

	// Esquema y tabla de la cola de pagos (sin concatenación ni fmt.Sprintf).
	sentenciasCola := []string{
		"CREATE SCHEMA IF NOT EXISTS cola",
		`CREATE TABLE IF NOT EXISTS cola.mensajes (
			id           bigserial PRIMARY KEY,
			tema         text        NOT NULL,
			cuerpo       jsonb       NOT NULL,
			creado_en    timestamptz NOT NULL DEFAULT now(),
			procesado_en timestamptz
		)`,
		"CREATE INDEX IF NOT EXISTS cola_mensajes_pendientes_idx ON cola.mensajes (tema, id) WHERE procesado_en IS NULL",
	}
	for _, s := range sentenciasCola {
		if err := dbMig.Exec(s).Error; err != nil {
			log.Fatal("no se pudo preparar la cola: ", err)
		}
	}

	almacen.Sembrar(dbMig)
	if err := sesion.Sembrar(dbMig); err != nil {
		log.Fatal("no se pudieron sembrar los usuarios: ", err)
	}

	// Permisos de mínimo privilegio (sentencias constantes sin fmt.Sprintf).
	permisos := []string{
		"REVOKE ALL ON ALL TABLES IN SCHEMA public FROM rentcar_api",
		"REVOKE ALL ON ALL SEQUENCES IN SCHEMA public FROM rentcar_api",
		"GRANT USAGE ON SCHEMA public TO rentcar_api",
		"GRANT SELECT ON TABLE sucursals, usuarios, vehiculos, pagos TO rentcar_api",
		"GRANT SELECT, INSERT, UPDATE, DELETE ON TABLE reservas, solicitudes_pago, cuentas, clientes, eventos_embudo TO rentcar_api",
		"GRANT USAGE, SELECT ON ALL SEQUENCES IN SCHEMA public TO rentcar_api",
		"GRANT USAGE ON SCHEMA cola TO rentcar_api, pagos_cola",
		"GRANT SELECT, INSERT, UPDATE ON TABLE cola.mensajes TO rentcar_api, pagos_cola",
		"GRANT USAGE, SELECT ON SEQUENCE cola.mensajes_id_seq TO rentcar_api, pagos_cola",
	}
	for _, s := range permisos {
		if err := dbMig.Exec(s).Error; err != nil {
			slog.Warn("permiso omitido (verifique que los roles rentcar_api y pagos_cola existan)", "error", err.Error())
		}
	}

	slog.Info("migración, siembra, cola y permisos mínimos completados")
}
