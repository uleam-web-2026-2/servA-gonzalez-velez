package sesion

import (
	"encoding/json"
	"log/slog"
	"net/http"
	"strings"
	"time"

	"golang.org/x/crypto/bcrypt"
	"gorm.io/gorm"
)

// EventoEmbudo registra el recorrido de un usuario llegado desde una red social:
// origen (?ref=), cuándo llegó, cuándo se registró y cuándo completó el pago con cupón.
type EventoEmbudo struct {
	ID             uint       `gorm:"primaryKey" json:"id"`
	Usuario        string     `gorm:"not null;uniqueIndex" json:"usuario"`
	Origen         string     `gorm:"not null;default:'directo'" json:"origen"`
	LlegoEn        time.Time  `gorm:"not null" json:"llego_en"`
	RegistroEn     time.Time  `gorm:"not null" json:"registro_en"`
	PagoConCuponEn *time.Time `json:"pago_con_cupon_en"`
}

func (EventoEmbudo) TableName() string { return "eventos_embudo" }

// Registro: POST /registro — crea una cuenta de cliente (sin pedir cédula),
// guarda el origen de red social (?ref=) y el consentimiento opcional de contacto.
func (m *Manejador) Registro(w http.ResponseWriter, r *http.Request) {
	var pedido struct {
		Usuario        string `json:"usuario"`
		Correo         string `json:"correo"`
		Clave          string `json:"clave"`
		Origen         string `json:"origen"`
		LlegoEn        string `json:"llego_en"`
		AceptaContacto bool   `json:"acepta_contacto"`
	}
	if err := json.NewDecoder(r.Body).Decode(&pedido); err != nil {
		responder(w, http.StatusBadRequest, "el cuerpo no es JSON válido")
		return
	}
	pedido.Usuario = strings.TrimSpace(pedido.Usuario)
	pedido.Correo = strings.TrimSpace(pedido.Correo)
	pedido.Origen = strings.TrimSpace(pedido.Origen)
	if len(pedido.Usuario) < 3 || len(pedido.Clave) < 6 {
		responder(w, http.StatusUnprocessableEntity,
			"el usuario debe tener al menos 3 caracteres y la clave al menos 6")
		return
	}
	if pedido.Origen == "" {
		pedido.Origen = "directo"
	}

	var existente Usuario
	if err := m.DB.Where("nombre = ?", pedido.Usuario).Limit(1).Find(&existente).Error; err != nil {
		responder(w, http.StatusInternalServerError, "no se pudo verificar el usuario")
		return
	}
	if existente.ID != 0 {
		responder(w, http.StatusConflict, "ese nombre de usuario ya está registrado")
		return
	}

	hash, err := bcrypt.GenerateFromPassword([]byte(pedido.Clave), bcrypt.DefaultCost)
	if err != nil {
		responder(w, http.StatusInternalServerError, "no se pudo procesar la contraseña")
		return
	}

	ahora := time.Now().UTC()
	llegoEn := ahora
	if pedido.LlegoEn != "" {
		if parsed, err := time.Parse(time.RFC3339, pedido.LlegoEn); err == nil {
			llegoEn = parsed.UTC()
		}
	}

	u := Usuario{
		Nombre:         pedido.Usuario,
		Correo:         pedido.Correo,
		Rol:            RolCliente,
		OrigenRef:      pedido.Origen,
		AceptaContacto: pedido.AceptaContacto,
		ClaveHash:      string(hash),
	}

	if err := m.DB.Transaction(func(tx *gorm.DB) error {
		if err := tx.Create(&u).Error; err != nil {
			return err
		}
		ev := EventoEmbudo{
			Usuario:    u.Nombre,
			Origen:     pedido.Origen,
			LlegoEn:    llegoEn,
			RegistroEn: ahora,
		}
		return tx.Create(&ev).Error
	}); err != nil {
		responder(w, http.StatusInternalServerError, "no se pudo crear la cuenta")
		return
	}

	token, err := m.Tokens.Emitir(u)
	if err != nil {
		responder(w, http.StatusInternalServerError, "no se pudo emitir el token")
		return
	}

	slog.Info("registro", "usuario", u.Nombre, "origen", u.OrigenRef, "acepta_contacto", u.AceptaContacto)
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(http.StatusCreated)
	_ = json.NewEncoder(w).Encode(map[string]any{
		"token":   token,
		"usuario": u.Nombre,
		"rol":     u.Rol,
	})
}

// MarcarPagoConCupon anota en eventos_embudo la fecha en que el usuario completó
// un pago aprobado usando un cupón.
func MarcarPagoConCupon(db *gorm.DB, usuario string) {
	ahora := time.Now().UTC()
	_ = db.Model(&EventoEmbudo{}).
		Where("usuario = ? AND pago_con_cupon_en IS NULL", usuario).
		Update("pago_con_cupon_en", ahora).Error
}
