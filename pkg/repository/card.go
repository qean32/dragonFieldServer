package repository

import (
	"context"
	"encoding/json"
	"errors"

	"google.golang.org/protobuf/types/known/emptypb"
	"google.golang.org/protobuf/types/known/structpb"
	"google.golang.org/protobuf/types/known/timestamppb"
	"gorm.io/datatypes"
	"gorm.io/gorm"

	"dragonfieldserver/gen/api/card"
	authpkg "dragonfieldserver/pkg/auth"
	"dragonfieldserver/pkg/model"
)

type FileStorage interface {
	Save(ctx context.Context, file *card.FileUpload) (string, error)
	Delete(ctx context.Context, url string) error
}

type CardRepository interface {
	CreateCard(context.Context, *card.CreateCardRequest) (*card.Card, error)
	GetCard(context.Context, *card.GetCardRequest) (*card.Card, error)
	GetCards(context.Context, *card.GetCardsRequest) (*card.GetCardsResponse, error)
	UpdateCard(context.Context, *card.UpdateCardRequest) (*card.Card, error)
	DeleteCard(context.Context, *card.DeleteCardRequest) (*emptypb.Empty, error)

	CreateComment(context.Context, *card.CreateCommentRequest) (*card.Comment, error)
	DeleteComment(context.Context, *card.DeleteCommentRequest) (*emptypb.Empty, error)
	GetComments(context.Context, *card.GetCardRequest) ([]*card.Comment, error)
}

type cardRepository struct {
	db      *gorm.DB
	storage FileStorage
}

func NewCardRepository(db *gorm.DB, storage FileStorage) CardRepository {
	return &cardRepository{db: db, storage: storage}
}

var _ CardRepository = (*cardRepository)(nil)

func (r *cardRepository) CreateCard(ctx context.Context, req *card.CreateCardRequest) (*card.Card, error) {
	if req == nil {
		return nil, ErrReqNil
	}

	userId, err := authpkg.UserIdFromContext(ctx)
	if err != nil {
		return nil, Unauthorizedf("user id from context")
	}

	label, err := r.saveFile(ctx, req.GetLabel())
	if err != nil {
		return nil, Wrap(err, "save label")
	}

	gallery, err := r.saveFiles(ctx, req.GetGallery())
	if err != nil {
		_ = r.deleteFile(ctx, label)
		return nil, Wrap(err, "save gallery")
	}

	attrsJSON, err := stringToJSON(req.GetAttributes())
	if err != nil {
		r.cleanupFiles(ctx, label, gallery)
		return nil, Wrap(err, "attributes")
	}

	m := &model.Card{
		CategoryId:    int(req.GetCategoryId()),
		SubCategoryId: int(req.GetSubCategoryId()),
		AuthorId:      userId,
		Name:          req.GetName(),
		SubTitle:      req.GetSubtitle(),
		Description:   req.GetDescription(),
		Label:         label,
		Gallery:       gallery,
		Attributes:    attrsJSON,
	}

	if ids := req.GetTagIds(); len(ids) > 0 {
		if err := r.db.WithContext(ctx).Find(&m.Tags, ids).Error; err != nil {
			r.cleanupFiles(ctx, label, gallery)
			return nil, Wrap(err, "load tags")
		}
		if len(m.Tags) != len(ids) {
			r.cleanupFiles(ctx, label, gallery)
			return nil, ErrTagsNotFound
		}
	}

	if ids := req.GetRelatedIds(); len(ids) > 0 {
		if err := r.db.WithContext(ctx).Find(&m.Related, ids).Error; err != nil {
			r.cleanupFiles(ctx, label, gallery)
			return nil, Wrap(err, "load related")
		}
		if len(m.Related) != len(ids) {
			r.cleanupFiles(ctx, label, gallery)
			return nil, ErrRelatedNotFound
		}
	}

	if err := r.db.WithContext(ctx).Create(m).Error; err != nil {
		r.cleanupFiles(ctx, label, gallery)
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
		Data:  out,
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

	var (
		newLabel   string
		oldLabel   string
		newGallery []string
		oldGallery []string
	)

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
	if req.GetAttributes() != "" {
		attrsJSON, err := stringToJSON(req.GetAttributes())
		if err != nil {
			return nil, Wrap(err, "attributes")
		}
		updates["attributes"] = gorm.Expr("?::jsonb", string(attrsJSON))
	}
	var current model.Card
	if req.Label != nil || req.Gallery != nil {
		if err := r.db.WithContext(ctx).
			Select("id", "label", "gallery").
			First(&current, req.GetId()).Error; err != nil {
			if errors.Is(err, gorm.ErrRecordNotFound) {
				return nil, NotFoundf("card %d", req.GetId())
			}
			return nil, Wrap(err, "load current card %d", req.GetId())
		}
	}

	if req.Label != nil {
		url, err := r.saveFile(ctx, req.GetLabel())
		if err != nil {
			return nil, Wrap(err, "save label")
		}
		newLabel = url
		oldLabel = current.Label
		updates["label"] = newLabel
	}
	if req.Gallery != nil {
		urls, err := r.saveFiles(ctx, req.GetGallery())
		if err != nil {
			r.cleanupFiles(ctx, newLabel, nil)
			return nil, Wrap(err, "save gallery")
		}
		newGallery = urls
		oldGallery = current.Gallery
		updates["gallery"] = newGallery
	}

	if len(updates) > 0 {
		res := r.db.WithContext(ctx).
			Model(&model.Card{}).
			Where("id = ?", req.GetId()).
			Updates(updates)
		if res.Error != nil {
			r.cleanupFiles(ctx, newLabel, newGallery)
			return nil, Wrap(res.Error, "update card %d", req.GetId())
		}
		if res.RowsAffected == 0 {
			r.cleanupFiles(ctx, newLabel, newGallery)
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

	_ = r.deleteFile(ctx, oldLabel)
	for _, u := range oldGallery {
		_ = r.deleteFile(ctx, u)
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

	var current model.Card
	if err := r.db.WithContext(ctx).
		Select("id", "label", "gallery").
		First(&current, req.GetId()).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, NotFoundf("card %d", req.GetId())
		}
		return nil, Wrap(err, "load card %d", req.GetId())
	}

	res := r.db.WithContext(ctx).Delete(&model.Card{}, req.GetId())
	if res.Error != nil {
		return nil, Wrap(res.Error, "delete card %d", req.GetId())
	}
	if res.RowsAffected == 0 {
		return nil, NotFoundf("card %d", req.GetId())
	}

	_ = r.deleteFile(ctx, current.Label)
	for _, u := range current.Gallery {
		_ = r.deleteFile(ctx, u)
	}

	return &emptypb.Empty{}, nil
}

func (r *cardRepository) CreateComment(ctx context.Context, req *card.CreateCommentRequest) (*card.Comment, error) {
	if req == nil {
		return nil, ErrReqNil
	}
	if req.GetCardId() == 0 {
		return nil, Requiredf("card_id")
	}

	userId, err := authpkg.UserIdFromContext(ctx)
	if err != nil {
		return nil, Unauthorizedf("user id from context")
	}

	msg := req.GetMessage()
	if msg == "" {
		return nil, Requiredf("message")
	}

	var exists int64
	if err := r.db.WithContext(ctx).
		Model(&model.Card{}).
		Where("id = ?", req.GetCardId()).
		Count(&exists).Error; err != nil {
		return nil, Wrap(err, "check card %d", req.GetCardId())
	}
	if exists == 0 {
		return nil, NotFoundf("card %d", req.GetCardId())
	}

	files, err := r.saveFiles(ctx, req.GetFiles())
	if err != nil {
		return nil, Wrap(err, "save comment files")
	}

	m := &model.Comment{
		CardId:   int(req.GetCardId()),
		AuthorId: userId,
		Message:  msg,
		Files:    files,
	}
	if err := r.db.WithContext(ctx).Create(m).Error; err != nil {
		r.cleanupFiles(ctx, "", files)
		return nil, Wrap(err, "create comment")
	}

	return r.reloadComment(ctx, m.Id)
}

func (r *cardRepository) DeleteComment(ctx context.Context, req *card.DeleteCommentRequest) (*emptypb.Empty, error) {
	if req == nil {
		return nil, ErrReqNil
	}
	if req.GetId() == 0 {
		return nil, Requiredf("id")
	}

	var m model.Comment
	if err := r.db.WithContext(ctx).
		Select("id", "card_id", "author_id", "files").
		First(&m, req.GetId()).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, NotFoundf("comment %d", req.GetId())
		}
		return nil, Wrap(err, "load comment %d", req.GetId())
	}

	res := r.db.WithContext(ctx).Delete(&model.Comment{}, req.GetId())
	if res.Error != nil {
		return nil, Wrap(res.Error, "delete comment %d", req.GetId())
	}
	if res.RowsAffected == 0 {
		return nil, NotFoundf("comment %d", req.GetId())
	}

	r.cleanupFiles(ctx, "", m.Files)

	return &emptypb.Empty{}, nil
}

func (r *cardRepository) GetComments(ctx context.Context, req *card.GetCardRequest) ([]*card.Comment, error) {
	if req == nil {
		return nil, ErrReqNil
	}
	if req.GetId() == 0 {
		return nil, Requiredf("id")
	}

	var rows []model.Comment
	if err := r.db.WithContext(ctx).
		Where("card_id = ?", req.GetId()).
		Order("id ASC").
		Find(&rows).Error; err != nil {
		return nil, Wrap(err, "list comments for card %d", req.GetId())
	}

	out := make([]*card.Comment, 0, len(rows))
	for i := range rows {
		c, err := commentToProto(&rows[i])
		if err != nil {
			return nil, err
		}
		out = append(out, c)
	}
	return out, nil
}

func (r *cardRepository) preload(q *gorm.DB) *gorm.DB {
	return q.
		Preload("Category").
		Preload("SubCategory").
		Preload("Author").
		Preload("Tags").
		Preload("Related").
		Preload("Comments").
		Preload("Comments.Author")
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

func (r *cardRepository) reloadComment(ctx context.Context, id int) (*card.Comment, error) {
	var m model.Comment
	if err := r.db.WithContext(ctx).
		Preload("Author").
		First(&m, id).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, NotFoundf("comment %d", id)
		}
		return nil, Wrap(err, "reload comment %d", id)
	}
	return commentToProto(&m)
}

func (r *cardRepository) saveFile(ctx context.Context, f *card.FileUpload) (string, error) {
	if f == nil || len(f.GetContent()) == 0 {
		return "", nil
	}
	if r.storage == nil {
		return "", ErrFileStorageNotConfigured
	}
	return r.storage.Save(ctx, f)
}

func (r *cardRepository) saveFiles(ctx context.Context, files []*card.FileUpload) ([]string, error) {
	if len(files) == 0 {
		return nil, nil
	}
	if r.storage == nil {
		return nil, ErrFileStorageNotConfigured
	}
	out := make([]string, 0, len(files))
	for _, f := range files {
		if f == nil || len(f.GetContent()) == 0 {
			continue
		}
		url, err := r.storage.Save(ctx, f)
		if err != nil {
			for _, u := range out {
				_ = r.storage.Delete(ctx, u)
			}
			return nil, err
		}
		out = append(out, url)
	}
	return out, nil
}

func (r *cardRepository) deleteFile(ctx context.Context, url string) error {
	if url == "" || r.storage == nil {
		return nil
	}
	return r.storage.Delete(ctx, url)
}

func (r *cardRepository) cleanupFiles(ctx context.Context, label string, gallery []string) {
	_ = r.deleteFile(ctx, label)
	for _, u := range gallery {
		_ = r.deleteFile(ctx, u)
	}
}

func stringToJSON(s string) (datatypes.JSON, error) {
	if s == "" {
		return nil, nil
	}
	var m map[string]any
	if err := json.Unmarshal([]byte(s), &m); err != nil {
		return nil, err
	}
	raw, err := json.Marshal(m)
	if err != nil {
		return nil, err
	}
	return datatypes.JSON(raw), nil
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

	var attrsStr string
	if len(m.Attributes) > 0 {
		var attrsMap map[string]any
		if err := json.Unmarshal(m.Attributes, &attrsMap); err != nil {
			return nil, Wrap(err, "unmarshal attributes")
		}
		raw, err := json.Marshal(attrsMap)
		if err != nil {
			return nil, Wrap(err, "marshal attributes")
		}
		attrsStr = string(raw)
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
		Attributes:    attrsStr,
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
		out.Author = userToPublicProto(m.Author)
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

func commentToProto(m *model.Comment) (*card.Comment, error) {
	if m == nil {
		return nil, nil
	}
	out := &card.Comment{
		Id:       int32(m.Id),
		CardId:   int32(m.CardId),
		AuthorId: int32(m.AuthorId),
		Message:  m.Message,
		Files:    m.Files,
	}
	if m.Author != nil {
		out.Author = userToPublicProto(m.Author)
	}
	return out, nil
}
