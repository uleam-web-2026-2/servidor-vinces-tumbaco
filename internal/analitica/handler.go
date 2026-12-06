package analitica

import (
	"encoding/json"
	"net/http"
	"strings"
	"time"

	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

type Handler struct {
	DB *gorm.DB
}

type solicitudEvento struct {
	VisitanteRef string `json:"visitante_ref"`
	Origen       string `json:"origen"`
	Etapa        string `json:"etapa"`
	CuponCodigo  string `json:"cupon_codigo"`
}

func (h *Handler) Registrar(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "Método no permitido", http.StatusMethodNotAllowed)
		return
	}

	r.Body = http.MaxBytesReader(w, r.Body, 4096)

	var req solicitudEvento
	dec := json.NewDecoder(r.Body)
	dec.DisallowUnknownFields()

	if err := dec.Decode(&req); err != nil {
		http.Error(w, "JSON inválido", http.StatusBadRequest)
		return
	}

	req.VisitanteRef = strings.TrimSpace(req.VisitanteRef)
	req.Origen = strings.TrimSpace(req.Origen)
	req.Etapa = strings.TrimSpace(req.Etapa)
	req.CuponCodigo = strings.TrimSpace(req.CuponCodigo)

	if req.VisitanteRef == "" || len(req.VisitanteRef) > 120 {
		http.Error(w, "visitante_ref inválido", http.StatusBadRequest)
		return
	}

	if req.Origen != "cliente_hito3" && req.Origen != "difusion_hito3" {
		http.Error(w, "origen no permitido", http.StatusBadRequest)
		return
	}

	if req.Etapa != "llegada" &&
		req.Etapa != "registro" &&
		req.Etapa != "operacion_cupon" {
		http.Error(w, "etapa no permitida", http.StatusBadRequest)
		return
	}

	if len(req.CuponCodigo) > 60 {
		http.Error(w, "cupón demasiado largo", http.StatusBadRequest)
		return
	}

	ahora := time.Now().UTC()

	evento := EventoEmbudo{
		VisitanteRef: req.VisitanteRef,
		Origen:       req.Origen,
		FechaLlegada: ahora,
	}

	if err := h.DB.Clauses(clause.OnConflict{
		Columns: []clause.Column{
			{Name: "visitante_ref"},
			{Name: "origen"},
		},
		DoNothing: true,
	}).Create(&evento).Error; err != nil {
		http.Error(w, "No se pudo registrar el evento", http.StatusInternalServerError)
		return
	}

	cambios := map[string]interface{}{}

	switch req.Etapa {
	case "registro":
		cambios["fecha_registro"] = ahora
	case "operacion_cupon":
		cambios["fecha_operacion_cupon"] = ahora
		if req.CuponCodigo != "" {
			cambios["cupon_codigo"] = req.CuponCodigo
		}
	}

	if len(cambios) > 0 {
		err := h.DB.Model(&EventoEmbudo{}).
			Where("visitante_ref = ? AND origen = ?", req.VisitanteRef, req.Origen).
			Updates(cambios).Error

		if err != nil {
			http.Error(w, "No se pudo actualizar el evento", http.StatusInternalServerError)
			return
		}
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusCreated)
	_ = json.NewEncoder(w).Encode(map[string]interface{}{
		"estado": "registrado",
		"etapa":  req.Etapa,
	})
}
