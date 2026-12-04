package service

import (
	"context"
	"errors"

	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
	"google.golang.org/protobuf/types/known/emptypb"

	categoryv1 "dragonfieldserver/pkg/api/categoryv1"
	"dragonfieldserver/pkg/repository"
)

type CategoryServer struct {
	categoryv1.UnimplementedCategoryServiceServer
	repo repository.CategoryRepository
}

func NewCategoryServer(repo repository.CategoryRepository) *CategoryServer {
	return &CategoryServer{repo: repo}
}

func (s *CategoryServer) CreateCategory(ctx context.Context, req *categoryv1.CreateCategoryRequest) (*categoryv1.Category, error) {
	if req.GetName() == "" {
		return nil, status.Error(codes.InvalidArgument, "name is required")
	}
	return s.repo.CreateCategory(ctx, req)
}

func (s *CategoryServer) GetCategories(ctx context.Context, req *categoryv1.GetCategoriesRequest) (*categoryv1.GetCategoriesResponse, error) {
	return s.repo.GetCategories(ctx, req)
}

func (s *CategoryServer) DeleteCategory(ctx context.Context, req *categoryv1.DeleteCategoryRequest) (*emptypb.Empty, error) {
	out, err := s.repo.DeleteCategory(ctx, req)
	if err != nil {
		return nil, mapCategoryError(err)
	}
	return out, nil
}

func (s *CategoryServer) CreateSubCategory(ctx context.Context, req *categoryv1.CreateSubCategoryRequest) (*categoryv1.SubCategory, error) {
	if req.GetName() == "" || req.GetCategoryId() == 0 {
		return nil, status.Error(codes.InvalidArgument, "name and category_id are required")
	}
	out, err := s.repo.CreateSubCategory(ctx, req)
	if err != nil {
		return nil, mapCategoryError(err)
	}
	return out, nil
}

func (s *CategoryServer) GetSubCategories(ctx context.Context, req *categoryv1.GetSubCategoriesRequest) (*categoryv1.GetSubCategoriesResponse, error) {
	return s.repo.GetSubCategories(ctx, req)
}

func (s *CategoryServer) DeleteSubCategory(ctx context.Context, req *categoryv1.DeleteSubCategoryRequest) (*emptypb.Empty, error) {
	out, err := s.repo.DeleteSubCategory(ctx, req)
	if err != nil {
		return nil, mapCategoryError(err)
	}
	return out, nil
}

func mapCategoryError(err error) error {
	switch {
	case errors.Is(err, repository.ErrCategoryNotFound):
		return status.Error(codes.NotFound, "category not found")
	case errors.Is(err, repository.ErrSubCategoryNotFound):
		return status.Error(codes.NotFound, "subcategory not found")
	case errors.Is(err, repository.ErrCategoryHasChildren):
		return status.Error(codes.FailedPrecondition, "category has subcategories")
	default:
		return status.Error(codes.Internal, err.Error())
	}
}
