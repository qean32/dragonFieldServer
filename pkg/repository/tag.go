package repository

import (
	"context"
	"errors"
	"fmt"

	"google.golang.org/protobuf/types/known/emptypb"
	"gorm.io/gorm"

	tag "dragonfieldserver/gen/api/tag"
	"dragonfieldserver/pkg/model"
)

type TagRepository interface {
	CreateTag(context.Context, *tag.CreateTagRequest) (*tag.Tag, error)
	GetTags(context.Context, *tag.GetTagsRequest) (*tag.GetTagsResponse, error)
	DeleteTag(context.Context, *tag.DeleteTagRequest) (*emptypb.Empty, error)
}

var ErrTagNotFound = errors.New("tag not found")

type tagRepository struct {
	db *gorm.DB
}

func NewTagRepository(db *gorm.DB) TagRepository {
	return &tagRepository{db: db}
}

var _ TagRepository = (*tagRepository)(nil)

func (r *tagRepository) CreateTag(ctx context.Context, req *tag.CreateTagRequest) (*tag.Tag, error) {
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

func (r *tagRepository) GetTags(ctx context.Context, req *tag.GetTagsRequest) (*tag.GetTagsResponse, error) {
	if req == nil {
		return nil, errors.New("request is nil")
	}

	q := r.db.WithContext(ctx).Model(&model.Tag{})
	if req.Search != nil && req.GetSearch() != "" {
		q = q.Where("name ILIKE ?", "%"+req.GetSearch()+"%")
	}

	var rows []model.Tag
	if err := q.Order("id ASC").Find(&rows).Error; err != nil {
		return nil, fmt.Errorf("list tags: %w", err)
	}

	out := make([]*tag.Tag, 0, len(rows))
	for i := range rows {
		out = append(out, tagToProto(&rows[i]))
	}

	return &tag.GetTagsResponse{Tags: out}, nil
}

func (r *tagRepository) DeleteTag(ctx context.Context, req *tag.DeleteTagRequest) (*emptypb.Empty, error) {
	if req == nil {
		return nil, errors.New("request is nil")
	}
	if req.GetId() == 0 {
		return nil, errors.New("tag id is required")
	}

	res := r.db.WithContext(ctx).Delete(&model.Tag{}, req.GetId())
	if res.Error != nil {
		return nil, fmt.Errorf("delete tag %d: %w", req.GetId(), res.Error)
	}
	if res.RowsAffected == 0 {
		return nil, ErrTagNotFound
	}

	return &emptypb.Empty{}, nil
}

func tagToProto(m *model.Tag) *tag.Tag {
	if m == nil {
		return nil
	}
	return &tag.Tag{Id: int32(m.Id), Name: m.Name}
}
