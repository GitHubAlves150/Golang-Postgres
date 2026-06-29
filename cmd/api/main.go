package main

import (
	"Gogrees/internal/entity"
	"Gogrees/internal/handler"
	"Gogrees/internal/repository"
	"fmt"

	"github.com/gin-gonic/gin"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"
)

func main() {

	gin.SetMode(gin.ReleaseMode)
	router := gin.Default()

	//inicia o banco
	dsn := "host=localhost user=lucas_dev password=senha_secreta dbname=telemetria_db port=5432 sslmode=disable"
	db, err := gorm.Open(postgres.Open(dsn), &gorm.Config{})
	if err != nil {
		panic("Falha ao conectar no banco: " + err.Error())
	}

	db.AutoMigrate(&entity.DadosVeiculo{})
	repo := repository.NovoPostgresRepository(db)
	telemetriaHandler := handler.NovoTelemetriaHandler(repo)

	//definição de rotas
	router.POST("/telemetria", telemetriaHandler.RecebhandlererTelemetria)
	fmt.Println("🚀 API escalável e profissional rodando na porta :8080")
	router.Run(":8080")
}
