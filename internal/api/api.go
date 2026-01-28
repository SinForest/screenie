package api

const DefaultSockPath = ""

type Error struct {
	Code    string            `json:"code"`
	Message string            `json:"message"`
	Details map[string]string `json:"details,omitempty"`
}

type HealthResponse struct {
	OK         bool   `json:"ok"`
	APIVersion string `json:"api_version"`
}
