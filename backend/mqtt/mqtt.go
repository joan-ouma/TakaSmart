package mqtt

import (
	"errors"
	"fmt"
	"log"
	"strconv"
	"time"

	mqttclient "github.com/eclipse/paho.mqtt.golang"
	"github.com/joanouma/TakaSmart/backend/config"
	"github.com/joanouma/TakaSmart/backend/db"
	"github.com/joanouma/TakaSmart/backend/payouts"
)

// emptyBelowKg matches the firmware's "something is on the scale" threshold.
const emptyBelowKg = 0.05

var Client mqttclient.Client
var appConfig *config.Config
var settler *payouts.Settler

func Connect(cfg *config.Config) error {
	appConfig = cfg
	settler = payouts.NewSettler(payouts.SettlerConfig{
		Settle:       time.Duration(cfg.SettleSeconds * float64(time.Second)),
		Tolerance:    cfg.SettleToleranceKg,
		EmptyBelow:   emptyBelowKg,
		SilenceLimit: time.Duration(cfg.SilenceResetSeconds * float64(time.Second)),
	})

	// Restore the armed state saved before the last shutdown. With no saved
	// state the scale starts armed.
	armed, err := db.GetSettlerArmed()
	if err != nil && !errors.Is(err, db.ErrNotFound) {
		return fmt.Errorf("failed to load weighbridge state: %w", err)
	}
	if errors.Is(err, db.ErrNotFound) {
		armed = true
	}
	settler.Restore(armed, time.Now())
	log.Printf("Weighbridge state restored (armed=%v)", armed)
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
	if msg.Topic() != appConfig.WeightTopic {
		return
	}

	weight, err := strconv.ParseFloat(string(msg.Payload()), 64)
	if err != nil {
		log.Printf("Invalid weight payload %q: %v", msg.Payload(), err)
		return
	}

	// Only a load that has settled is paid; most readings are just part of a load in progress.
	wasArmed := settler.Armed()
	settled, ok := settler.Observe(weight, time.Now())
	if !ok {
		// Re-arming (scale cleared or went silent) must survive a restart too.
		if settler.Armed() != wasArmed {
			if err := db.SetSettlerArmed(settler.Armed()); err != nil {
				log.Printf("Could not save weighbridge state: %v", err)
			}
		}
		return
	}

	// Lock the load in the database before paying, so a restart after this
	// point cannot pay the same load again. If the lock can't be saved, don't pay
	// and re-arm, so the load is retried on a later reading.
	if err := db.SetSettlerArmed(false); err != nil {
		settler.Abort()
		log.Printf("Payout not sent: could not save weighbridge state: %v", err)
		return
	}
	if err := payouts.Process(appConfig, settled); err != nil {
		log.Printf("Payout skipped: %v", err)
	}
}

var connectHandler mqttclient.OnConnectHandler = func(client mqttclient.Client) {
	log.Println("Connected to MQTT broker")
	if token := client.Subscribe(appConfig.WeightTopic, 1, nil); token.Wait() && token.Error() != nil {
		log.Printf("Failed to subscribe: %v", token.Error())
	}
}

var connectLostHandler mqttclient.ConnectionLostHandler = func(client mqttclient.Client, err error) {
	log.Printf("Connection to MQTT broker lost: %v", err)
}
