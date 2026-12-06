package router

import (
	"encoding/json"
	"fmt"
	"net/http"
)

type HealthStatus string

const (
	StatusOK      HealthStatus = "ok"
	StatusFailed  HealthStatus = "failed"
	StatusHalted  HealthStatus = "halt"
	StatusUnknown HealthStatus = "unknown"

	statusKey     string = "status"
	dependencyKey string = "dependencies"
	routeHealth   string = "/health"
)

const defaultHealthResp = `{
	"data": {
		"status": "%s"
	},
	"error": null
}`

type healthService struct {
	check HealthCheck
	// grpc_health_v1.UnimplementedHealthServer
}

type HealthCheck func() (map[string]HealthStatus, bool)

func (h *healthService) healthHandler(w http.ResponseWriter, r *http.Request) {
	resp, status := h.createResponse()
	w.Header().Set("Strict-Transport-Security", "max-age=31536000; includeSubDomains")
	w.Header().Set("Content-Security-Policy", "default-src 'self'")
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(getStatusCode(status))
	_, _ = w.Write(resp)
}

func (h *healthService) createResponse() ([]byte, bool) {
	// If no check is defined by the user, then return the default response
	if h.check == nil {
		return []byte(fmt.Sprintf(defaultHealthResp, StatusOK)), true
	}

	resp := make(map[string]any)
	// Run health-check on all dependencies and assign status
	deps, status := h.check()
	if status {
		resp[statusKey] = StatusOK
	} else {
		resp[statusKey] = StatusFailed
	}

	// Allocate dependencies as a child map
	resp[dependencyKey] = deps
	data, err := json.Marshal(resp)
	// If encoding error happens return with unknow status
	if err != nil {
		return []byte(fmt.Sprintf(defaultHealthResp, StatusUnknown)), status
	}
	return data, status
}

func getStatusCode(status bool) int {
	if status {
		return http.StatusOK
	}
	return http.StatusInternalServerError
}
