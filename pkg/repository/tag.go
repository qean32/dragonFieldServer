package repository

import (
	"context"
	"errors"
	"fmt"

	"google.golang.org/protobuf/types/known/emptypb"
	"gorm.io/gorm"

	tagv1 "dragonfieldserver/pkg/api/tagv1"
	"dragonfieldserver/pkg/model"
)

type TagRepository interface {
	CreateTag(context.Context, *tagv1.CreateTagRequest) (*tagv1.Tag, error)
	GetTags(context.Context, *tagv1.GetTagsRequest) (*tagv1.GetTagsResponse, error)
	DeleteTag(context.Context, *tagv1.DeleteTagRequest) (*emptypb.Empty, error)
}

var ErrTagNotFound = errors.New("tag not found")

type tagRepository struct {
	db *gorm.DB
}

func NewTagRepository(db *gorm.DB) TagRepository {
	return &tagRepository{db: db}
}

var _ TagRepository = (*tagRepository)(nil)

// ---------- CreateTag ----------

func (r *tagRepository) CreateTag(ctx context.Context, req *tagv1.CreateTagRequest) (*tagv1.Tag, error) {
	if req == nil {
		return nil, errors.New("request is nil")
	}
	if req.GetName() == "" {
		return nil, errors.New("tag name is required")
	}

	m := &model.Tag{Name: req.GetName()}
	if err := r.db.WithContext(ctx).Create(m).Error; err != nil {
		// uniqueIndex на name — ловим конфликт
		if errors.Is(err, gorm.ErrDuplicatedKey) {
			return nil, fmt.Errorf("tag %q already exists: %w", req.GetName(), err)
		}
		return nil, fmt.Errorf("create tag: %w", err)
	}

	return tagToProto(m), nil
}

// ---------- GetTags ----------

func (r *tagRepository) GetTags(ctx context.Context, req *tagv1.GetTagsRequest) (*tagv1.GetTagsResponse, error) {
	if req == nil {
		return nil, errors.New("request is nil")
	}

	offset := int(req.GetOffset())
	if offset < 0 {
		offset = 0
	}
	limit := int(req.GetLimit())
	if limit <= 0 || limit > 100 {
		limit = 20
	}

	q := r.db.WithContext(ctx).Model(&model.Tag{})
	if req.Search != nil && req.GetSearch() != "" {
		q = q.Where("name ILIKE ?", "%"+req.GetSearch()+"%")
	}

	var total int64
	if err := q.Count(&total).Error; err != nil {
		return nil, fmt.Errorf("count tags: %w", err)
	}

	var rows []model.Tag
	if err := q.Order("id ASC").
		Offset(offset).
		Limit(limit).
		Find(&rows).Error; err != nil {
		return nil, fmt.Errorf("list tags: %w", err)
	}

	out := make([]*tagv1.Tag, 0, len(rows))
	for i := range rows {
		out = append(out, tagToProto(&rows[i]))
	}

	return &tagv1.GetTagsResponse{
		Tags:  out,
		Total: int32(total),
	}, nil
}

// ---------- DeleteTag ----------

func (r *tagRepository) DeleteTag(ctx context.Context, req *tagv1.DeleteTagRequest) (*emptypb.Empty, error) {
	if req == nil {
		return nil, errors.New("request is nil")
	}
	if req.GetId() == 0 {
		return nil, errors.New("tag id is required")
	}

	// NB: card_tags (many2many) очистится каскадно, если в модели
	// constraint:OnDelete:CASCADE — иначе связи останутся «висеть».
	res := r.db.WithContext(ctx).Delete(&model.Tag{}, req.GetId())
	if res.Error != nil {
		return nil, fmt.Errorf("delete tag %d: %w", req.GetId(), res.Error)
	}
	if res.RowsAffected == 0 {
		return nil, ErrTagNotFound
	}

	return &emptypb.Empty{}, nil
}

func tagToProto(m *model.Tag) *tagv1.Tag {
	if m == nil {
		return nil
	}
	return &tagv1.Tag{Id: int32(m.Id), Name: m.Name}
}
