package main

import (
	"encoding/json"
	"fmt"
	"io"
	"log"
	"net/http"
	"os"
	"os/signal"
	"regexp"
	"strings"
	"sync"
	"syscall"
	"time"

	"github.com/nats-io/nats.go"
)

type LogEvent struct {
	Event       string `json:"event"`
	ContainerID string `json:"container_id"`
	Log         string `json:"log"`
}

type GeoIP struct {
	Status  string `json:"status"`
	Country string `json:"country"`
	City    string `json:"city"`
	ISP     string `json:"isp"`
}

func resolveLocation(ip string) string {
	// Let's spoof private IPs for demonstration purposes since hacking from 'localhost' won't resolve
	if strings.HasPrefix(ip, "127.") || strings.HasPrefix(ip, "172.") || strings.HasPrefix(ip, "10.") || strings.HasPrefix(ip, "192.168.") {
		return "Simulated-Intranet [Russia]" // Cool fake location for localhost testing
	}

	client := http.Client{Timeout: 5 * time.Second}
	resp, err := client.Get(fmt.Sprintf("http://ip-api.com/json/%s", ip))
	if err != nil {
		return "Unknown Location"
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return "Unknown Location"
	}

	var geo GeoIP
	if err := json.Unmarshal(body, &geo); err != nil || geo.Status != "success" {
		return "Unknown Location"
	}

	return fmt.Sprintf("%s [%s]", geo.City, geo.Country)
}

func main() {
	natsURL := os.Getenv("NATS_URL")
	if natsURL == "" {
		natsURL = "nats://localhost:4222"
	}

	nc, err := nats.Connect(natsURL)
	if err != nil {
		log.Fatalf("Worker failed to connect to NATS at %s: %v", natsURL, err)
	}
	defer nc.Close()

	log.Printf("Worker connected to NATS at %s", natsURL)

	// Simulate an in-memory blocklist
	blockedIPs := make(map[string]int)
	var mu sync.Mutex

	// Regex to find IP addresses (simple IPv4)
	ipRegex := regexp.MustCompile(`\b(?:\d{1,3}\.){3}\d{1,3}\b`)

	// Setup a log file for blocked IPs
	f, err := os.OpenFile("blocked_ips.log", os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0644)
	if err != nil {
		log.Fatalf("Failed to open blocked_ips.log: %v", err)
	}
	defer f.Close()
	blockLogger := log.New(f, "[BLOCK] ", log.LstdFlags)

	subject := "honeypot.alerts"
	_, err = nc.Subscribe(subject, func(m *nats.Msg) {
		var event LogEvent
		if err := json.Unmarshal(m.Data, &event); err != nil {
			log.Printf("Failed to unmarshal event: %v", err)
			return
		}

		payload := event.Log

		// Find IPs in the payload
		ips := ipRegex.FindAllString(payload, -1)
		for _, ip := range ips {
			// Resolve Country
			location := resolveLocation(ip)
			
			// We modify the live stream data to emit the country!
			// Re-broadcast logic to websocket could be done by modifying the original struct
			// But since the frontend listens to the exact same 'honeypot.alerts' NATS topic,
			// to make the frontend see the country without an infinite loop, we will just format the block log nicely.
			// However, a better approach for real-time frontend: We will re-publish a 'honeypot.enriched' event
			// But for simplicity in this demo, let's just log it to the worker terminal to show intelligence.

			mu.Lock()
			count := blockedIPs[ip]
			blockedIPs[ip] = count + 1

			if count+1 == 3 {
				// Third strike, block them!
				msg := fmt.Sprintf("Suspicious activity from %s (%s). Simulating DROP rule.", ip, location)
				log.Println("🚨 ACTION:", msg)
				blockLogger.Printf("IP=%s Location=%s Reason=Repeated attacks (%s honeypot)", ip, location, event.Event)
				
				// To display this on the frontend, let's publish a special enriched message!
				enrichedPayload := fmt.Sprintf(`{"event":"%s", "container_id":"%s", "log":"[GEO-INTEL] %s strikes! Region: %s!!"}`, event.Event, event.ContainerID, ip, location)
				nc.Publish(subject, []byte(enrichedPayload))
			} else {
				log.Printf("Tracking %s from %s (Strike %d)", ip, location, count+1)
			}
			mu.Unlock()
		}
	})

	if err != nil {
		log.Fatalf("Failed to subscribe to %s: %v", subject, err)
	}

	log.Printf("Worker is listening on subject '%s' for malicious activities...", subject)

	// Wait for interrupt signal to gracefully shutdown
	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit

	log.Println("Shutting down worker...")
}
