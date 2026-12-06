package service

import (
	"context"
	"errors"

	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
	"google.golang.org/protobuf/types/known/emptypb"

	category "dragonfieldserver/gen/api/category"
	"dragonfieldserver/pkg/repository"
)

type CategoryServer struct {
	category.UnimplementedCategoryServiceServer
	repo repository.CategoryRepository
}

func NewCategoryServer(repo repository.CategoryRepository) *CategoryServer {
	return &CategoryServer{repo: repo}
}

func (s *CategoryServer) CreateCategory(ctx context.Context, req *category.CreateCategoryRequest) (*category.Category, error) {
	if req.GetName() == "" {
		return nil, status.Error(codes.InvalidArgument, "name is required")
	}
	out, err := s.repo.CreateCategory(ctx, req)
	if err != nil {
		return nil, mapCategoryError(err)
	}
	return out, nil
}

func (s *CategoryServer) GetCategories(ctx context.Context, req *category.GetCategoriesRequest) (*category.GetCategoriesResponse, error) {
	out, err := s.repo.GetCategories(ctx, req)
	if err != nil {
		return nil, mapCategoryError(err)
	}
	return out, nil
}

func (s *CategoryServer) DeleteCategory(ctx context.Context, req *category.DeleteCategoryRequest) (*emptypb.Empty, error) {
	out, err := s.repo.DeleteCategory(ctx, req)
	if err != nil {
		return nil, mapCategoryError(err)
	}
	return out, nil
}

func (s *CategoryServer) CreateSubCategory(ctx context.Context, req *category.CreateSubCategoryRequest) (*category.SubCategory, error) {
	if req.GetName() == "" || req.GetCategoryId() == 0 {
		return nil, status.Error(codes.InvalidArgument, "name and category_id are required")
	}
	out, err := s.repo.CreateSubCategory(ctx, req)
	if err != nil {
		return nil, mapCategoryError(err)
	}
	return out, nil
}

func (s *CategoryServer) GetSubCategories(ctx context.Context, req *category.GetSubCategoriesRequest) (*category.GetSubCategoriesResponse, error) {
	out, err := s.repo.GetSubCategories(ctx, req)
	if err != nil {
		return nil, mapCategoryError(err)
	}
	return out, nil
}

func (s *CategoryServer) DeleteSubCategory(ctx context.Context, req *category.DeleteSubCategoryRequest) (*emptypb.Empty, error) {
	out, err := s.repo.DeleteSubCategory(ctx, req)
	if err != nil {
		return nil, mapCategoryError(err)
	}
	return out, nil
}

func mapCategoryError(err error) error {
	switch {
	case errors.Is(err, repository.ErrNotFound):
		return status.Error(codes.NotFound, err.Error())
	case errors.Is(err, repository.ErrCategoryHasChildren):
		return status.Error(codes.FailedPrecondition, "category has subcategories")
	case errors.Is(err, repository.ErrSubCategoryInUse):
		return status.Error(codes.FailedPrecondition, "subcategory is in use")
	case errors.Is(err, repository.ErrAlreadyExists):
		return status.Error(codes.AlreadyExists, err.Error())
	case errors.Is(err, repository.ErrReqNil),
		errors.Is(err, repository.ErrRequired):
		return status.Error(codes.InvalidArgument, err.Error())
	default:
		return status.Error(codes.Internal, "internal error")
	}
}
