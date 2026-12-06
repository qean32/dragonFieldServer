package repository

import (
	"context"
	"errors"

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

type categoryRepository struct {
	db *gorm.DB
}

func NewCategoryRepository(db *gorm.DB) CategoryRepository {
	return &categoryRepository{db: db}
}

var _ CategoryRepository = (*categoryRepository)(nil)

func (r *categoryRepository) CreateCategory(ctx context.Context, req *category.CreateCategoryRequest) (*category.Category, error) {
	if req == nil {
		return nil, ErrReqNil
	}
	if req.GetName() == "" {
		return nil, Requiredf("name")
	}

	m := &model.Category{Name: req.GetName()}
	if err := r.db.WithContext(ctx).Create(m).Error; err != nil {
		if errors.Is(err, gorm.ErrDuplicatedKey) {
			return nil, AlreadyExistsf("category %q", req.GetName())
		}
		return nil, Wrap(err, "create category")
	}
	return categoryToProto(m), nil
}

func (r *categoryRepository) GetCategories(ctx context.Context, req *category.GetCategoriesRequest) (*category.GetCategoriesResponse, error) {
	if req == nil {
		return nil, ErrReqNil
	}

	var rows []model.Category
	if err := r.db.WithContext(ctx).
		Order("id ASC").
		Find(&rows).Error; err != nil {
		return nil, Wrap(err, "list categories")
	}

	out := make([]*category.Category, 0, len(rows))
	for i := range rows {
		out = append(out, categoryToProto(&rows[i]))
	}
	return &category.GetCategoriesResponse{Categories: out}, nil
}

func (r *categoryRepository) DeleteCategory(ctx context.Context, req *category.DeleteCategoryRequest) (*emptypb.Empty, error) {
	if req == nil {
		return nil, ErrReqNil
	}
	if req.GetId() == 0 {
		return nil, Requiredf("id")
	}

	var cnt int64
	if err := r.db.WithContext(ctx).Model(&model.SubCategory{}).
		Where("category_id = ?", req.GetId()).
		Count(&cnt).Error; err != nil {
		return nil, Wrap(err, "check subcategories")
	}
	if cnt > 0 {
		return nil, ErrCategoryHasChildren
	}

	res := r.db.WithContext(ctx).Delete(&model.Category{}, req.GetId())
	if res.Error != nil {
		return nil, Wrap(res.Error, "delete category")
	}
	if res.RowsAffected == 0 {
		return nil, NotFoundf("category %d", req.GetId())
	}
	return &emptypb.Empty{}, nil
}

func (r *categoryRepository) CreateSubCategory(ctx context.Context, req *category.CreateSubCategoryRequest) (*category.SubCategory, error) {
	if req == nil {
		return nil, ErrReqNil
	}
	if req.GetName() == "" {
		return nil, Requiredf("name")
	}
	if req.GetCategoryId() == 0 {
		return nil, Requiredf("category_id")
	}

	var parent model.Category
	if err := r.db.WithContext(ctx).First(&parent, req.GetCategoryId()).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, NotFoundf("category %d", req.GetCategoryId())
		}
		return nil, Wrap(err, "check category")
	}

	m := &model.SubCategory{
		Name:       req.GetName(),
		CategoryId: int(req.GetCategoryId()),
	}
	if err := r.db.WithContext(ctx).Create(m).Error; err != nil {
		if errors.Is(err, gorm.ErrDuplicatedKey) {
			return nil, AlreadyExistsf("subcategory %q", req.GetName())
		}
		return nil, Wrap(err, "create subcategory")
	}

	if err := r.db.WithContext(ctx).Preload("Category").First(m, m.Id).Error; err != nil {
		return nil, Wrap(err, "reload subcategory %d", m.Id)
	}
	return subCategoryToProto(m), nil
}

func (r *categoryRepository) GetSubCategories(ctx context.Context, req *category.GetSubCategoriesRequest) (*category.GetSubCategoriesResponse, error) {
	if req == nil {
		return nil, ErrReqNil
	}

	q := r.db.WithContext(ctx).Model(&model.SubCategory{})
	if req.CategoryId != nil {
		q = q.Where("category_id = ?", req.GetCategoryId())
	}

	var rows []model.SubCategory
	if err := q.Preload("Category").
		Order("id ASC").
		Find(&rows).Error; err != nil {
		return nil, Wrap(err, "list subcategories")
	}

	out := make([]*category.SubCategory, 0, len(rows))
	for i := range rows {
		out = append(out, subCategoryToProto(&rows[i]))
	}
	return &category.GetSubCategoriesResponse{SubCategories: out}, nil
}

func (r *categoryRepository) DeleteSubCategory(ctx context.Context, req *category.DeleteSubCategoryRequest) (*emptypb.Empty, error) {
	if req == nil {
		return nil, ErrReqNil
	}
	if req.GetId() == 0 {
		return nil, Requiredf("id")
	}

	var cnt int64
	if err := r.db.WithContext(ctx).Model(&model.Card{}).
		Where("sub_category_id = ?", req.GetId()).
		Count(&cnt).Error; err != nil {
		return nil, Wrap(err, "check cards")
	}
	if cnt > 0 {
		return nil, ErrSubCategoryInUse
	}

	res := r.db.WithContext(ctx).Delete(&model.SubCategory{}, req.GetId())
	if res.Error != nil {
		return nil, Wrap(res.Error, "delete subcategory")
	}
	if res.RowsAffected == 0 {
		return nil, NotFoundf("subcategory %d", req.GetId())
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
