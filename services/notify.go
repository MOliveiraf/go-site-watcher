package services

import (
	"context"
	"log"
	"net/url"

	"monitor-go/config"
	twilio "github.com/kevinburke/twilio-go"
)

func SendWhatsAppNotification(cfg *config.Config, message string) {
	if cfg.TwilioSID == "" || cfg.TwilioToken == "" || cfg.TwilioFrom == "" || cfg.TwilioTo == "" {
		log.Printf("[SIMULAÇÃO] WhatsApp para %s: %s", cfg.TwilioTo, message)
		return
	}

	client := twilio.NewClient(cfg.TwilioSID, cfg.TwilioToken, nil)
	params := url.Values{}
	params.Set("To", cfg.TwilioTo)
	params.Set("From", cfg.TwilioFrom)
	params.Set("Body", message)

	_, err := client.Messages.Create(context.Background(), params)
	if err != nil {
		log.Printf("Erro ao enviar WhatsApp: %v", err)
	} else {
		log.Printf("Notificação enviada com sucesso para %s!", cfg.TwilioTo)
	}
}
