package service

import (
	"context"

	"google.golang.org/protobuf/types/known/emptypb"

	tagv1 "dragonfieldserver/pkg/api/tagv1"
	"dragonfieldserver/pkg/repository"
)

type TagServer struct {
	tagv1.UnimplementedTagServiceServer
	repo repository.TagRepository
}

func NewTagServer(repo repository.TagRepository) *TagServer {
	return &TagServer{repo: repo}
}

func (s *TagServer) CreateTag(ctx context.Context, req *tagv1.CreateTagRequest) (*tagv1.Tag, error) {
	return s.repo.CreateTag(ctx, req)
}

func (s *TagServer) GetTags(ctx context.Context, req *tagv1.GetTagsRequest) (*tagv1.GetTagsResponse, error) {
	return s.repo.GetTags(ctx, req)
}

func (s *TagServer) DeleteTag(ctx context.Context, req *tagv1.DeleteTagRequest) (*emptypb.Empty, error) {
	return s.repo.DeleteTag(ctx, req)
}
