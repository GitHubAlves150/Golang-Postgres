package handler

import (
	"Gogrees/internal/entity"
	"fmt"
	"net/http"

	"github.com/gin-gonic/gin"
)

type TelemetriaHandler struct {
	repo  entity.RepositorioVeiculo
	canal chan entity.DadosVeiculo
}

func NovoTelemetriaHandler(repo entity.RepositorioVeiculo) *TelemetriaHandler {
	h := &TelemetriaHandler{
		repo:  repo,
		canal: make(chan entity.DadosVeiculo, 100),
	}


	//inicia um worker
	go h.ProcessadorDeFila()
	return h
}

func (h *TelemetriaHandler) ProcessadorDeFila(){
	fmt.Println("👷 Worker: Monitorando a fila de telemetria de forma isolada..")
	for telemetria := range h.canal{
		//salvando no DB
		err:= h.repo.Salvar(&telemetria)
		if err != nil{
			fmt.Println("❌ Erro no worker: %v\n", err)
		}else{
			fmt.Println("✅Worker salvou com sucesso! ID: %d", telemetria.ID)
		}
	}
}

//reeberTelemetria é nossa ROTA
func (receber *TelemetriaHandler) RecebhandlererTelemetria(ctx *gin.Context){
	var novoDado entity.DadosVeiculo

	if err := ctx.ShouldBindJSON(&novoDado); err !=nil{
		ctx.JSON(http.StatusBadRequest, gin.H{
			"erro":err.Error(),
		})
		return
	}

	//joga na fila interna
	receber.canal<-novoDado

	ctx.JSON(http.StatusCreated, gin.H{
		"status":"Recebido com sucesso para processamento assíncrono",
	})
}


