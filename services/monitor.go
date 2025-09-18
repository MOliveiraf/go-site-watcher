package services

import (
	"context"
	"log"
	"strings"
	"time"

	"monitor-go/config"
	"github.com/chromedp/chromedp"
)

var registrationOpen = false

func StartMonitoring(cfg *config.Config) {
	ticker := time.NewTicker(cfg.MonitorInterval)
	defer ticker.Stop()

	for range ticker.C {
		checkForOpenRegistrations(cfg)
	}
}

func checkForOpenRegistrations(cfg *config.Config) {
	ctx, cancel := chromedp.NewContext(context.Background())
	defer cancel()

	ctx, cancel = context.WithTimeout(ctx, 15*time.Second)
	defer cancel()

	var htmlContent string
	err := chromedp.Run(ctx,
		chromedp.Navigate(cfg.MonitorURL),
		chromedp.Sleep(2*time.Second),
		chromedp.OuterHTML("html", &htmlContent),
	)
	if err != nil {
		log.Printf("Erro ao carregar página: %v", err)
		return
	}

	if strings.Contains(htmlContent, cfg.MonitorSelector) {
		if !registrationOpen {
			registrationOpen = true
			msg := "⚡ Inscrições abertas!"
			log.Println(msg)
			SendWhatsAppNotification(cfg, msg)
		} else {
			log.Println("Inscrições continuam abertas.")
		}
	} else {
		if registrationOpen {
			registrationOpen = false
			log.Println("Inscrições fecharam novamente.")
		} else {
			log.Println("Inscrições ainda fechadas.")
		}
	}
}
