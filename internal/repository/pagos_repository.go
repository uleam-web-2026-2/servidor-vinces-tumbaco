package repository

import (
	"encoding/json"
	"errors"

	"github.com/uleam-web-2026-2/KEMA/internal/pagos"
	"gorm.io/gorm"
)

// PagosRepository administra los pagos y la cola transaccional.
type PagosRepository struct {
	DB *gorm.DB
}

// NuevoPagosRepository crea un repositorio de pagos.
func NuevoPagosRepository(db *gorm.DB) *PagosRepository {
	return &PagosRepository{
		DB: db,
	}
}

// RegistrarSolicitud registra el pago y su mensaje
// dentro de una misma transacción.
func (repo *PagosRepository) RegistrarSolicitud(
	solicitud *pagos.SolicitudPago,
) error {
	if repo == nil || repo.DB == nil {
		return errors.New("el repositorio de pagos no está configurado")
	}

	return repo.DB.Transaction(func(tx *gorm.DB) error {
		return repo.RegistrarSolicitudEnTransaccion(tx, solicitud)
	})
}

// RegistrarSolicitudEnTransaccion guarda la solicitud de pago
// y el mensaje cobro_pedido utilizando una transacción existente.
func (repo *PagosRepository) RegistrarSolicitudEnTransaccion(
	tx *gorm.DB,
	solicitud *pagos.SolicitudPago,
) error {
	if tx == nil {
		return errors.New("la transacción es obligatoria")
	}

	if solicitud == nil {
		return errors.New("la solicitud de pago es obligatoria")
	}

	if solicitud.ClaveIdempotencia == "" {
		return errors.New("la clave de idempotencia es obligatoria")
	}

	if solicitud.Referencia == "" {
		return errors.New("la referencia del pago es obligatoria")
	}

	if solicitud.UsuarioID == 0 {
		return errors.New("el usuario del pago es obligatorio")
	}

	if solicitud.MontoOriginalCentavos <= 0 {
		return errors.New("el monto del pago debe ser mayor que cero")
	}

	// Comprobar si ya existe una solicitud con esa clave.
	var existente pagos.SolicitudPago

	err := tx.Where(
		"clave_idempotencia = ?",
		solicitud.ClaveIdempotencia,
	).First(&existente).Error

	if err == nil {
		// La misma clave no puede reutilizarse para otro pago.
		if existente.Referencia != solicitud.Referencia ||
			existente.UsuarioID != solicitud.UsuarioID ||
			existente.MontoOriginalCentavos != solicitud.MontoOriginalCentavos ||
			existente.Cupon != solicitud.Cupon {
			return errors.New(
				"la clave de idempotencia ya fue utilizada para otra solicitud",
			)
		}

		solicitud.ID = existente.ID
		return nil
	}

	if !errors.Is(err, gorm.ErrRecordNotFound) {
		return err
	}

	// Guardar la solicitud de pago.
	if err := tx.Create(solicitud).Error; err != nil {
		return err
	}

	// Construir el contenido del mensaje de la cola.
	payload, err := json.Marshal(map[string]any{
		"clave_idempotencia": solicitud.ClaveIdempotencia,
		"referencia":         solicitud.Referencia,
		"usuario_id":         solicitud.UsuarioID,
		"monto_centavos":     solicitud.MontoOriginalCentavos,
		"cupon":              solicitud.Cupon,
	})

	if err != nil {
		return err
	}

	// Insertar el mensaje en la tabla de salida transaccional.
	// La conversión explícita evita problemas con el tipo JSONB.
	resultado := tx.Exec(`
		INSERT INTO cobro_pedido (
			clave_idempotencia,
			tipo,
			payload,
			estado,
			creado_en
		)
		VALUES (?, ?, ?::jsonb, ?, NOW())
	`,
		solicitud.ClaveIdempotencia,
		"cobro_pedido",
		string(payload),
		"pendiente",
	)

	return resultado.Error
}

// ObtenerSolicitud consulta un pago mediante su clave de idempotencia.
func (repo *PagosRepository) ObtenerSolicitud(
	clave string,
) (*pagos.SolicitudPago, error) {
	if repo == nil || repo.DB == nil {
		return nil, errors.New("el repositorio de pagos no está configurado")
	}

	if clave == "" {
		return nil, errors.New("la clave de idempotencia es obligatoria")
	}

	var solicitud pagos.SolicitudPago

	err := repo.DB.Where(
		"clave_idempotencia = ?",
		clave,
	).First(&solicitud).Error

	if err != nil {
		return nil, err
	}

	return &solicitud, nil
}
