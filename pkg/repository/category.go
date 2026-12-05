package repository

import (
	"context"
	"errors"
	"fmt"

	"google.golang.org/protobuf/types/known/emptypb"
	"gorm.io/gorm"

	category "dragonfieldserver/gen/api/category"
	"dragonfieldserver/pkg/model"
)

type CategoryRepository interface {
	CreateCategory(ctx context.Context, req *category.CreateCategoryRequest) (*category.Category, error)
	GetCategories(ctx context.Context, req *category.GetCategoriesRequest) (*category.GetCategoriesResponse, error)
	DeleteCategory(ctx context.Context, req *category.DeleteCategoryRequest) (*emptypb.Empty, error)

	CreateSubCategory(ctx context.Context, req *category.CreateSubCategoryRequest) (*category.SubCategory, error)
	GetSubCategories(ctx context.Context, req *category.GetSubCategoriesRequest) (*category.GetSubCategoriesResponse, error)
	DeleteSubCategory(ctx context.Context, req *category.DeleteSubCategoryRequest) (*emptypb.Empty, error)
}

var (
	ErrCategoryNotFound    = errors.New("category not found")
	ErrSubCategoryNotFound = errors.New("subcategory not found")
	ErrCategoryHasChildren = errors.New("category has subcategories")
	ErrSubCategoryInUse    = errors.New("subcategory is used by cards")
)

type categoryRepository struct {
	db *gorm.DB
}

func NewCategoryRepository(db *gorm.DB) CategoryRepository {
	return &categoryRepository{db: db}
}

var _ CategoryRepository = (*categoryRepository)(nil)

// ---------- Category: Create ----------

func (r *categoryRepository) CreateCategory(ctx context.Context, req *category.CreateCategoryRequest) (*category.Category, error) {
	if req == nil || req.GetName() == "" {
		return nil, errors.New("name is required")
	}

	m := &model.Category{Name: req.GetName()}
	if err := r.db.WithContext(ctx).Create(m).Error; err != nil {
		return nil, fmt.Errorf("create category: %w", err)
	}
	return categoryToProto(m), nil
}

func (r *categoryRepository) GetCategories(ctx context.Context, req *category.GetCategoriesRequest) (*category.GetCategoriesResponse, error) {
	var rows []model.Category
	if err := r.db.WithContext(ctx).
		Order("id ASC").
		Find(&rows).Error; err != nil {
		return nil, fmt.Errorf("list categories: %w", err)
	}

	out := make([]*category.Category, 0, len(rows))
	for i := range rows {
		out = append(out, categoryToProto(&rows[i]))
	}
	return &category.GetCategoriesResponse{Categories: out}, nil
}

func (r *categoryRepository) DeleteCategory(ctx context.Context, req *category.DeleteCategoryRequest) (*emptypb.Empty, error) {
	if req == nil || req.GetId() == 0 {
		return nil, errors.New("id is required")
	}

	var cnt int64
	if err := r.db.WithContext(ctx).Model(&model.SubCategory{}).
		Where("category_id = ?", req.GetId()).
		Count(&cnt).Error; err != nil {
		return nil, fmt.Errorf("check subcategories: %w", err)
	}
	if cnt > 0 {
		return nil, ErrCategoryHasChildren
	}

	res := r.db.WithContext(ctx).Delete(&model.Category{}, req.GetId())
	if res.Error != nil {
		return nil, fmt.Errorf("delete category: %w", res.Error)
	}
	if res.RowsAffected == 0 {
		return nil, ErrCategoryNotFound
	}
	return &emptypb.Empty{}, nil
}

func (r *categoryRepository) CreateSubCategory(ctx context.Context, req *category.CreateSubCategoryRequest) (*category.SubCategory, error) {
	if req == nil || req.GetName() == "" {
		return nil, errors.New("name is required")
	}
	if req.GetCategoryId() == 0 {
		return nil, errors.New("category_id is required")
	}

	var parent model.Category
	if err := r.db.WithContext(ctx).First(&parent, req.GetCategoryId()).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, ErrCategoryNotFound
		}
		return nil, fmt.Errorf("check category: %w", err)
	}

	m := &model.SubCategory{
		Name:       req.GetName(),
		CategoryId: int(req.GetCategoryId()),
	}
	if err := r.db.WithContext(ctx).Create(m).Error; err != nil {
		return nil, fmt.Errorf("create subcategory: %w", err)
	}

	if err := r.db.WithContext(ctx).Preload("Category").First(m, m.Id).Error; err != nil {
		return nil, fmt.Errorf("reload subcategory %d: %w", m.Id, err)
	}
	return subCategoryToProto(m), nil
}

func (r *categoryRepository) GetSubCategories(ctx context.Context, req *category.GetSubCategoriesRequest) (*category.GetSubCategoriesResponse, error) {
	if req == nil {
		return nil, errors.New("request is nil")
	}

	q := r.db.WithContext(ctx).Model(&model.SubCategory{})
	if req.CategoryId != nil {
		q = q.Where("category_id = ?", req.GetCategoryId())
	}

	var rows []model.SubCategory
	if err := q.Preload("Category").
		Order("id ASC").
		Find(&rows).Error; err != nil {
		return nil, fmt.Errorf("list subcategories: %w", err)
	}

	out := make([]*category.SubCategory, 0, len(rows))
	for i := range rows {
		out = append(out, subCategoryToProto(&rows[i]))
	}
	return &category.GetSubCategoriesResponse{SubCategories: out}, nil
}

func (r *categoryRepository) DeleteSubCategory(ctx context.Context, req *category.DeleteSubCategoryRequest) (*emptypb.Empty, error) {
	if req == nil || req.GetId() == 0 {
		return nil, errors.New("id is required")
	}

	var cnt int64
	if err := r.db.WithContext(ctx).Model(&model.Card{}).
		Where("sub_category_id = ?", req.GetId()).
		Count(&cnt).Error; err != nil {
		return nil, fmt.Errorf("check cards: %w", err)
	}
	if cnt > 0 {
		return nil, ErrSubCategoryInUse
	}

	res := r.db.WithContext(ctx).Delete(&model.SubCategory{}, req.GetId())
	if res.Error != nil {
		return nil, fmt.Errorf("delete subcategory: %w", res.Error)
	}
	if res.RowsAffected == 0 {
		return nil, ErrSubCategoryNotFound
	}
	return &emptypb.Empty{}, nil
}

func categoryToProto(m *model.Category) *category.Category {
	if m == nil {
		return nil
	}
	return &category.Category{Id: int32(m.Id), Name: m.Name}
}

func subCategoryToProto(m *model.SubCategory) *category.SubCategory {
	if m == nil {
		return nil
	}
	return &category.SubCategory{
		Id:         int32(m.Id),
		Name:       m.Name,
		CategoryId: int32(m.CategoryId),
		Category:   categoryToProto(m.Category),
	}
}
