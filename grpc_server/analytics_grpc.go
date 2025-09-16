package grpcserver

import (
	"context"
	"log"
	"net"
	pb "shopflow/analitycs/proto"
	service "shopflow/analitycs/services"
	_ "time"

	"google.golang.org/grpc"
)

type AnalyticsServer struct {
	pb.UnimplementedAnalyticsServiceServer
	eventService *service.EventService
}

func NewServer(eventService *service.EventService) *AnalyticsServer {
	return &AnalyticsServer{eventService: eventService}
}

func (s *AnalyticsServer) GetEventCount(ctx context.Context, req *pb.GetEventCountRequest) (*pb.GetEventCountResponse, error) {
	since := req.Since.AsTime()
	count, err := s.eventService.GetEventCount(req.Type, since.Unix())
	if err != nil {
		return nil, err
	}
	return &pb.GetEventCountResponse{Count: count}, nil
}

func StartGRPCServer(srv *AnalyticsServer) {
	lis, err := net.Listen("tcp", ":50051")
	if err != nil {
		log.Fatalf("Failed to listen: %v", err)
	}

	grpcServer := grpc.NewServer()
	pb.RegisterAnalyticsServiceServer(grpcServer, srv)

	log.Println("gRPC server running on :50051")
	if err := grpcServer.Serve(lis); err != nil {
		log.Fatalf("Failed to serve: %v", err)
	}
}
