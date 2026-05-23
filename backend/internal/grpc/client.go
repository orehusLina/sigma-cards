package grpcclient

import (
	"context"
	"fmt"
	"io"

	"go.uber.org/zap"
	googlegrpc "google.golang.org/grpc"
	"google.golang.org/grpc/credentials/insecure"

	pb "github.com/sigmacards/backend/proto/gen"
)

// Client wraps the gRPC connection to the ML service.
type Client struct {
	conn   *googlegrpc.ClientConn
	svc    pb.CardGenerationServiceClient
	logger *zap.Logger
}

func NewClient(addr string, logger *zap.Logger) (*Client, error) {
	conn, err := googlegrpc.NewClient(addr, googlegrpc.WithTransportCredentials(insecure.NewCredentials()))
	if err != nil {
		return nil, err
	}
	return &Client{
		conn:   conn,
		svc:    pb.NewCardGenerationServiceClient(conn),
		logger: logger,
	}, nil
}

func (c *Client) Close() error {
	return c.conn.Close()
}

// StreamGeneration opens a server-streaming call to the ML service, sends the
// request and calls the provided callbacks for each response message received.
func (c *Client) StreamGeneration(
	ctx context.Context,
	text string,
	count uint32,
	deckID string,
	onCard func(card *pb.GeneratedCard),
	onStatus func(msg string),
	onGenerationID func(id string),
) error {
	stream, err := c.svc.GenerateCards(ctx, &pb.GenerateCardsRequest{
		Text:   text,
		Count:  count,
		DeckId: deckID,
	})
	if err != nil {
		return fmt.Errorf("grpc GenerateCards: %w", err)
	}

	for {
		resp, err := stream.Recv()
		if err == io.EOF {
			break
		}
		if err != nil {
			if ctx.Err() != nil {
				return ctx.Err()
			}
			return fmt.Errorf("grpc recv: %w", err)
		}

		switch {
		case resp.Status != nil:
			if onStatus != nil {
				onStatus(resp.Status.Message)
			}
		case resp.GenerationId != nil:
			if onGenerationID != nil {
				onGenerationID(resp.GenerationId.GenerationId)
			}
		case resp.Card != nil:
			if onCard != nil {
				onCard(resp.Card)
			}
		case resp.Completed != nil:
			c.logger.Info("grpc stream completed",
				zap.Bool("stopped_by_user", resp.Completed.StoppedByUser))
			return nil
		case resp.Error != nil:
			c.logger.Error("grpc stream error from ML",
				zap.String("msg", resp.Error.Message))
			return fmt.Errorf("ml error: %s", resp.Error.Message)
		}
	}

	return nil
}
