package main

import (
	"log"
	"monitor-go/config"
	"monitor-go/services"
)

func main() {
	log.Println("Iniciando o monitoramento genérico...")
	cfg := config.LoadConfig()
	services.StartMonitoring(cfg)
}
