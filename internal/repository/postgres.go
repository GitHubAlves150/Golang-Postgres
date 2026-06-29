package repository

import (
	"Gogrees/internal/entity"


	"gorm.io/gorm"
)

//Construtor do repositório
type PostgresRepository struct{
	db *gorm.DB
}

//Construtor do repositório
func NovoPostgresRepository(db *gorm.DB) *PostgresRepository{
	return &PostgresRepository{
		db: db,
	}
}

//Salvar executa o comando real no banco de dados
func (r *PostgresRepository) Salvar(telemetria *entity.DadosVeiculo)error{
	return r.db.Create(telemetria).Error	
}

