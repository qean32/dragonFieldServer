package service

import (
	"context"
	"errors"

	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"

	item "dragonfieldserver/pkg/api"
	"dragonfieldserver/pkg/repository"
)

type GRPCServer struct {
	itemRepo repository.ItemRepository
	item.UnimplementedItemServiceServer
}

func NewGRPCServer(repo repository.ItemRepository) *GRPCServer {
	return &GRPCServer{itemRepo: repo}
}

// compile-time assertion: реализуем ли мы интерфейс
var _ item.ItemServiceServer = (*GRPCServer)(nil)

func (s *GRPCServer) CreateItem(ctx context.Context, req *item.CreateItemRequest) (*item.Item, error) {
	out, err := s.itemRepo.CreateItem(ctx, req)
	if err != nil {
		return nil, mapErr(err)
	}
	return out, nil
}

func (s *GRPCServer) GetItem(ctx context.Context, req *item.GetItemRequest) (*item.Item, error) {
	out, err := s.itemRepo.GetItem(ctx, req)
	if err != nil {
		return nil, mapErr(err)
	}
	return out, nil
}

func (s *GRPCServer) GetItems(ctx context.Context, req *item.GetItemsRequest) (*item.GetItemsResponse, error) {
	out, err := s.itemRepo.GetItems(ctx, req)
	if err != nil {
		return nil, mapErr(err)
	}
	return out, nil
}

func (s *GRPCServer) UpdateItem(ctx context.Context, req *item.UpdateItemRequest) (*item.Item, error) {
	out, err := s.itemRepo.UpdateItem(ctx, req)
	if err != nil {
		return nil, mapErr(err)
	}
	return out, nil
}

func (s *GRPCServer) DeleteItem(ctx context.Context, req *item.DeleteItemRequest) (*item.Item, error) {
	out, err := s.itemRepo.DeleteItem(ctx, req)
	if err != nil {
		return nil, mapErr(err)
	}
	return out, nil
}

func mapErr(err error) error {
	switch {
	case errors.Is(err, repository.ErrItemNotFound):
		return status.Error(codes.NotFound, err.Error())
	case errors.Is(err, context.Canceled):
		return status.Error(codes.Canceled, err.Error())
	case errors.Is(err, context.DeadlineExceeded):
		return status.Error(codes.DeadlineExceeded, err.Error())
	default:
		return status.Error(codes.Internal, err.Error())
	}
}
