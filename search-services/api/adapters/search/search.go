package search

import (
	"context"
	"log/slog"

	"comsearch/api/core"
	searchpb "comsearch/proto/search"
	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials/insecure"
	"google.golang.org/protobuf/types/known/emptypb"
)

type Client struct {
	log    *slog.Logger
	client searchpb.SearchClient
}

func NewClient(address string, log *slog.Logger) (*Client, error) {
	conn, err := grpc.NewClient(address, grpc.WithTransportCredentials(insecure.NewCredentials()))
	if err != nil {
		return nil, err
	}
	return &Client{
		client: searchpb.NewSearchClient(conn),
		log:    log,
	}, nil
}

func (c Client) Ping(ctx context.Context) error {
	_, err := c.client.Ping(ctx, &emptypb.Empty{})
	return err
}

func (c Client) Search(ctx context.Context, phrase string, limit int) ([]core.Comics, error) {
	resp, err := c.client.Search(ctx, &searchpb.SearchRequest{
		Phrase: phrase,
		Limit:  int32(limit),
	})
	if err != nil {
		return nil, err
	}

	comics := make([]core.Comics, len(resp.GetComics()))
	for i, c := range resp.GetComics() {
		comics[i] = core.Comics{
			ID:  int(c.GetId()),
			URL: c.GetUrl(),
		}
	}

	return comics, nil
}

func (c Client) SearchIndex(ctx context.Context, phrase string, limit int) ([]core.Comics, error) {
	resp, err := c.client.SearchIndex(ctx, &searchpb.SearchRequest{
		Phrase: phrase,
		Limit:  int32(limit),
	})
	if err != nil {
		return nil, err
	}

	comics := make([]core.Comics, len(resp.GetComics()))
	for i, c := range resp.GetComics() {
		comics[i] = core.Comics{
			ID:  int(c.GetId()),
			URL: c.GetUrl(),
		}
	}

	return comics, nil
}
