package grpc

import (
	"context"
	"fmt"
	"net"
	"sync"

	"google.golang.org/grpc"
	"google.golang.org/grpc/health/grpc_health_v1"
)

// HealthServer implements gRPC health checking for training workers
type HealthServer struct {
	grpc_health_v1.UnimplementedHealthServer
	mu       sync.RWMutex
	statuses map[string]grpc_health_v1.HealthCheckResponse_ServingStatus
}

// NewHealthServer creates a new health check server
func NewHealthServer() *HealthServer {
	return &HealthServer{
		statuses: make(map[string]grpc_health_v1.HealthCheckResponse_ServingStatus),
	}
}

// Check implements the health check interface
func (s *HealthServer) Check(ctx context.Context, req *grpc_health_v1.HealthCheckRequest) (*grpc_health_v1.HealthCheckResponse, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()

	service := req.GetService()
	status, ok := s.statuses[service]
	if !ok {
		status = grpc_health_v1.HealthCheckResponse_SERVING
	}

	return &grpc_health_v1.HealthCheckResponse{
		Status: status,
	}, nil
}

// Watch implements streaming health checks
func (s *HealthServer) Watch(req *grpc_health_v1.HealthCheckRequest, stream grpc_health_v1.Health_WatchServer) error {
	service := req.GetService()

	for {
		s.mu.RLock()
		status, ok := s.statuses[service]
		if !ok {
			status = grpc_health_v1.HealthCheckResponse_SERVING
		}
		s.mu.RUnlock()

		if err := stream.Send(&grpc_health_v1.HealthCheckResponse{
			Status: status,
		}); err != nil {
			return err
		}

		select {
		case <-stream.Context().Done():
			return stream.Context().Err()
		}
	}
}

// SetStatus sets the serving status for a service
func (s *HealthServer) SetStatus(service string, status grpc_health_v1.HealthCheckResponse_ServingStatus) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.statuses[service] = status
}

// StartServer starts the gRPC health check server
func StartServer(port int) (*grpc.Server, error) {
	listener, err := net.Listen("tcp", fmt.Sprintf(":%d", port))
	if err != nil {
		return nil, err
	}

	server := grpc.NewServer(
		grpc.MaxRecvMsgSize(100 * 1024 * 1024), // 100MB for large tensors
		grpc.MaxSendMsgSize(100 * 1024 * 1024),
	)

	healthServer := NewHealthServer()
	grpc_health_v1.RegisterHealthServer(server, healthServer)

	go func() {
		if err := server.Serve(listener); err != nil {
			panic(err)
		}
	}()

	return server, nil
}
