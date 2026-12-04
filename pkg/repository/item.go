package repository

import (
	"context"
	"errors"
	"fmt"

	item "dragonfieldserver/pkg/api"
	"dragonfieldserver/pkg/model"

	"google.golang.org/protobuf/types/known/timestamppb"
	"gorm.io/gorm"
)

type ItemRepository interface {
	CreateItem(context.Context, *item.CreateItemRequest) (*item.Item, error)
	GetItem(context.Context, *item.GetItemRequest) (*item.Item, error)
	GetItems(context.Context, *item.GetItemsRequest) (*item.GetItemsResponse, error)
	UpdateItem(context.Context, *item.UpdateItemRequest) (*item.Item, error)
	DeleteItem(context.Context, *item.DeleteItemRequest) (*item.Item, error)
}

var ErrItemNotFound = errors.New("item not found")

type itemRepository struct {
	db *gorm.DB
}

func NewItemRepository(db *gorm.DB) ItemRepository {
	return &itemRepository{db: db}
}

var _ ItemRepository = (*itemRepository)(nil)

// compile-time assertion
var _ ItemRepository = (*itemRepository)(nil)

// ---------- CreateItem ----------

func (r *itemRepository) CreateItem(ctx context.Context, req *item.CreateItemRequest) (*item.Item, error) {
	if req == nil {
		return nil, errors.New("request is nil")
	}

	m := &model.ItemType{
		MediaType: model.MediaType{
			Description: req.GetDescription(),
			Author:      int(req.GetAuthor()),
			Label:       req.GetLabel(),
		},
		Tags:    req.GetTags(),
		Name:    req.GetName(),
		Gallery: req.GetGallery(),
		Kind:    "item",
	}

	if err := r.db.WithContext(ctx).Create(m).Error; err != nil {
		return nil, fmt.Errorf("create item: %w", err)
	}

	return modelToProto(m), nil
}

// ---------- GetItem ----------

func (r *itemRepository) GetItem(ctx context.Context, req *item.GetItemRequest) (*item.Item, error) {
	if req == nil {
		return nil, errors.New("request is nil")
	}

	var m model.ItemType
	err := r.db.WithContext(ctx).First(&m, req.GetId()).Error
	fmt.Println(req.GetId())
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, ErrItemNotFound
	}
	if err != nil {
		return nil, fmt.Errorf("get item %d: %w", req.GetId(), err)
	}
	return modelToProto(&m), nil
}

// ---------- GetItems ----------

func (r *itemRepository) GetItems(ctx context.Context, req *item.GetItemsRequest) (*item.GetItemsResponse, error) {
	if req == nil {
		return nil, errors.New("request is nil")
	}

	offset := int(req.GetOffset())
	limit := int(req.GetLimit())
	if offset < 0 {
		offset = 0
	}
	if limit <= 0 || limit > 100 {
		limit = 20
	}

	var rows []model.ItemType
	err := r.db.WithContext(ctx).
		Order("id DESC").
		Offset(offset).
		Limit(limit).
		Find(&rows).Error
	if err != nil {
		return nil, fmt.Errorf("list items: %w", err)
	}

	out := make([]*item.Item, 0, len(rows))
	for i := range rows {
		out = append(out, modelToProto(&rows[i]))
	}

	return &item.GetItemsResponse{Items: out}, nil
}

// ---------- UpdateItem ----------

func (r *itemRepository) UpdateItem(ctx context.Context, req *item.UpdateItemRequest) (*item.Item, error) {
	if req == nil {
		return nil, errors.New("request is nil")
	}
	if req.GetId() == 0 {
		return nil, errors.New("item id is required")
	}

	updates := map[string]any{}
	if req.Name != nil {
		updates["name"] = req.GetName()
	}
	if req.Description != nil {
		updates["description"] = req.GetDescription()
	}
	if req.Author != nil {
		updates["author"] = int(req.GetAuthor())
	}
	if req.Label != nil {
		updates["label"] = req.GetLabel()
	}
	// Для repeated-полей отличаем «не передано» от «передано пустым»:
	// proto3 без oneof не даёт отличить nil-срез от пустого. Здесь
	// сознательно обновляем, только если срез не nil.
	if req.Tags != nil {
		updates["tags"] = req.GetTags()
	}
	if req.Gallery != nil {
		updates["gallery"] = req.GetGallery()
	}

	if len(updates) == 0 {
		// Нечего обновлять — вернём текущее состояние.
		return r.GetItem(ctx, &item.GetItemRequest{Id: req.GetId()})
	}

	res := r.db.WithContext(ctx).
		Model(&model.ItemType{}).
		Where("id = ?", req.GetId()).
		Updates(updates)
	if res.Error != nil {
		return nil, fmt.Errorf("update item %d: %w", req.GetId(), res.Error)
	}
	if res.RowsAffected == 0 {
		// Может быть «не найдено» либо «нечего менять» — перечитаем.
		var exists int64
		if err := r.db.WithContext(ctx).Model(&model.ItemType{}).
			Where("id = ?", req.GetId()).Count(&exists).Error; err != nil {
			return nil, fmt.Errorf("check item %d: %w", req.GetId(), err)
		}
		if exists == 0 {
			return nil, ErrItemNotFound
		}
	}

	var m model.ItemType
	if err := r.db.WithContext(ctx).First(&m, req.GetId()).Error; err != nil {
		return nil, fmt.Errorf("reload item %d: %w", req.GetId(), err)
	}
	return modelToProto(&m), nil
}

// ---------- DeleteItem ----------

func (r *itemRepository) DeleteItem(ctx context.Context, req *item.DeleteItemRequest) (*item.Item, error) {
	if req == nil {
		return nil, errors.New("request is nil")
	}
	if req.GetId() == 0 {
		return nil, errors.New("item id is required")
	}

	// Сначала читаем, чтобы вернуть удалённый объект.
	var m model.ItemType
	if err := r.db.WithContext(ctx).First(&m, req.GetId()).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, ErrItemNotFound
		}
		return nil, fmt.Errorf("get item %d: %w", req.GetId(), err)
	}

	if err := r.db.WithContext(ctx).Delete(&model.ItemType{}, req.GetId()).Error; err != nil {
		return nil, fmt.Errorf("delete item %d: %w", req.GetId(), err)
	}

	return modelToProto(&m), nil
}

// ---------- converters ----------

func modelToProto(m *model.ItemType) *item.Item {
	if m == nil {
		return nil
	}
	return &item.Item{
		Id:          int32(m.ID),
		Kind:        m.Kind,
		Name:        m.Name,
		Description: m.Description,
		Author:      int32(m.Author),
		Label:       m.Label,
		Tags:        m.Tags,
		Gallery:     m.Gallery,
		CreatedAt:   timestamppb.New(m.CreatedAt),
		UpdatedAt:   timestamppb.New(m.UpdatedAt),
	}
}
