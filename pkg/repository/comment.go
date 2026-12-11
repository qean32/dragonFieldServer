package repository

import (
	"context"
	"errors"

	"google.golang.org/protobuf/types/known/emptypb"
	"google.golang.org/protobuf/types/known/timestamppb"
	"gorm.io/gorm"

	comment "dfserver/gen/api/comment"
	file "dfserver/gen/api/file"
	authpkg "dfserver/pkg/auth"
	"dfserver/pkg/model"
)

type CommentRepository interface {
	CreateComment(context.Context, *comment.CreateCommentRequest) (*comment.Comment, error)
	DeleteComment(context.Context, *comment.DeleteCommentRequest) (*emptypb.Empty, error)
}

type commentRepository struct {
	db      *gorm.DB
	storage FileStorage
}

func NewCommentRepository(db *gorm.DB, storage FileStorage) CommentRepository {
	return &commentRepository{db: db, storage: storage}
}

var _ CommentRepository = (*commentRepository)(nil)

func (r *commentRepository) CreateComment(ctx context.Context, req *comment.CreateCommentRequest) (*comment.Comment, error) {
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

	commentFiles := req.GetFiles()
	fileUploads := make([]*file.FileUpload, 0, len(commentFiles))
	for _, cf := range commentFiles {
		fileUploads = append(fileUploads, &file.FileUpload{
			Filename: cf.GetFilename(),
			MimeType: cf.GetMimeType(),
			Content:  cf.GetContent(),
		})
	}
	files, err := r.saveFiles(ctx, fileUploads)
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
		r.cleanupFiles(ctx, files)
		return nil, Wrap(err, "create comment")
	}

	return r.reload(ctx, m.Id)
}

func (r *commentRepository) DeleteComment(ctx context.Context, req *comment.DeleteCommentRequest) (*emptypb.Empty, error) {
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

	r.cleanupFiles(ctx, m.Files)

	return &emptypb.Empty{}, nil
}

func (r *commentRepository) reload(ctx context.Context, id int) (*comment.Comment, error) {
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

func (r *commentRepository) saveFiles(ctx context.Context, files []*file.FileUpload) ([]string, error) {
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

func (r *commentRepository) cleanupFiles(ctx context.Context, files []string) {
	if r.storage == nil {
		return
	}
	for _, u := range files {
		_ = r.storage.Delete(ctx, u)
	}
}

func commentToProto(m *model.Comment) (*comment.Comment, error) {
	if m == nil {
		return nil, nil
	}
	out := &comment.Comment{
		Id:        int32(m.Id),
		CardId:    int32(m.CardId),
		AuthorId:  int32(m.AuthorId),
		Message:   m.Message,
		Files:     m.Files,
		CreatedAt: timestamppb.New(m.CreatedAt),
		UpdatedAt: timestamppb.New(m.UpdatedAt),
	}
	if m.Author != nil {
		out.Author = userToPublicProto(m.Author)
	}
	return out, nil
}
