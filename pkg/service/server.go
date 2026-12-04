package service

import (
	"context"

	item "dragonfieldserver/pkg/api"
	"dragonfieldserver/pkg/repository"
)

type GRPCServer struct {
	item.UnimplementedItemServiceServer
	repo repository.ItemRepository
}

func NewGRPCServer(repo repository.ItemRepository) *GRPCServer {
	return &GRPCServer{repo: repo}
}

func (s *GRPCServer) CreateItem(ctx context.Context, req *item.CreateItemRequest) (*item.Item, error) {
	return s.repo.CreateItem(ctx, req)
}

func (s *GRPCServer) GetItem(ctx context.Context, req *item.GetItemRequest) (*item.Item, error) {
	return s.repo.GetItem(ctx, req)
}

func (s *GRPCServer) GetItems(ctx context.Context, req *item.GetItemsRequest) (*item.GetItemsResponse, error) {
	return s.repo.GetItems(ctx, req)
}

func (s *GRPCServer) UpdateItem(ctx context.Context, req *item.UpdateItemRequest) (*item.Item, error) {
	return s.repo.UpdateItem(ctx, req)
}

func (s *GRPCServer) DeleteItem(ctx context.Context, req *item.DeleteItemRequest) (*item.Item, error) {
	return s.repo.DeleteItem(ctx, req)
}
