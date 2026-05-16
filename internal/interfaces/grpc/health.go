package grpc

import (
	"context"
)

type HealthServer struct {
	UnimplementedHealthServer
	status map[string]string
}

func NewHealthServer() *HealthServer {
	return &HealthServer{
		status: make(map[string]string),
	}
}

func (s *HealthServer) Check(ctx context.Context, req *HealthCheckRequest) (*HealthCheckResponse, error) {
	service := req.GetService()
	if service == "" {
		service = "geoengine"
	}

	status, ok := s.status[service]
	if !ok {
		status = "SERVING"
	}

	return &HealthCheckResponse{
		Status: status,
	}, nil
}

func (s *HealthServer) SetStatus(service, status string) {
	s.status[service] = status
}
