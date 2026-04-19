package messaging

import (
	"fmt"
	"log"

	"github.com/nats-io/nats.go"
)

type NATSClient struct {
	nc *nats.Conn
}

func Connect(url string) (*NATSClient, error) {
	if url == "" {
		url = "nats://localhost:4222" // default local or nats://host.docker.internal:4222
	}
	nc, err := nats.Connect(url)
	if err != nil {
		return nil, fmt.Errorf("failed to connect to nats at %s: %w", url, err)
	}
	log.Printf("Connected to NATS server at %s", url)
	return &NATSClient{nc: nc}, nil
}

// PublishAlert sends a security event to the message broker
func (n *NATSClient) PublishAlert(eventType, containerID, rawLog string) error {
	subject := "honeypot.alerts"
	// Create a simple JSON-like payload for the event
	payload := fmt.Sprintf(`{"event":"%s", "container_id":"%s", "log":"%s"}`, eventType, containerID, escapeString(rawLog))
	
	err := n.nc.Publish(subject, []byte(payload))
	if err != nil {
		log.Printf("Error publishing to NATS: %v", err)
		return err
	}
	return nil
}

// Close disconnects the client
func (n *NATSClient) Close() {
	if n.nc != nil {
		n.nc.Close()
	}
}

// SubscribeAlerts subscribes to the honeypot.alerts subject
func (n *NATSClient) SubscribeAlerts(handler func(m *nats.Msg)) (*nats.Subscription, error) {
	return n.nc.Subscribe("honeypot.alerts", handler)
}

func escapeString(s string) string {
	// Simple escape for double quotes in JSON
	res := ""
	for _, char := range s {
		if char == '"' {
			res += `\"`
		} else if char == '\n' {
			res += `\n`
		} else if char == '\r' {
			// skip carriage return
		} else {
			res += string(char)
		}
	}
	return res
}
