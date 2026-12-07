package intercambios

import (
	"encoding/json"
	"net/http"
	"strings"
	"time"

	"golang.org/x/crypto/bcrypt"
)

type RegistroUsuarioDTO struct {
	Nombre   string `json:"nombre"`
	Apellido string `json:"apellido"`
	Correo   string `json:"correo"`
	Clave    string `json:"clave"`
}

func RegistrarUsuario(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		responderError(w, http.StatusMethodNotAllowed, "Metodo no permitido")
		return
	}

	var datos RegistroUsuarioDTO

	if err := json.NewDecoder(r.Body).Decode(&datos); err != nil {
		responderError(w, http.StatusBadRequest, "Datos invalidos")
		return
	}

	datos.Nombre = strings.TrimSpace(datos.Nombre)
	datos.Apellido = strings.TrimSpace(datos.Apellido)
	datos.Correo = strings.TrimSpace(strings.ToLower(datos.Correo))

	if datos.Nombre == "" || datos.Apellido == "" ||
		datos.Correo == "" || datos.Clave == "" {
		responderError(w, http.StatusBadRequest, "Todos los campos son obligatorios")
		return
	}

	if !strings.Contains(datos.Correo, "@") {
		responderError(w, http.StatusBadRequest, "Correo electronico invalido")
		return
	}

	if len(datos.Clave) < 8 {
		responderError(w, http.StatusBadRequest, "La contraseña debe tener al menos 8 caracteres")
		return
	}

	db := obtenerLoginDB()
	if db == nil {
		responderError(w, http.StatusInternalServerError, "Base de datos no disponible")
		return
	}

	var existente Usuario

	err := db.Where("LOWER(correo) = ?", datos.Correo).
		First(&existente).Error

	if err == nil {
		responderError(w, http.StatusConflict, "Este correo ya esta registrado")
		return
	}

	if err.Error() != "record not found" {
		// GORM puede devolver otros errores de base de datos.
		if !strings.Contains(strings.ToLower(err.Error()), "record not found") {
			responderError(w, http.StatusInternalServerError, "No se pudo verificar el correo")
			return
		}
	}

	hash, err := bcrypt.GenerateFromPassword(
		[]byte(datos.Clave),
		bcrypt.DefaultCost,
	)
	if err != nil {
		responderError(w, http.StatusInternalServerError, "No se pudo proteger la contraseña")
		return
	}

	usuario := Usuario{
		Nombre:        datos.Nombre,
		Apellido:      datos.Apellido,
		Correo:        datos.Correo,
		Contrasena:    string(hash),
		FechaRegistro: time.Now(),
		Estado:        "activo",
		Rol:           "usuario",
	}

	if err := db.Create(&usuario).Error; err != nil {
		responderError(w, http.StatusInternalServerError, "No se pudo registrar el usuario")
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusCreated)

	_ = json.NewEncoder(w).Encode(map[string]interface{}{
		"mensaje": "Usuario registrado correctamente",
		"usuario": map[string]interface{}{
			"id":       usuario.ID,
			"nombre":   usuario.Nombre,
			"apellido": usuario.Apellido,
			"correo":   usuario.Correo,
			"rol":      usuario.Rol,
		},
	})
}
