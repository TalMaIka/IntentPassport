package grpc

import (
	"context"
	"encoding/json"
	"time"

	"github.com/intent-gate/services/dit-store/internal/models"
	"github.com/intent-gate/services/dit-store/internal/store"
	"github.com/rs/zerolog/log"
	"google.golang.org/grpc"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

type DITStoreServer struct {
	store *store.DITStore
	UnimplementedDITStoreServiceServer
}

func NewServer(s *store.DITStore) *grpc.Server {
	srv := grpc.NewServer(
		grpc.UnaryInterceptor(loggingInterceptor),
	)
	RegisterDITStoreServiceServer(srv, &DITStoreServer{store: s})
	return srv
}

func loggingInterceptor(ctx context.Context, req interface{}, info *grpc.UnaryServerInfo, handler grpc.UnaryHandler) (interface{}, error) {
	start := time.Now()
	resp, err := handler(ctx, req)
	duration := time.Since(start)

	log.Debug().
		Str("method", info.FullMethod).
		Dur("duration", duration).
		Err(err).
		Msg("gRPC request")

	return resp, err
}

func (s *DITStoreServer) GetDIT(ctx context.Context, req *GetDITRequest) (*GetDITResponse, error) {
	dit, err := s.store.Get(ctx, req.Did)
	if err != nil {
		return nil, status.Errorf(codes.NotFound, "DIT not found: %s", req.Did)
	}

	ditJSON, _ := json.Marshal(dit)
	return &GetDITResponse{Dit: string(ditJSON)}, nil
}

func (s *DITStoreServer) CreateDIT(ctx context.Context, req *CreateDITRequest) (*CreateDITResponse, error) {
	var dit models.DigitalIdentityTwin
	if err := json.Unmarshal([]byte(req.Dit), &dit); err != nil {
		return nil, status.Errorf(codes.InvalidArgument, "Invalid DIT: %v", err)
	}

	if err := s.store.Create(ctx, &dit); err != nil {
		return nil, status.Errorf(codes.Internal, "Failed to create DIT: %v", err)
	}

	return &CreateDITResponse{Did: dit.DID}, nil
}

func (s *DITStoreServer) UpdateDIT(ctx context.Context, req *UpdateDITRequest) (*UpdateDITResponse, error) {
	var dit models.DigitalIdentityTwin
	if err := json.Unmarshal([]byte(req.Dit), &dit); err != nil {
		return nil, status.Errorf(codes.InvalidArgument, "Invalid DIT: %v", err)
	}

	if err := s.store.Update(ctx, &dit); err != nil {
		return nil, status.Errorf(codes.Internal, "Failed to update DIT: %v", err)
	}

	return &UpdateDITResponse{Success: true}, nil
}

func (s *DITStoreServer) DeleteDIT(ctx context.Context, req *DeleteDITRequest) (*DeleteDITResponse, error) {
	if err := s.store.Delete(ctx, req.Did); err != nil {
		return nil, status.Errorf(codes.Internal, "Failed to delete DIT: %v", err)
	}

	return &DeleteDITResponse{Success: true}, nil
}

func (s *DITStoreServer) ListDITs(ctx context.Context, req *ListDITsRequest) (*ListDITsResponse, error) {
	filter := &models.DITFilter{
		Type:   req.Type,
		Limit:  int(req.Limit),
		Offset: int(req.Offset),
	}

	dits, err := s.store.List(ctx, filter)
	if err != nil {
		return nil, status.Errorf(codes.Internal, "Failed to list DITs: %v", err)
	}

	var ditJSONs []string
	for _, dit := range dits {
		ditJSON, _ := json.Marshal(dit)
		ditJSONs = append(ditJSONs, string(ditJSON))
	}

	return &ListDITsResponse{Dits: ditJSONs}, nil
}

func (s *DITStoreServer) AddAction(ctx context.Context, req *AddActionRequest) (*AddActionResponse, error) {
	var action models.Action
	if err := json.Unmarshal([]byte(req.Action), &action); err != nil {
		return nil, status.Errorf(codes.InvalidArgument, "Invalid action: %v", err)
	}

	if err := s.store.AddAction(ctx, req.Did, &action); err != nil {
		return nil, status.Errorf(codes.Internal, "Failed to add action: %v", err)
	}

	return &AddActionResponse{Success: true}, nil
}

func (s *DITStoreServer) StoreAttestation(ctx context.Context, req *StoreAttestationRequest) (*StoreAttestationResponse, error) {
	var att models.StoredAttestation
	if err := json.Unmarshal([]byte(req.Attestation), &att); err != nil {
		return nil, status.Errorf(codes.InvalidArgument, "Invalid attestation: %v", err)
	}

	if err := s.store.StoreAttestation(ctx, &att); err != nil {
		return nil, status.Errorf(codes.Internal, "Failed to store attestation: %v", err)
	}

	return &StoreAttestationResponse{Success: true}, nil
}

func (s *DITStoreServer) GetAttestation(ctx context.Context, req *GetAttestationRequest) (*GetAttestationResponse, error) {
	att, err := s.store.GetAttestation(ctx, req.Id)
	if err != nil {
		return nil, status.Errorf(codes.NotFound, "Attestation not found: %s", req.Id)
	}

	attJSON, _ := json.Marshal(att)
	return &GetAttestationResponse{Attestation: string(attJSON)}, nil
}

func (s *DITStoreServer) RevokeAttestation(ctx context.Context, req *RevokeAttestationRequest) (*RevokeAttestationResponse, error) {
	if err := s.store.RevokeAttestation(ctx, req.Id, req.Reason); err != nil {
		return nil, status.Errorf(codes.Internal, "Failed to revoke attestation: %v", err)
	}

	return &RevokeAttestationResponse{Success: true}, nil
}
