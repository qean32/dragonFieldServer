package repository

import (
	"context"
	"errors"

	"google.golang.org/protobuf/types/known/emptypb"
	"gorm.io/gorm"

	stat "dfserver/gen/api/stat"
	"dfserver/pkg/model"
)

type StatRepository interface {
	CreateStat(ctx context.Context, req *stat.CreateStatRequest) (*stat.Stat, error)
	GetStat(ctx context.Context, req *stat.GetStatRequest) (*stat.Stat, error)
	GetStats(ctx context.Context, req *stat.GetStatsRequest) (*stat.GetStatsResponse, error)
	UpdateStat(ctx context.Context, req *stat.UpdateStatRequest) (*stat.Stat, error)
	DeleteStat(ctx context.Context, req *stat.DeleteStatRequest) (*emptypb.Empty, error)

	CreateStatKit(ctx context.Context, req *stat.CreateStatKitRequest) (*stat.StatKit, error)
	GetStatKit(ctx context.Context, req *stat.GetStatKitRequest) (*stat.StatKit, error)
	GetStatKits(ctx context.Context, req *stat.GetStatKitsRequest) (*stat.GetStatKitsResponse, error)
	UpdateStatKit(ctx context.Context, req *stat.UpdateStatKitRequest) (*stat.StatKit, error)
	DeleteStatKit(ctx context.Context, req *stat.DeleteStatKitRequest) (*emptypb.Empty, error)
}

type statRepository struct {
	db *gorm.DB
}

func NewStatRepository(db *gorm.DB) StatRepository {
	return &statRepository{db: db}
}

var _ StatRepository = (*statRepository)(nil)

func (r *statRepository) CreateStat(ctx context.Context, req *stat.CreateStatRequest) (*stat.Stat, error) {
	if req == nil {
		return nil, ErrReqNil
	}
	if req.GetName() == "" {
		return nil, Requiredf("name")
	}

	m := &model.Stat{
		Name:        req.GetName(),
		Description: req.GetDescription(),
		Formula:     req.GetFormula(),
	}
	if err := r.db.WithContext(ctx).Create(m).Error; err != nil {
		return nil, Wrap(err, "create stat")
	}
	return statToProto(m), nil
}

func (r *statRepository) GetStat(ctx context.Context, req *stat.GetStatRequest) (*stat.Stat, error) {
	if req == nil {
		return nil, ErrReqNil
	}
	if req.GetId() == 0 {
		return nil, Requiredf("id")
	}

	var m model.Stat
	if err := r.db.WithContext(ctx).First(&m, req.GetId()).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, NotFoundf("stat %d", req.GetId())
		}
		return nil, Wrap(err, "get stat %d", req.GetId())
	}
	return statToProto(&m), nil
}

func (r *statRepository) GetStats(ctx context.Context, req *stat.GetStatsRequest) (*stat.GetStatsResponse, error) {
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

	q := r.db.WithContext(ctx).Model(&model.Stat{})
	if req.Search != nil && req.GetSearch() != "" {
		like := "%" + req.GetSearch() + "%"
		q = q.Where("name ILIKE ? OR description ILIKE ? OR formula ILIKE ?", like, like, like)
	}

	var total int64
	if err := q.Count(&total).Error; err != nil {
		return nil, Wrap(err, "count stats")
	}

	var rows []model.Stat
	if err := q.Order("id DESC").Offset(skip).Limit(take).Find(&rows).Error; err != nil {
		return nil, Wrap(err, "list stats")
	}

	out := make([]*stat.Stat, 0, len(rows))
	for i := range rows {
		out = append(out, statToProto(&rows[i]))
	}
	return &stat.GetStatsResponse{Data: out, Total: int32(total)}, nil
}

func (r *statRepository) UpdateStat(ctx context.Context, req *stat.UpdateStatRequest) (*stat.Stat, error) {
	if req == nil {
		return nil, ErrReqNil
	}
	if req.GetId() == 0 {
		return nil, Requiredf("id")
	}

	updates := map[string]any{}
	if req.Name != nil {
		updates["name"] = req.GetName()
	}
	if req.Description != nil {
		updates["description"] = req.GetDescription()
	}
	if req.Formula != nil {
		updates["formula"] = req.GetFormula()
	}

	if len(updates) > 0 {
		res := r.db.WithContext(ctx).
			Model(&model.Stat{}).
			Where("id = ?", req.GetId()).
			Updates(updates)
		if res.Error != nil {
			return nil, Wrap(res.Error, "update stat %d", req.GetId())
		}
		if res.RowsAffected == 0 {
			return nil, NotFoundf("stat %d", req.GetId())
		}
	}

	var m model.Stat
	if err := r.db.WithContext(ctx).First(&m, req.GetId()).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, NotFoundf("stat %d", req.GetId())
		}
		return nil, Wrap(err, "reload stat %d", req.GetId())
	}
	return statToProto(&m), nil
}

func (r *statRepository) DeleteStat(ctx context.Context, req *stat.DeleteStatRequest) (*emptypb.Empty, error) {
	if req == nil {
		return nil, ErrReqNil
	}
	if req.GetId() == 0 {
		return nil, Requiredf("id")
	}

	res := r.db.WithContext(ctx).Delete(&model.Stat{}, req.GetId())
	if res.Error != nil {
		return nil, Wrap(res.Error, "delete stat %d", req.GetId())
	}
	if res.RowsAffected == 0 {
		return nil, NotFoundf("stat %d", req.GetId())
	}
	return &emptypb.Empty{}, nil
}

func (r *statRepository) CreateStatKit(ctx context.Context, req *stat.CreateStatKitRequest) (*stat.StatKit, error) {
	if req == nil {
		return nil, ErrReqNil
	}
	if req.GetName() == "" {
		return nil, Requiredf("name")
	}

	m := &model.StatKit{Name: req.GetName()}
	if err := r.db.WithContext(ctx).Create(m).Error; err != nil {
		return nil, Wrap(err, "create stat kit")
	}

	if ids := req.GetStatIds(); len(ids) > 0 {
		var stats []model.Stat
		if err := r.db.WithContext(ctx).Find(&stats, ids).Error; err != nil {
			return nil, Wrap(err, "load stats")
		}
		if len(stats) != len(ids) {
			return nil, ErrNotFound
		}
		if err := r.db.WithContext(ctx).
			Model(&model.StatKit{IdType: model.IdType{Id: m.Id}}).
			Association("Stats").Replace(stats); err != nil {
			return nil, Wrap(err, "replace stats")
		}
	}

	return r.GetStatKit(ctx, &stat.GetStatKitRequest{Id: int32(m.Id)})
}

func (r *statRepository) GetStatKit(ctx context.Context, req *stat.GetStatKitRequest) (*stat.StatKit, error) {
	if req == nil {
		return nil, ErrReqNil
	}
	if req.GetId() == 0 {
		return nil, Requiredf("id")
	}

	var m model.StatKit
	if err := r.db.WithContext(ctx).
		Preload("Stats").
		First(&m, req.GetId()).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, NotFoundf("stat kit %d", req.GetId())
		}
		return nil, Wrap(err, "get stat kit %d", req.GetId())
	}
	return statKitToProto(&m), nil
}

func (r *statRepository) GetStatKits(ctx context.Context, req *stat.GetStatKitsRequest) (*stat.GetStatKitsResponse, error) {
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

	q := r.db.WithContext(ctx).Model(&model.StatKit{})
	if req.Search != nil && req.GetSearch() != "" {
		like := "%" + req.GetSearch() + "%"
		q = q.Where("name ILIKE ?", like)
	}

	var total int64
	if err := q.Count(&total).Error; err != nil {
		return nil, Wrap(err, "count stat kits")
	}

	var rows []model.StatKit
	if err := q.Preload("Stats").Order("id DESC").Offset(skip).Limit(take).Find(&rows).Error; err != nil {
		return nil, Wrap(err, "list stat kits")
	}

	out := make([]*stat.StatKit, 0, len(rows))
	for i := range rows {
		out = append(out, statKitToProto(&rows[i]))
	}
	return &stat.GetStatKitsResponse{Data: out, Total: int32(total)}, nil
}

func (r *statRepository) UpdateStatKit(ctx context.Context, req *stat.UpdateStatKitRequest) (*stat.StatKit, error) {
	if req == nil {
		return nil, ErrReqNil
	}
	if req.GetId() == 0 {
		return nil, Requiredf("id")
	}

	updates := map[string]any{}
	if req.Name != nil {
		updates["name"] = req.GetName()
	}

	if len(updates) > 0 {
		res := r.db.WithContext(ctx).
			Model(&model.StatKit{}).
			Where("id = ?", req.GetId()).
			Updates(updates)
		if res.Error != nil {
			return nil, Wrap(res.Error, "update stat kit %d", req.GetId())
		}
		if res.RowsAffected == 0 {
			return nil, NotFoundf("stat kit %d", req.GetId())
		}
	}

	if ids := req.GetStatIds(); len(ids) > 0 {
		var stats []model.Stat
		if err := r.db.WithContext(ctx).Find(&stats, ids).Error; err != nil {
			return nil, Wrap(err, "load stats")
		}
		if len(stats) != len(ids) {
			return nil, ErrNotFound
		}
		if err := r.db.WithContext(ctx).
			Model(&model.StatKit{IdType: model.IdType{Id: int(req.GetId())}}).
			Association("Stats").Replace(stats); err != nil {
			return nil, Wrap(err, "replace stats")
		}
	}

	return r.GetStatKit(ctx, &stat.GetStatKitRequest{Id: req.GetId()})
}

func (r *statRepository) DeleteStatKit(ctx context.Context, req *stat.DeleteStatKitRequest) (*emptypb.Empty, error) {
	if req == nil {
		return nil, ErrReqNil
	}
	if req.GetId() == 0 {
		return nil, Requiredf("id")
	}

	res := r.db.WithContext(ctx).Delete(&model.StatKit{}, req.GetId())
	if res.Error != nil {
		return nil, Wrap(res.Error, "delete stat kit %d", req.GetId())
	}
	if res.RowsAffected == 0 {
		return nil, NotFoundf("stat kit %d", req.GetId())
	}
	return &emptypb.Empty{}, nil
}

func statToProto(m *model.Stat) *stat.Stat {
	if m == nil {
		return nil
	}
	return &stat.Stat{
		Id:          int32(m.Id),
		Name:        m.Name,
		Description: m.Description,
		Formula:     m.Formula,
	}
}

func statKitToProto(m *model.StatKit) *stat.StatKit {
	if m == nil {
		return nil
	}
	out := &stat.StatKit{
		Id:   int32(m.Id),
		Name: m.Name,
	}
	for i := range m.Stats {
		out.Stats = append(out.Stats, statToProto(&m.Stats[i]))
	}
	return out
}