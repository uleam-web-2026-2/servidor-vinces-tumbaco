package analitica

import (
	"time"
)

type EventoEmbudo struct {
	ID                  uint      `gorm:"primaryKey"`
	VisitanteRef        string    `gorm:"size:120;not null;uniqueIndex:ux_evento_visitante_origen"`
	Origen              string    `gorm:"size:80;not null;uniqueIndex:ux_evento_visitante_origen"`
	CuponCodigo         *string   `gorm:"size:60"`
	FechaLlegada        time.Time `gorm:"not null"`
	FechaRegistro       *time.Time
	FechaOperacionCupon *time.Time
}

func (EventoEmbudo) TableName() string {
	return "eventos_embudo"
}
