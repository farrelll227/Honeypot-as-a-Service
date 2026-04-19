package api

import (
	"context"

	"github.com/gofiber/fiber/v2"
	"github.com/username/honeypot-aas/internal/docker"
	"github.com/username/honeypot-aas/internal/messaging"
	"github.com/username/honeypot-aas/internal/models"
)

type Handler struct {
	dockerClient *docker.Client
	natsClient   *messaging.NATSClient
}

func NewHandler(dc *docker.Client, nc *messaging.NATSClient) *Handler {
	return &Handler{dockerClient: dc, natsClient: nc}
}

func (h *Handler) Deploy(c *fiber.Ctx) error {
	var req models.DeployRequest
	if err := c.BodyParser(&req); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": "Invalid request payload"})
	}

	var imageName string
	var containerPort string
	
	switch req.Type {
	case "nginx":
		imageName = "nginx:latest"
		containerPort = "80"
	case "cowrie":
		imageName = "cowrie/cowrie:latest"
		containerPort = "2222" // Port SSH Honeypot (internal docker)
	default:
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": "Unsupported honeypot type. Try 'nginx' or 'cowrie'"})
	}

	if req.Port == "" {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": "Port is required"})
	}

	id, err := h.dockerClient.DeployHoneypot(c.Context(), imageName, req.Port, containerPort)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": err.Error()})
	}

	// Start streaming logs to NATS in the background
	if h.natsClient != nil {
		go h.dockerClient.StreamContainerLogs(context.Background(), id, req.Type, h.natsClient)
	}

	return c.JSON(fiber.Map{
		"message": "Honeypot deployed successfully!",
		"container_id": id,
	})
}

func (h *Handler) List(c *fiber.Ctx) error {
	containers, err := h.dockerClient.ListContainers(c.Context())
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": err.Error()})
	}

	var parsed []models.HoneypotStatus
	for _, ct := range containers {
		parsed = append(parsed, models.HoneypotStatus{
			ID:    ct.ID[:10],
			Type:  ct.Image,
			State: ct.State,
		})
	}

	return c.JSON(fiber.Map{
		"honeypots": parsed,
	})
}

func (h *Handler) Delete(c *fiber.Ctx) error {
	id := c.Params("id")
	if id == "" {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": "Container ID is required"})
	}

	if err := h.dockerClient.RemoveHoneypot(c.Context(), id); err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": err.Error()})
	}

	return c.JSON(fiber.Map{
		"message": "Honeypot " + id[:8] + " removed successfully!",
	})
}
