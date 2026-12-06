package repository

import (
	"context"
	"errors"

	"google.golang.org/protobuf/types/known/emptypb"
	"google.golang.org/protobuf/types/known/structpb"
	"google.golang.org/protobuf/types/known/timestamppb"
	"gorm.io/gorm"

	"dragonfieldserver/gen/api/card"
	authpkg "dragonfieldserver/pkg/auth"
	"dragonfieldserver/pkg/model"
)

type CardRepository interface {
	CreateCard(context.Context, *card.CreateCardRequest) (*card.Card, error)
	GetCard(context.Context, *card.GetCardRequest) (*card.Card, error)
	GetCards(context.Context, *card.GetCardsRequest) (*card.GetCardsResponse, error)
	UpdateCard(context.Context, *card.UpdateCardRequest) (*card.Card, error)
	DeleteCard(context.Context, *card.DeleteCardRequest) (*emptypb.Empty, error)
}

type cardRepository struct {
	db *gorm.DB
}

func NewCardRepository(db *gorm.DB) CardRepository {
	return &cardRepository{db: db}
}

var _ CardRepository = (*cardRepository)(nil)

func (r *cardRepository) CreateCard(ctx context.Context, req *card.CreateCardRequest) (*card.Card, error) {
	if req == nil {
		return nil, ErrReqNil
	}

	attrs, err := structToMap(req.GetAttributes())
	if err != nil {
		return nil, Wrap(err, "attributes")
	}

	userId, err := authpkg.UserIdFromContext(ctx)
	if err != nil {
		return nil, Unauthorizedf("user id from context")
	}

	m := &model.Card{
		CategoryId:    int(req.GetCategoryId()),
		SubCategoryId: int(req.GetSubCategoryId()),
		AuthorId:      userId,
		Name:          req.GetName(),
		SubTitle:      req.GetSubtitle(),
		Description:   req.GetDescription(),
		Label:         req.GetLabel(),
		Gallery:       req.GetGallery(),
		Attributes:    attrs,
	}

	if ids := req.GetTagIds(); len(ids) > 0 {
		if err := r.db.WithContext(ctx).Find(&m.Tags, ids).Error; err != nil {
			return nil, Wrap(err, "load tags")
		}
		if len(m.Tags) != len(ids) {
			return nil, ErrTagsNotFound
		}
	}

	if ids := req.GetRelatedIds(); len(ids) > 0 {
		if err := r.db.WithContext(ctx).Find(&m.Related, ids).Error; err != nil {
			return nil, Wrap(err, "load related")
		}
		if len(m.Related) != len(ids) {
			return nil, ErrRelatedNotFound
		}
	}

	if err := r.db.WithContext(ctx).Create(m).Error; err != nil {
		return nil, Wrap(err, "create card")
	}

	return r.reload(ctx, m.Id)
}

func (r *cardRepository) GetCard(ctx context.Context, req *card.GetCardRequest) (*card.Card, error) {
	if req == nil {
		return nil, ErrReqNil
	}
	if req.GetId() == 0 {
		return nil, Requiredf("id")
	}

	var m model.Card
	err := r.preload(r.db.WithContext(ctx)).
		First(&m, req.GetId()).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, NotFoundf("card %d", req.GetId())
	}
	if err != nil {
		return nil, Wrap(err, "get card %d", req.GetId())
	}

	return cardToProto(&m)
}

func (r *cardRepository) GetCards(ctx context.Context, req *card.GetCardsRequest) (*card.GetCardsResponse, error) {
	if req == nil {
		return nil, ErrReqNil
	}

	skip := int(req.GetSkip())
	if skip < 0 {
		skip = 0
	}
	take := int(req.GetTake())
	if take <= 0 {
		take = 20
	}
	if take > 100 {
		take = 100
	}

	q := r.db.WithContext(ctx).Model(&model.Card{})

	if req.CategoryId != nil {
		q = q.Where("category_id = ?", req.GetCategoryId())
	}
	if req.SubCategoryId != nil {
		q = q.Where("sub_category_id = ?", req.GetSubCategoryId())
	}
	if req.AuthorId != nil {
		q = q.Where("author_id = ?", req.GetAuthorId())
	}
	if req.Search != nil && req.GetSearch() != "" {
		like := "%" + req.GetSearch() + "%"
		q = q.Where("name ILIKE ? OR subtitle ILIKE ?", like, like)
	}
	if ids := req.GetTagIds(); len(ids) > 0 {
		q = q.
			Joins("JOIN card_tags ct ON ct.card_id = cards.id").
			Where("ct.tag_id IN ?", ids).
			Group("cards.id").
			Having("COUNT(DISTINCT ct.tag_id) = ?", len(ids))
	}

	var total int64
	if err := q.Count(&total).Error; err != nil {
		return nil, Wrap(err, "count cards")
	}

	var rows []model.Card
	if err := r.preload(q).
		Order("id DESC").
		Offset(skip).
		Limit(take).
		Find(&rows).Error; err != nil {
		return nil, Wrap(err, "list cards")
	}

	out := make([]*card.Card, 0, len(rows))
	for i := range rows {
		c, err := cardToProto(&rows[i])
		if err != nil {
			return nil, err
		}
		out = append(out, c)
	}

	return &card.GetCardsResponse{
		Cards: out,
		Total: int32(total),
	}, nil
}

func (r *cardRepository) UpdateCard(ctx context.Context, req *card.UpdateCardRequest) (*card.Card, error) {
	if req == nil {
		return nil, ErrReqNil
	}
	if req.GetId() == 0 {
		return nil, Requiredf("id")
	}

	updates := map[string]any{}
	if req.CategoryId != nil {
		updates["category_id"] = int(req.GetCategoryId())
	}
	if req.SubCategoryId != nil {
		updates["sub_category_id"] = int(req.GetSubCategoryId())
	}
	if req.Name != nil {
		updates["name"] = req.GetName()
	}
	if req.Subtitle != nil {
		updates["sub_title"] = req.GetSubtitle()
	}
	if req.Description != nil {
		updates["description"] = req.GetDescription()
	}
	if req.Label != nil {
		updates["label"] = req.GetLabel()
	}
	if req.Gallery != nil {
		updates["gallery"] = req.GetGallery()
	}
	if req.Attributes != nil {
		attrs, err := structToMap(req.Attributes)
		if err != nil {
			return nil, Wrap(err, "attributes")
		}
		updates["attributes"] = attrs
	}

	if len(updates) > 0 {
		res := r.db.WithContext(ctx).
			Model(&model.Card{}).
			Where("id = ?", req.GetId()).
			Updates(updates)
		if res.Error != nil {
			return nil, Wrap(res.Error, "update card %d", req.GetId())
		}
		if res.RowsAffected == 0 {
			return nil, NotFoundf("card %d", req.GetId())
		}
	}

	if req.TagIds != nil {
		var tags []model.Tag
		if len(req.GetTagIds()) > 0 {
			if err := r.db.WithContext(ctx).Find(&tags, req.GetTagIds()).Error; err != nil {
				return nil, Wrap(err, "load tags")
			}
			if len(tags) != len(req.GetTagIds()) {
				return nil, ErrTagsNotFound
			}
		}
		if err := r.db.WithContext(ctx).
			Model(&model.Card{IdType: model.IdType{Id: int(req.GetId())}}).
			Association("Tags").Replace(tags); err != nil {
			return nil, Wrap(err, "replace tags")
		}
	}
	if req.RelatedIds != nil {
		var related []model.Card
		if len(req.GetRelatedIds()) > 0 {
			if err := r.db.WithContext(ctx).Find(&related, req.GetRelatedIds()).Error; err != nil {
				return nil, Wrap(err, "load related")
			}
			if len(related) != len(req.GetRelatedIds()) {
				return nil, ErrRelatedNotFound
			}
			for _, id := range req.GetRelatedIds() {
				if int(id) == int(req.GetId()) {
					return nil, ErrSelfRelated
				}
			}
		}
		if err := r.db.WithContext(ctx).
			Model(&model.Card{IdType: model.IdType{Id: int(req.GetId())}}).
			Association("Related").Replace(related); err != nil {
			return nil, Wrap(err, "replace related")
		}
	}

	return r.reload(ctx, int(req.GetId()))
}

func (r *cardRepository) DeleteCard(ctx context.Context, req *card.DeleteCardRequest) (*emptypb.Empty, error) {
	if req == nil {
		return nil, ErrReqNil
	}
	if req.GetId() == 0 {
		return nil, Requiredf("id")
	}

	res := r.db.WithContext(ctx).Delete(&model.Card{}, req.GetId())
	if res.Error != nil {
		return nil, Wrap(res.Error, "delete card %d", req.GetId())
	}
	if res.RowsAffected == 0 {
		return nil, NotFoundf("card %d", req.GetId())
	}

	return &emptypb.Empty{}, nil
}

func (r *cardRepository) preload(q *gorm.DB) *gorm.DB {
	return q.
		Preload("Category").
		Preload("SubCategory").
		Preload("Author").
		Preload("Tags").
		Preload("Related")
}

func (r *cardRepository) reload(ctx context.Context, id int) (*card.Card, error) {
	var m model.Card
	if err := r.preload(r.db.WithContext(ctx)).First(&m, id).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, NotFoundf("card %d", id)
		}
		return nil, Wrap(err, "reload card %d", id)
	}
	return cardToProto(&m)
}

func structToMap(s *structpb.Struct) (map[string]any, error) {
	if s == nil {
		return nil, nil
	}
	return s.AsMap(), nil
}

func mapToStruct(m map[string]any) (*structpb.Struct, error) {
	if m == nil {
		return nil, nil
	}
	return structpb.NewStruct(m)
}

func cardToProto(m *model.Card) (*card.Card, error) {
	if m == nil {
		return nil, nil
	}

	attrs, err := mapToStruct(m.Attributes)
	if err != nil {
		return nil, Wrap(err, "convert attributes")
	}

	out := &card.Card{
		Id:            int32(m.Id),
		CategoryId:    int32(m.CategoryId),
		SubCategoryId: int32(m.SubCategoryId),
		AuthorId:      int32(m.AuthorId),
		Name:          m.Name,
		Subtitle:      m.SubTitle,
		Description:   m.Description,
		Label:         m.Label,
		Gallery:       m.Gallery,
		Attributes:    attrs,
		CreatedAt:     timestamppb.New(m.CreatedAt),
		UpdatedAt:     timestamppb.New(m.UpdatedAt),
	}
	if m.Category != nil {
		out.Category = categoryToProto(m.Category)
	}
	if m.SubCategory != nil {
		out.SubCategory = subCategoryToProto(m.SubCategory)
	}
	if m.Author != nil {
		out.Author = userToProto(m.Author)
	}
	for i := range m.Tags {
		out.Tags = append(out.Tags, tagToProto(&m.Tags[i]))
	}
	for i := range m.Related {
		rc, err := cardToProto(&m.Related[i])
		if err != nil {
			return nil, err
		}
		out.Related = append(out.Related, rc)
	}
	return out, nil
}
