package main

import (
	"log"

	"os"

	"github.com/nats-io/nats.go"
	"github.com/gofiber/contrib/websocket"
	"github.com/gofiber/fiber/v2"
	"github.com/gofiber/fiber/v2/middleware/logger"
	"github.com/username/honeypot-aas/internal/api"
	"github.com/username/honeypot-aas/internal/docker"
	"github.com/username/honeypot-aas/internal/messaging"
)

func main() {
	// Init Docker Client
	dockerClient, err := docker.NewClient()
	if err != nil {
		log.Fatalf("Failed to initialize Docker client: %v", err)
	}

	// Init NATS Client
	natsURL := os.Getenv("NATS_URL")
	natsClient, err := messaging.Connect(natsURL)
	if err != nil {
		log.Printf("Warning: Failed to connect to NATS, logging streaming will be disabled. Error: %v", err)
		natsClient = nil // degrade gracefully
	} else {
		defer natsClient.Close()
	}

	app := fiber.New()
	app.Use(logger.New())

	// Serve Static Files
	app.Static("/", "./public")

	// Middleware to check if it's a websocket upgrade
	app.Use("/ws", func(c *fiber.Ctx) error {
		if websocket.IsWebSocketUpgrade(c) {
			c.Locals("allowed", true)
			return c.Next()
		}
		return fiber.ErrUpgradeRequired
	})

	// WebSocket handler for streaming NATS events
	app.Get("/ws/stream", websocket.New(func(c *websocket.Conn) {
		if natsClient == nil {
			c.WriteMessage(websocket.TextMessage, []byte(`{"error":"NATS not connected"}`))
			return
		}

		// Subscribe to NATS alerts
		sub, err := natsClient.SubscribeAlerts(func(m *nats.Msg) {
			if err := c.WriteMessage(websocket.TextMessage, m.Data); err != nil {
				log.Println("write websocket error:", err)
			}
		})

		if err != nil {
			log.Println("NATS Subscribe error:", err)
			return
		}
		defer sub.Unsubscribe()

		// Keep connection alive
		for {
			if _, _, err := c.ReadMessage(); err != nil {
				break
			}
		}
	}))

	handler := api.NewHandler(dockerClient, natsClient)

	// Routes
	v1 := app.Group("/api/v1")
	v1.Post("/honeypot/deploy", handler.Deploy)
	v1.Get("/honeypot/list", handler.List)
	v1.Delete("/honeypot/:id", handler.Delete)

	log.Println("Starting Honeypot Controller on :3333")
	if err := app.Listen(":3333"); err != nil {
		log.Fatalf("Server error: %v", err)
	}
}
