package mqtt

import (
	"fmt"
	"strconv"
	mqttclient "github.com/eclipse/paho.mqtt.golang"
	"github.com/joanouma/TakaSmart/backend/config"
	"github.com/joanouma/TakaSmart/backend/daraja"
	"github.com/joanouma/TakaSmart/backend/db"
	"github.com/joanouma/TakaSmart/backend/models"
)

var Client mqttclient.Client
var appConfig *config.Config

func Connect(cfg *config.Config) error {
	appConfig = cfg
	opts := mqttclient.NewClientOptions()
	opts.AddBroker(fmt.Sprintf("%s:%s", cfg.MQTTBroker, cfg.MQTTPort))
	opts.SetClientID("takasmart_backend")
	opts.SetDefaultPublishHandler(messagePubHandler)
	opts.OnConnect = connectHandler
	opts.OnConnectionLost = connectLostHandler

	Client = mqttclient.NewClient(opts)
	if token := Client.Connect(); token.Wait() && token.Error() != nil {
		return fmt.Errorf("failed to connect to mqtt broker: %w", token.Error())
	}
	return nil
}

var messagePubHandler mqttclient.MessageHandler = func(client mqttclient.Client, msg mqttclient.Message) {
	fmt.Printf("Received message: %s from topic: %s\n", msg.Payload(), msg.Topic())
	
	weightStr := string(msg.Payload())
	weight, err := strconv.ParseFloat(weightStr, 64)
	if err != nil {
		fmt.Printf("Invalid weight payload: %v\n", err)
		return
	}

	ratePerKg := 5.0
	amount := weight * ratePerKg

	// Hardcoded fallback collector details
	collectorID := 1
	collectorPhone := "254700000000"

	payoutReq := daraja.B2CPayoutRequest{
		PhoneNumber: collectorPhone,
		Amount:      amount,
	}

	status := "completed"
	if err := daraja.InitiatePayout(appConfig, payoutReq); err != nil {
		fmt.Printf("Failed to initiate payout: %v\n", err)
		status = "failed"
	}

	payout := models.Payout{
		CollectorID: collectorID,
		Weight:      weight,
		Material:    "Plastic", // Default
		Amount:      amount,
		Status:      status,
	}

	if err := db.InsertPayout(payout); err != nil {
		fmt.Printf("Failed to insert payout record: %v\n", err)
	} else {
		fmt.Printf("Payout record inserted successfully for amount: %.2f\n", amount)
	}
}

var connectHandler mqttclient.OnConnectHandler = func(client mqttclient.Client) {
	fmt.Println("Connected to MQTT broker")
	if token := client.Subscribe("weighbridge/weight", 1, nil); token.Wait() && token.Error() != nil {
		fmt.Printf("Failed to subscribe: %v\n", token.Error())
	}
}

var connectLostHandler mqttclient.ConnectionLostHandler = func(client mqttclient.Client, err error) {
	fmt.Printf("Connection to MQTT broker lost: %v\n", err)
}
