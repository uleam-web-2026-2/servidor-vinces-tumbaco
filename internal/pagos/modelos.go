package pagos

import "time"

// SolicitudPago representa el registro de un pago asociado a un intercambio.
type SolicitudPago struct {
	ID                    uint      `gorm:"primaryKey"`
	ClaveIdempotencia     string    `gorm:"size:150;not null;uniqueIndex"`
	Referencia            string    `gorm:"size:150;not null"`
	UsuarioID             uint      `gorm:"not null"`
	MontoOriginalCentavos int64     `gorm:"not null"`
	Cupon                 string    `gorm:"size:30"`
	Estado                string    `gorm:"size:20;not null;default:pendiente"`
	Intentos              int       `gorm:"not null;default:0"`
	CreadoEn              time.Time `gorm:"not null;autoCreateTime"`
	ProcesadoEn           *time.Time
}

func (SolicitudPago) TableName() string {
	return "solicitudes_pago"
}

// MensajePago representa un mensaje pendiente de la cola transaccional.
type MensajePago struct {
	ID                uint      `gorm:"primaryKey"`
	ClaveIdempotencia string    `gorm:"size:150;not null;uniqueIndex"`
	Tipo              string    `gorm:"size:50;not null"`
	Payload           string    `gorm:"type:jsonb;not null"`
	Estado            string    `gorm:"size:20;not null;default:pendiente"`
	CreadoEn          time.Time `gorm:"not null;autoCreateTime"`
	ProcesadoEn       *time.Time
}

func (MensajePago) TableName() string {
	return "cobro_pedido"
}
