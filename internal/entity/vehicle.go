package entity

import (
	"time"
)

// Dados do veículo - integração - regra de negócio
type DadosVeiculo struct {
	ID         uint      `gorm:"primarykey"`   
	VeiculoID  string    `json:"veiculo_id" binding:"required" gorm:"index"`
	Lat        float64   `json:"lat" binding:"required"`
	Lon        float64   `json:"lon" binding:"required"`
	Velocidade float64   `json:"velocidade"`
	CriadoEm   time.Time `gorm:"autoCreatedTime"`
}

type RepositorioVeiculo interface {
	Salvar(telemetria *DadosVeiculo) error
}
