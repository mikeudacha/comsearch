package grpc

import (
	"context"

	searchpb "comsearch/proto/search"
	"comsearch/search/core"
	"google.golang.org/protobuf/types/known/emptypb"
)

func NewServer(service core.Searcher) *Server {
	return &Server{service: service}
}

type Server struct {
	searchpb.UnimplementedSearchServer
	service core.Searcher
}

func (s *Server) Ping(_ context.Context, _ *emptypb.Empty) (*emptypb.Empty, error) {
	return &emptypb.Empty{}, nil
}

func (s *Server) Search(ctx context.Context, req *searchpb.SearchRequest) (*searchpb.SearchReply, error) {
	comics, err := s.service.Search(ctx, req.GetPhrase(), int(req.GetLimit()))
	if err != nil {
		return nil, err
	}

	result := make([]*searchpb.Comic, len(comics))
	for i, c := range comics {
		result[i] = &searchpb.Comic{
			Id:  int32(c.ID),
			Url: c.URL,
		}
	}

	return &searchpb.SearchReply{Comics: result}, nil
}

func (s *Server) SearchIndex(ctx context.Context, req *searchpb.SearchRequest) (*searchpb.SearchReply, error) {
	comics, err := s.service.SearchIndex(ctx, req.GetPhrase(), int(req.GetLimit()))
	if err != nil {
		return nil, err
	}

	result := make([]*searchpb.Comic, len(comics))
	for i, c := range comics {
		result[i] = &searchpb.Comic{
			Id:  int32(c.ID),
			Url: c.URL,
		}
	}

	return &searchpb.SearchReply{Comics: result}, nil
}
