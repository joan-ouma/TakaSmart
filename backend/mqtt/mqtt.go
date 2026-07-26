package mqtt

import (
	"fmt"
	mqttclient "github.com/eclipse/paho.mqtt.golang"
	"github.com/joanouma/TakaSmart/backend/config"
)

var Client mqttclient.Client

func Connect(cfg *config.Config) error {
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
	// logic to parse weight and trigger payout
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
