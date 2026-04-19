package models

// DeployRequest represents the incoming payload to start a honeypot
type DeployRequest struct {
	Type string `json:"type"` // e.g., "nginx", "cowrie"
	Port string `json:"port"` // Host port mapping, e.g., "8080"
}

// HoneypotStatus represents the response for a deployed honeypot
type HoneypotStatus struct {
	ID    string `json:"id"`
	Type  string `json:"type"`
	State string `json:"state"`
}
