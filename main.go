package main

import (
	"context"
	"encoding/json"
	"fmt"
	"github.com/IoTOpen/go-lynx"
	"github.com/eclipse/paho.mqtt.golang"
	"github.com/spf13/viper"
	"log"
	"os/signal"
	"strings"
	"syscall"
	"time"
)

func configure() {
	viper.SetConfigName("lynx-integration")
	viper.SetConfigType("yml")
	viper.AddConfigPath(".")

	viper.SetDefault("api.base", "https://lynx.iotopen.se")
	if err := viper.BindEnv("api.key", "LYNX_API_KEY"); err != nil {
		log.Fatal(err)
	}

	viper.SetDefault("mqtt.broker", "ssl://lynx.iotopen.se:8883")
	viper.SetDefault("mqtt.client_id", "integration-example")
	viper.SetDefault("mqtt.connection_log", true)

	if err := viper.ReadInConfig(); err != nil {
		log.Fatalf("Cannot read configuration (copy lynx-integration.example.yml to lynx-integration.yml): %v", err)
	}
	if viper.GetString("api.key") == "" || viper.GetInt64("lynx.installation_id") <= 0 {
		log.Fatal("Set LYNX_API_KEY and a positive lynx.installation_id before starting")
	}
}

func messageHandler(_ mqtt.Client, message mqtt.Message) {
	m := &lynx.Message{}
	if err := json.Unmarshal(message.Payload(), m); err != nil {
		log.Println("Failed to unmarshal payload:", err)
		return
	}
	log.Printf("%s: %v", m.Time().UTC().Format(time.RFC3339Nano), m.Value)
}

func discoverTopic(client *lynx.Client, installationID int64) (string, error) {
	installation, err := client.GetInstallation(installationID)
	if err != nil {
		return "", fmt.Errorf("get installation: %w", err)
	}
	devices, err := client.GetDevices(installationID, map[string]string{
		"example.type": "go-lynx",
	})
	if err != nil {
		return "", fmt.Errorf("get devices: %w", err)
	} else if len(devices) != 1 {
		return "", fmt.Errorf("expected one manager example device, found %d; check the installation and run lynx-example-manager", len(devices))
	}
	functions, err := client.GetFunctions(installationID, map[string]string{
		"device_id":    fmt.Sprintf("%d", devices[0].ID),
		"example.type": "go-lynx",
	})
	if err != nil {
		return "", fmt.Errorf("get functions: %w", err)
	}
	if len(functions) != 1 {
		return "", fmt.Errorf("expected one manager example function, found %d; check lynx-example-manager", len(functions))
	}
	topic := functions[0].Meta["topic_read"]
	if strings.TrimSpace(topic) == "" || strings.ContainsAny(topic, "+#\x00") {
		return "", fmt.Errorf("function has no concrete topic_read")
	}
	return fmt.Sprintf("%d/%s", installation.ClientID, topic), nil
}

func run() error {
	configure()
	opts := lynx.Options{APIBase: viper.GetString("api.base"), Authenticator: lynx.AuthApiKey{Key: viper.GetString("api.key")}}
	topic, err := discoverTopic(lynx.NewClient(&opts), viper.GetInt64("lynx.installation_id"))
	if err != nil {
		return err
	}
	ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer stop()
	failures := make(chan error, 1)
	// Clean sessions need a new subscription after every reconnect.
	opts.MqttOptions = lynx.NewMqttOptions(viper.Sub("mqtt"), func(c mqtt.Client) {
		token := c.Subscribe(topic, 2, messageHandler)
		var err error
		if !token.WaitTimeout(10 * time.Second) {
			err = fmt.Errorf("subscription timed out")
		} else {
			err = token.Error()
		}
		if err != nil {
			select {
			case failures <- fmt.Errorf("subscribe to %s: %w", topic, err):
			default:
			}
			return
		}
		log.Printf("Listening on %s", topic)
	}, nil)
	client := lynx.NewClient(&opts)
	token := client.Mqtt.Connect()
	select {
	case <-ctx.Done():
		return nil
	case <-token.Done():
	}
	if err := token.Error(); err != nil {
		return fmt.Errorf("connect to MQTT: %w", err)
	}
	defer client.MQTTDisconnect()
	select {
	case <-ctx.Done():
		return nil
	case err := <-failures:
		return err
	}
}

func main() {
	if err := run(); err != nil {
		log.Fatal(err)
	}
}
