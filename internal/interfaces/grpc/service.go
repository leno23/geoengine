package grpc

import (
	"context"
	"fmt"

	pb "github.com/yourcompany/geoengine/proto"
	"github.com/yourcompany/geoengine/internal/domain"
)

type SpatialService struct {
	pb.UnimplementedSpatialServiceServer
	repo  domain.SpatialRepository
	index domain.IndexEngine
}

func NewSpatialService(repo domain.SpatialRepository, index domain.IndexEngine) *SpatialService {
	return &SpatialService{repo: repo, index: index}
}

func (s *SpatialService) Persist(ctx context.Context, req *pb.PersistRequest) (*pb.PersistResponse, error) {
	if req.Entity == nil {
		return nil, fmt.Errorf("entity required")
	}

	entity := &domain.SpatialEntity{
		ID:        req.Entity.Id,
		Dataset:   req.Entity.Dataset,
		Latitude:  req.Entity.Coordinate.Latitude,
		Longitude: req.Entity.Coordinate.Longitude,
	}

	if err := s.repo.Persist(ctx, entity); err != nil {
		return &pb.PersistResponse{Success: false, Message: err.Error()}, nil
	}

	s.index.Insert(entity)
	return &pb.PersistResponse{Success: true, Message: "ok"}, nil
}

func (s *SpatialService) Retrieve(ctx context.Context, req *pb.RetrieveRequest) (*pb.RetrieveResponse, error) {
	entity, err := s.repo.Retrieve(ctx, req.Id)
	if err != nil {
		return &pb.RetrieveResponse{Found: false}, nil
	}

	return &pb.RetrieveResponse{
		Found: true,
		Entity: &pb.SpatialEntity{
			Id:      entity.ID,
			Dataset: entity.Dataset,
			Coordinate: &pb.Coordinate{
				Latitude:  entity.Latitude,
				Longitude: entity.Longitude,
			},
		},
	}, nil
}

func (s *SpatialService) ScanNearby(ctx context.Context, req *pb.ScanNearbyRequest) (*pb.ScanNearbyResponse, error) {
	entities, err := s.repo.ScanNearby(ctx, req.Center.Latitude, req.Center.Longitude, req.RadiusKm, int(req.Limit))
	if err != nil {
		return nil, err
	}

	result := &pb.ScanNearbyResponse{Total: int32(len(entities))}
	for _, e := range entities {
		result.Entities = append(result.Entities, &pb.SpatialEntity{
			Id: e.ID, Dataset: e.Dataset,
			Coordinate: &pb.Coordinate{Latitude: e.Latitude, Longitude: e.Longitude},
		})
	}
	return result, nil
}
