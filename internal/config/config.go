// Package config lee los valores que cambian de máquina en máquina.
// El código no sabe cuánto valen: solo sabe cómo se llaman.
package config

import (
	"fmt"
	"os"
	"strconv"
	"strings"
	"time"

	"github.com/joho/godotenv"
)

// Config es todo lo que el servidor necesita saber del entorno donde corre.
type Config struct {
	DatabaseURL  string        // secreto: lleva la contraseña
	Puerto       string        // configuración: cambia por máquina (PUERTO o PORT)
	Origenes     []string      // configuración: orígenes permitidos por CORS y WebSocket
	CabeceraIP   string        // configuración: cabecera confiable de IP detrás de proxy
	TiempoEspera time.Duration // configuración: cuánto se espera antes de cortar
	TiempoIA     time.Duration // configuración: tiempo límite para el modelo de IA
	LimiteIA     int           // configuración: llamadas de IA por hora y usuario (1..20)
	ClaveFirma   string        // secreto: firma los tokens JWT (mínimo 32 letras/números)
}

// Cargar lee .env si existe, después las variables del sistema.
// Se detiene con un error claro si falta un valor sin valor por defecto.
func Cargar() (Config, error) {
	// Si no hay .env no es un error: en el servidor real las variables
	// ya vienen puestas por el sistema.
	_ = godotenv.Load()

	var c Config

	c.DatabaseURL = os.Getenv("DATABASE_URL")
	if c.DatabaseURL == "" {
		return c, fmt.Errorf("falta DATABASE_URL " +
			"(copie .env.example a .env y complete la contraseña)")
	}

	c.ClaveFirma = os.Getenv("CLAVE_FIRMA")
	if c.ClaveFirma == "" {
		return c, fmt.Errorf("falta CLAVE_FIRMA " +
			"(copie .env.example a .env y defina una clave de al menos 32 caracteres)")
	}

	c.Puerto = os.Getenv("PUERTO")
	if c.Puerto == "" {
		c.Puerto = os.Getenv("PORT")
	}
	if c.Puerto == "" {
		c.Puerto = "8080" // valor por defecto: no es un secreto y casi nunca cambia
	}

	origenes := os.Getenv("ORIGENES_PERMITIDOS")
	if origenes == "" {
		origenes = "http://localhost:5173"
	}
	for _, o := range strings.Split(origenes, ",") {
		if o = strings.TrimSpace(o); o != "" {
			c.Origenes = append(c.Origenes, o)
		}
	}

	// En máquina local va vacía (IP desde RemoteAddr). Detrás de proxy
	// confiable (Cloudflare/Traefik), se configura la cabecera correspondiente.
	c.CabeceraIP = strings.TrimSpace(os.Getenv("CABECERA_IP"))

	segundos := os.Getenv("TIEMPO_ESPERA_SEGUNDOS")
	if segundos == "" {
		segundos = "5"
	}
	n, err := strconv.Atoi(segundos)
	if err != nil || n <= 0 {
		return c, fmt.Errorf("TIEMPO_ESPERA_SEGUNDOS debe ser un entero "+
			"mayor que cero, llegó %q", segundos)
	}
	c.TiempoEspera = time.Duration(n) * time.Second

	if n > 1 {
		c.TiempoIA = time.Duration(n-1) * time.Second
	} else {
		c.TiempoIA = time.Second
	}

	limiteIA := os.Getenv("LIMITE_IA_POR_HORA")
	if limiteIA == "" {
		limiteIA = "10"
	}
	lim, err := strconv.Atoi(limiteIA)
	if err != nil || lim < 1 || lim > 20 {
		return c, fmt.Errorf("LIMITE_IA_POR_HORA debe ser un entero entre 1 y 20, llegó %q", limiteIA)
	}
	c.LimiteIA = lim

	return c, nil
}
