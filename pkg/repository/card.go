package repository

import (
	"context"
	"errors"
	"fmt"

	"google.golang.org/protobuf/types/known/emptypb"
	"google.golang.org/protobuf/types/known/structpb"
	"google.golang.org/protobuf/types/known/timestamppb"
	"gorm.io/gorm"

	"dragonfieldserver/pkg/api/cardv1"
	"dragonfieldserver/pkg/model"
)

type CardRepository interface {
	CreateCard(context.Context, *cardv1.CreateCardRequest) (*cardv1.Card, error)
	GetCard(context.Context, *cardv1.GetCardRequest) (*cardv1.Card, error)
	GetCards(context.Context, *cardv1.GetCardsRequest) (*cardv1.GetCardsResponse, error)
	UpdateCard(context.Context, *cardv1.UpdateCardRequest) (*cardv1.Card, error)
	DeleteCard(context.Context, *cardv1.DeleteCardRequest) (*emptypb.Empty, error)
}

var ErrCardNotFound = errors.New("card not found")

type cardRepository struct {
	db *gorm.DB
}

func NewCardRepository(db *gorm.DB) CardRepository {
	return &cardRepository{db: db}
}

var _ CardRepository = (*cardRepository)(nil)

// ---------- CreateCard ----------

func (r *cardRepository) CreateCard(ctx context.Context, req *cardv1.CreateCardRequest) (*cardv1.Card, error) {
	if req == nil {
		return nil, errors.New("request is nil")
	}

	attrs, err := structToMap(req.GetAttributes())
	if err != nil {
		return nil, fmt.Errorf("attributes: %w", err)
	}

	m := &model.Card{
		CategoryId:    int(req.GetCategoryId()),
		SubCategoryId: int(req.GetSubCategoryId()),
		AuthorId:      int(req.GetAuthorId()),
		Name:          req.GetName(),
		SubTitle:      req.GetSubtitle(),
		Description:   req.GetDescription(),
		Label:         req.GetLabel(),
		Gallery:       req.GetGallery(),
		Attributes:    attrs,
	}

	// Теги: подтягиваем существующие по id (many2many)
	if ids := req.GetTagIds(); len(ids) > 0 {
		if err := r.db.WithContext(ctx).Find(&m.Tags, ids).Error; err != nil {
			return nil, fmt.Errorf("load tags: %w", err)
		}
	}

	// Related: подтягиваем существующие карточки по id
	if ids := req.GetRelatedIds(); len(ids) > 0 {
		if err := r.db.WithContext(ctx).Find(&m.Related, ids).Error; err != nil {
			return nil, fmt.Errorf("load related: %w", err)
		}
	}

	if err := r.db.WithContext(ctx).Create(m).Error; err != nil {
		return nil, fmt.Errorf("create card: %w", err)
	}

	return r.reload(ctx, m.Id)
}

// ---------- GetCard ----------

func (r *cardRepository) GetCard(ctx context.Context, req *cardv1.GetCardRequest) (*cardv1.Card, error) {
	if req == nil {
		return nil, errors.New("request is nil")
	}

	var m model.Card
	err := r.preload(r.db.WithContext(ctx)).
		First(&m, req.GetId()).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, ErrCardNotFound
	}
	if err != nil {
		return nil, fmt.Errorf("get card %d: %w", req.GetId(), err)
	}

	return cardToProto(&m), nil
}

// ---------- GetCards ----------

func (r *cardRepository) GetCards(ctx context.Context, req *cardv1.GetCardsRequest) (*cardv1.GetCardsResponse, error) {
	if req == nil {
		return nil, errors.New("request is nil")
	}

	skip := int(req.GetSkip())
	if skip < 0 {
		skip = 0
	}
	limit := int(req.GetGet())
	if limit <= 0 || limit > 100 {
		limit = 20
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
		// AND-семантика: карточка должна иметь все указанные теги
		q = q.
			Joins("JOIN card_tags ct ON ct.card_id = cards.id").
			Where("ct.tag_id IN ?", ids).
			Group("cards.id").
			Having("COUNT(DISTINCT ct.tag_id) = ?", len(ids))
	}

	var total int64
	if err := q.Count(&total).Error; err != nil {
		return nil, fmt.Errorf("count cards: %w", err)
	}

	var rows []model.Card
	if err := r.preload(q).
		Order("id DESC").
		Offset(skip).
		Limit(limit).
		Find(&rows).Error; err != nil {
		return nil, fmt.Errorf("list cards: %w", err)
	}

	out := make([]*cardv1.Card, 0, len(rows))
	for i := range rows {
		out = append(out, cardToProto(&rows[i]))
	}

	return &cardv1.GetCardsResponse{
		Cards: out,
		Total: int32(total),
	}, nil
}

// ---------- UpdateCard ----------

func (r *cardRepository) UpdateCard(ctx context.Context, req *cardv1.UpdateCardRequest) (*cardv1.Card, error) {
	if req == nil {
		return nil, errors.New("request is nil")
	}
	if req.GetId() == 0 {
		return nil, errors.New("card id is required")
	}

	updates := map[string]any{}
	if req.CategoryId != nil {
		updates["category_id"] = int(req.GetCategoryId())
	}
	if req.SubCategoryId != nil {
		updates["sub_category_id"] = int(req.GetSubCategoryId())
	}
	if req.AuthorId != nil {
		updates["author_id"] = int(req.GetAuthorId())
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
	// attributes: nil = не менять, {} = очистить, иначе заменить.
	// Updates(map) корректно записывает nil -> NULL и {} -> {}.
	if req.Attributes != nil {
		attrs, err := structToMap(req.Attributes)
		if err != nil {
			return nil, fmt.Errorf("attributes: %w", err)
		}
		updates["attributes"] = attrs
	}

	if len(updates) > 0 {
		res := r.db.WithContext(ctx).
			Model(&model.Card{}).
			Where("id = ?", req.GetId()).
			Updates(updates)
		if res.Error != nil {
			return nil, fmt.Errorf("update card %d: %w", req.GetId(), res.Error)
		}
	}

	// Связи обновляем только если поле реально передано.
	if req.TagIds != nil {
		var tags []model.Tag
		if len(req.GetTagIds()) > 0 {
			if err := r.db.WithContext(ctx).Find(&tags, req.GetTagIds()).Error; err != nil {
				return nil, fmt.Errorf("load tags: %w", err)
			}
		}
		if err := r.db.WithContext(ctx).
			Model(&model.Card{IdType: model.IdType{Id: int(req.GetId())}}).
			Association("Tags").Replace(tags); err != nil {
			return nil, fmt.Errorf("replace tags: %w", err)
		}
	}
	if req.RelatedIds != nil {
		var related []model.Card
		if len(req.GetRelatedIds()) > 0 {
			if err := r.db.WithContext(ctx).Find(&related, req.GetRelatedIds()).Error; err != nil {
				return nil, fmt.Errorf("load related: %w", err)
			}
		}
		if err := r.db.WithContext(ctx).
			Model(&model.Card{IdType: model.IdType{Id: int(req.GetId())}}).
			Association("Related").Replace(related); err != nil {
			return nil, fmt.Errorf("replace related: %w", err)
		}
	}

	return r.reload(ctx, int(req.GetId()))
}

// ---------- DeleteCard ----------

func (r *cardRepository) DeleteCard(ctx context.Context, req *cardv1.DeleteCardRequest) (*emptypb.Empty, error) {
	if req == nil {
		return nil, errors.New("request is nil")
	}
	if req.GetId() == 0 {
		return nil, errors.New("card id is required")
	}

	res := r.db.WithContext(ctx).Delete(&model.Card{}, req.GetId())
	if res.Error != nil {
		return nil, fmt.Errorf("delete card %d: %w", req.GetId(), res.Error)
	}
	if res.RowsAffected == 0 {
		return nil, ErrCardNotFound
	}

	return &emptypb.Empty{}, nil
}

// ---------- helpers ----------

func (r *cardRepository) preload(q *gorm.DB) *gorm.DB {
	return q.
		Preload("Category").
		Preload("SubCategory").
		Preload("Author").
		Preload("Tags").
		Preload("Related")
	// NB: Related.Related не грузим — иначе взрыв по рекурсии
}

func (r *cardRepository) reload(ctx context.Context, id int) (*cardv1.Card, error) {
	var m model.Card
	if err := r.preload(r.db.WithContext(ctx)).First(&m, id).Error; err != nil {
		return nil, fmt.Errorf("reload card %d: %w", id, err)
	}
	return cardToProto(&m), nil
}

// structToMap превращает proto Struct в map для GORM-сериализации в JSONB.
// nil Struct -> nil map (в БД будет NULL).
func structToMap(s *structpb.Struct) (map[string]any, error) {
	if s == nil {
		return nil, nil
	}
	return s.AsMap(), nil
}

// mapToStruct — обратная операция для cardToProto.
func mapToStruct(m map[string]any) (*structpb.Struct, error) {
	if m == nil {
		return nil, nil
	}
	return structpb.NewStruct(m)
}

// ---------- converters ----------

func cardToProto(m *model.Card) *cardv1.Card {
	if m == nil {
		return nil
	}

	// Attributes могут содержать значения, несовместимые со structpb
	// (time.Time, NaN, Inf и т.п.). В таком случае отдаём nil,
	// чтобы не ломать весь ответ.
	attrs, err := mapToStruct(m.Attributes)
	if err != nil {
		attrs = nil
	}

	out := &cardv1.Card{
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
		out.Related = append(out.Related, cardToProto(&m.Related[i])) // без вложенного Related
	}
	return out
}
