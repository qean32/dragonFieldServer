package service

import (
	"context"

	"google.golang.org/protobuf/types/known/emptypb"

	tag "dragonfieldserver/pkg/api/tag"
	"dragonfieldserver/pkg/repository"
)

type TagServer struct {
	tag.UnimplementedTagServiceServer
	repo repository.TagRepository
}

func NewTagServer(repo repository.TagRepository) *TagServer {
	return &TagServer{repo: repo}
}

func (s *TagServer) CreateTag(ctx context.Context, req *tag.CreateTagRequest) (*tag.Tag, error) {
	return s.repo.CreateTag(ctx, req)
}

func (s *TagServer) GetTags(ctx context.Context, req *tag.GetTagsRequest) (*tag.GetTagsResponse, error) {
	return s.repo.GetTags(ctx, req)
}

func (s *TagServer) DeleteTag(ctx context.Context, req *tag.DeleteTagRequest) (*emptypb.Empty, error) {
	return s.repo.DeleteTag(ctx, req)
}
