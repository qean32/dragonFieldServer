package repository

import (
	"context"
	"errors"
	"fmt"

	"google.golang.org/protobuf/types/known/emptypb"
	"gorm.io/gorm"

	categoryv1 "dragonfieldserver/pkg/api/categoryv1"
	"dragonfieldserver/pkg/model"
)

type CategoryRepository interface {
	CreateCategory(ctx context.Context, req *categoryv1.CreateCategoryRequest) (*categoryv1.Category, error)
	GetCategories(ctx context.Context, req *categoryv1.GetCategoriesRequest) (*categoryv1.GetCategoriesResponse, error)
	DeleteCategory(ctx context.Context, req *categoryv1.DeleteCategoryRequest) (*emptypb.Empty, error)

	CreateSubCategory(ctx context.Context, req *categoryv1.CreateSubCategoryRequest) (*categoryv1.SubCategory, error)
	GetSubCategories(ctx context.Context, req *categoryv1.GetSubCategoriesRequest) (*categoryv1.GetSubCategoriesResponse, error)
	DeleteSubCategory(ctx context.Context, req *categoryv1.DeleteSubCategoryRequest) (*emptypb.Empty, error)
}

var (
	ErrCategoryNotFound    = errors.New("category not found")
	ErrSubCategoryNotFound = errors.New("subcategory not found")
	ErrCategoryHasChildren = errors.New("category has subcategories")
)

type categoryRepository struct {
	db *gorm.DB
}

func NewCategoryRepository(db *gorm.DB) CategoryRepository {
	return &categoryRepository{db: db}
}

var _ CategoryRepository = (*categoryRepository)(nil)

// ---------- Category: Create ----------

func (r *categoryRepository) CreateCategory(ctx context.Context, req *categoryv1.CreateCategoryRequest) (*categoryv1.Category, error) {
	if req == nil || req.GetName() == "" {
		return nil, errors.New("name is required")
	}

	m := &model.Category{Name: req.GetName()}
	if err := r.db.WithContext(ctx).Create(m).Error; err != nil {
		return nil, fmt.Errorf("create category: %w", err)
	}
	return categoryToProto(m), nil
}

// ---------- Category: Get ----------

func (r *categoryRepository) GetCategories(ctx context.Context, req *categoryv1.GetCategoriesRequest) (*categoryv1.GetCategoriesResponse, error) {
	offset := int(req.GetOffset())
	if offset < 0 {
		offset = 0
	}
	limit := int(req.GetLimit())
	if limit <= 0 || limit > 100 {
		limit = 20
	}

	q := r.db.WithContext(ctx).Model(&model.Category{})
	if req.Search != nil && req.GetSearch() != "" {
		q = q.Where("name ILIKE ?", "%"+req.GetSearch()+"%")
	}

	var total int64
	if err := q.Count(&total).Error; err != nil {
		return nil, fmt.Errorf("count categories: %w", err)
	}

	var rows []model.Category
	if err := q.Order("id ASC").Offset(offset).Limit(limit).Find(&rows).Error; err != nil {
		return nil, fmt.Errorf("list categories: %w", err)
	}

	out := make([]*categoryv1.Category, 0, len(rows))
	for i := range rows {
		out = append(out, categoryToProto(&rows[i]))
	}
	return &categoryv1.GetCategoriesResponse{Categories: out, Total: int32(total)}, nil
}

// ---------- Category: Delete ----------

func (r *categoryRepository) DeleteCategory(ctx context.Context, req *categoryv1.DeleteCategoryRequest) (*emptypb.Empty, error) {
	if req.GetId() == 0 {
		return nil, errors.New("id is required")
	}

	// запрет удаления, если есть подкатегории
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

// ---------- SubCategory: Create ----------

func (r *categoryRepository) CreateSubCategory(ctx context.Context, req *categoryv1.CreateSubCategoryRequest) (*categoryv1.SubCategory, error) {
	if req.GetName() == "" {
		return nil, errors.New("name is required")
	}
	if req.GetCategoryId() == 0 {
		return nil, errors.New("category_id is required")
	}

	// проверяем, что родитель существует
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
	return subCategoryToProto(m), nil
}

// ---------- SubCategory: Get ----------

func (r *categoryRepository) GetSubCategories(ctx context.Context, req *categoryv1.GetSubCategoriesRequest) (*categoryv1.GetSubCategoriesResponse, error) {
	offset := int(req.GetOffset())
	if offset < 0 {
		offset = 0
	}
	limit := int(req.GetLimit())
	if limit <= 0 || limit > 100 {
		limit = 20
	}

	q := r.db.WithContext(ctx).Model(&model.SubCategory{})
	if req.CategoryId != nil {
		q = q.Where("category_id = ?", req.GetCategoryId())
	}
	if req.Search != nil && req.GetSearch() != "" {
		q = q.Where("name ILIKE ?", "%"+req.GetSearch()+"%")
	}

	var total int64
	if err := q.Count(&total).Error; err != nil {
		return nil, fmt.Errorf("count subcategories: %w", err)
	}

	var rows []model.SubCategory
	if err := q.Preload("Category").
		Order("id ASC").
		Offset(offset).
		Limit(limit).
		Find(&rows).Error; err != nil {
		return nil, fmt.Errorf("list subcategories: %w", err)
	}

	out := make([]*categoryv1.SubCategory, 0, len(rows))
	for i := range rows {
		out = append(out, subCategoryToProto(&rows[i]))
	}
	return &categoryv1.GetSubCategoriesResponse{SubCategories: out, Total: int32(total)}, nil
}

// ---------- SubCategory: Delete ----------

func (r *categoryRepository) DeleteSubCategory(ctx context.Context, req *categoryv1.DeleteSubCategoryRequest) (*emptypb.Empty, error) {
	if req.GetId() == 0 {
		return nil, errors.New("id is required")
	}

	// запрет удаления, если на подкатегорию ссылаются карточки
	var cnt int64
	if err := r.db.WithContext(ctx).Model(&model.Card{}).
		Where("sub_category_id = ?", req.GetId()).
		Count(&cnt).Error; err != nil {
		return nil, fmt.Errorf("check cards: %w", err)
	}
	if cnt > 0 {
		return nil, errors.New("subcategory is used by cards")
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

func categoryToProto(m *model.Category) *categoryv1.Category {
	if m == nil {
		return nil
	}
	return &categoryv1.Category{Id: int32(m.Id), Name: m.Name}
}

func subCategoryToProto(m *model.SubCategory) *categoryv1.SubCategory {
	if m == nil {
		return nil
	}
	return &categoryv1.SubCategory{
		Id:         int32(m.Id),
		Name:       m.Name,
		CategoryId: int32(m.CategoryId),
		Category:   categoryToProto(m.Category),
	}
}
