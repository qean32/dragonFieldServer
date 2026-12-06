package repository

import (
	"context"
	"errors"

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

type tagRepository struct {
	db *gorm.DB
}

func NewTagRepository(db *gorm.DB) TagRepository {
	return &tagRepository{db: db}
}

var _ TagRepository = (*tagRepository)(nil)

func (r *tagRepository) CreateTag(ctx context.Context, req *tag.CreateTagRequest) (*tag.Tag, error) {
	if req == nil {
		return nil, ErrReqNil
	}
	if req.GetName() == "" {
		return nil, Requiredf("name")
	}

	m := &model.Tag{Name: req.GetName()}
	if err := r.db.WithContext(ctx).Create(m).Error; err != nil {
		if errors.Is(err, gorm.ErrDuplicatedKey) {
			return nil, AlreadyExistsf("tag %q", req.GetName())
		}
		return nil, Wrap(err, "create tag")
	}

	return tagToProto(m), nil
}

func (r *tagRepository) GetTags(ctx context.Context, req *tag.GetTagsRequest) (*tag.GetTagsResponse, error) {
	if req == nil {
		return nil, ErrReqNil
	}

	q := r.db.WithContext(ctx).Model(&model.Tag{})
	if req.Search != nil && req.GetSearch() != "" {
		q = q.Where("name ILIKE ?", "%"+req.GetSearch()+"%")
	}

	var rows []model.Tag
	if err := q.Order("id ASC").Find(&rows).Error; err != nil {
		return nil, Wrap(err, "list tags")
	}

	out := make([]*tag.Tag, 0, len(rows))
	for i := range rows {
		out = append(out, tagToProto(&rows[i]))
	}

	return &tag.GetTagsResponse{Tags: out}, nil
}

func (r *tagRepository) DeleteTag(ctx context.Context, req *tag.DeleteTagRequest) (*emptypb.Empty, error) {
	if req == nil {
		return nil, ErrReqNil
	}
	if req.GetId() == 0 {
		return nil, Requiredf("id")
	}

	res := r.db.WithContext(ctx).Delete(&model.Tag{}, req.GetId())
	if res.Error != nil {
		return nil, Wrap(res.Error, "delete tag %d", req.GetId())
	}
	if res.RowsAffected == 0 {
		return nil, NotFoundf("tag %d", req.GetId())
	}

	return &emptypb.Empty{}, nil
}

func tagToProto(m *model.Tag) *tag.Tag {
	if m == nil {
		return nil
	}
	return &tag.Tag{Id: int32(m.Id), Name: m.Name}
}
