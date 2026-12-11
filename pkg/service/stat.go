package service

import (
	"context"
	"errors"

	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
	"google.golang.org/protobuf/types/known/emptypb"

	stat "dfserver/gen/api/stat"
	"dfserver/pkg/repository"
)

type StatServer struct {
	stat.UnimplementedStatServiceServer
	repo repository.StatRepository
}

func NewStatServer(repo repository.StatRepository) *StatServer {
	return &StatServer{repo: repo}
}

func (s *StatServer) CreateStat(ctx context.Context, req *stat.CreateStatRequest) (*stat.Stat, error) {
	if req == nil || req.GetName() == "" {
		return nil, status.Error(codes.InvalidArgument, "name required")
	}

	out, err := s.repo.CreateStat(ctx, req)
	if err != nil {
		return nil, statError(err)
	}
	if out == nil {
		return nil, status.Error(codes.Internal, "empty stat response")
	}
	return out, nil
}

func (s *StatServer) GetStat(ctx context.Context, req *stat.GetStatRequest) (*stat.Stat, error) {
	if req == nil || req.GetId() == 0 {
		return nil, status.Error(codes.InvalidArgument, "id required")
	}

	out, err := s.repo.GetStat(ctx, req)
	if err != nil {
		return nil, statError(err)
	}
	if out == nil {
		return nil, status.Error(codes.NotFound, "stat not found")
	}
	return out, nil
}

func (s *StatServer) GetStats(ctx context.Context, req *stat.GetStatsRequest) (*stat.GetStatsResponse, error) {
	if req == nil {
		req = &stat.GetStatsRequest{}
	}

	out, err := s.repo.GetStats(ctx, req)
	if err != nil {
		return nil, statError(err)
	}
	if out == nil {
		return nil, status.Error(codes.Internal, "empty stats response")
	}
	return out, nil
}

func (s *StatServer) UpdateStat(ctx context.Context, req *stat.UpdateStatRequest) (*stat.Stat, error) {
	if req == nil || req.GetId() == 0 {
		return nil, status.Error(codes.InvalidArgument, "id required")
	}

	out, err := s.repo.UpdateStat(ctx, req)
	if err != nil {
		return nil, statError(err)
	}
	if out == nil {
		return nil, status.Error(codes.Internal, "empty stat response")
	}
	return out, nil
}

func (s *StatServer) DeleteStat(ctx context.Context, req *stat.DeleteStatRequest) (*emptypb.Empty, error) {
	if req == nil || req.GetId() == 0 {
		return nil, status.Error(codes.InvalidArgument, "id required")
	}

	out, err := s.repo.DeleteStat(ctx, req)
	if err != nil {
		return nil, statError(err)
	}
	if out == nil {
		out = &emptypb.Empty{}
	}
	return out, nil
}

func (s *StatServer) CreateStatKit(ctx context.Context, req *stat.CreateStatKitRequest) (*stat.StatKit, error) {
	if req == nil || req.GetName() == "" {
		return nil, status.Error(codes.InvalidArgument, "name required")
	}

	out, err := s.repo.CreateStatKit(ctx, req)
	if err != nil {
		return nil, statError(err)
	}
	if out == nil {
		return nil, status.Error(codes.Internal, "empty stat kit response")
	}
	return out, nil
}

func (s *StatServer) GetStatKit(ctx context.Context, req *stat.GetStatKitRequest) (*stat.StatKit, error) {
	if req == nil || req.GetId() == 0 {
		return nil, status.Error(codes.InvalidArgument, "id required")
	}

	out, err := s.repo.GetStatKit(ctx, req)
	if err != nil {
		return nil, statError(err)
	}
	if out == nil {
		return nil, status.Error(codes.NotFound, "stat kit not found")
	}
	return out, nil
}

func (s *StatServer) GetStatKits(ctx context.Context, req *stat.GetStatKitsRequest) (*stat.GetStatKitsResponse, error) {
	if req == nil {
		req = &stat.GetStatKitsRequest{}
	}

	out, err := s.repo.GetStatKits(ctx, req)
	if err != nil {
		return nil, statError(err)
	}
	if out == nil {
		return nil, status.Error(codes.Internal, "empty stat kits response")
	}
	return out, nil
}

func (s *StatServer) UpdateStatKit(ctx context.Context, req *stat.UpdateStatKitRequest) (*stat.StatKit, error) {
	if req == nil || req.GetId() == 0 {
		return nil, status.Error(codes.InvalidArgument, "id required")
	}

	out, err := s.repo.UpdateStatKit(ctx, req)
	if err != nil {
		return nil, statError(err)
	}
	if out == nil {
		return nil, status.Error(codes.Internal, "empty stat kit response")
	}
	return out, nil
}

func (s *StatServer) DeleteStatKit(ctx context.Context, req *stat.DeleteStatKitRequest) (*emptypb.Empty, error) {
	if req == nil || req.GetId() == 0 {
		return nil, status.Error(codes.InvalidArgument, "id required")
	}

	out, err := s.repo.DeleteStatKit(ctx, req)
	if err != nil {
		return nil, statError(err)
	}
	if out == nil {
		out = &emptypb.Empty{}
	}
	return out, nil
}

func statError(err error) error {
	if err == nil {
		return nil
	}
	if _, ok := status.FromError(err); ok {
		if st, _ := status.FromError(err); st.Code() != codes.Unknown {
			return err
		}
	}

	switch {
	case errors.Is(err, repository.ErrNotFound):
		return status.Error(codes.NotFound, err.Error())
	case errors.Is(err, repository.ErrAlreadyExists):
		return status.Error(codes.AlreadyExists, err.Error())
	case errors.Is(err, repository.ErrReqNil),
		errors.Is(err, repository.ErrRequired):
		return status.Error(codes.InvalidArgument, err.Error())
	case errors.Is(err, context.Canceled):
		return status.Error(codes.Canceled, "request canceled")
	case errors.Is(err, context.DeadlineExceeded):
		return status.Error(codes.DeadlineExceeded, "deadline exceeded")
	default:
		return status.Error(codes.Internal, "internal error")
	}
}