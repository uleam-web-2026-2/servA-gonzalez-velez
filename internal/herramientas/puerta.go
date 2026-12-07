package herramientas

import (
	"context"
	"net/http"
	"strconv"
	"time"

	"github.com/modelcontextprotocol/go-sdk/auth"
	"github.com/modelcontextprotocol/go-sdk/mcp"

	"github.com/uleam-web-2026-2/servA-gonzalez-reina/internal/sesion"
)

// Manejador arma el endpoint /mcp en modo Streamable HTTP sin estado,
// aceptando el token en Authorization: Bearer o en ?token=... para conectores de Claude.
func Manejador(srv *mcp.Server, tokens *sesion.Tokens) http.Handler {
	transporte := mcp.NewStreamableHTTPHandler(
		func(*http.Request) *mcp.Server { return srv },
		&mcp.StreamableHTTPOptions{
			Stateless:                  true,
			DisableLocalhostProtection: true,
		},
	)

	verificador := func(_ context.Context, raw string, _ *http.Request) (*auth.TokenInfo, error) {
		s, err := tokens.Leer(raw)
		if err != nil {
			return nil, auth.ErrInvalidToken
		}
		return &auth.TokenInfo{
			UserID:     strconv.Itoa(int(s.UsuarioID)),
			Expiration: time.Now().Add(sesion.Duracion),
			Extra:      map[string]any{"sesion": s},
		}, nil
	}

	protegido := auth.RequireBearerToken(verificador, nil)(transporte)
	return tokenEnLaDireccion(protegido)
}

// tokenEnLaDireccion copia ?token=<jwt> a Authorization: Bearer si la cabecera no vino.
func tokenEnLaDireccion(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Header.Get("Authorization") == "" {
			if tk := r.URL.Query().Get("token"); tk != "" {
				r = r.Clone(r.Context())
				r.Header.Set("Authorization", "Bearer "+tk)
			}
		}
		next.ServeHTTP(w, r)
	})
}
