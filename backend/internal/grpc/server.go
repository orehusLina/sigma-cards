package grpcclient

import (
	"strings"

	"github.com/google/uuid"
	"go.uber.org/zap"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/metadata"
	"google.golang.org/grpc/status"

	jwtpkg "github.com/sigmacards/backend/pkg/jwt"
	pb "github.com/sigmacards/backend/proto/gen"
)

// Server implements pb.CardGenerationServiceServer.
// Flutter clients connect here; the server validates the JWT from gRPC metadata
// and proxies generation requests to the ML service via the gRPC Client.
type Server struct {
	pb.UnimplementedCardGenerationServiceServer
	mlClient *Client
	jwtMgr   *jwtpkg.Manager
	logger   *zap.Logger
}

func NewServer(mlClient *Client, jwtMgr *jwtpkg.Manager, logger *zap.Logger) *Server {
	return &Server{
		mlClient: mlClient,
		jwtMgr:   jwtMgr,
		logger:   logger,
	}
}

// GenerateCards handles an inbound Flutter gRPC call.
// It authenticates the JWT, then proxies to the ML service and streams
// GenerateCardsStreamResponse messages back to Flutter.
func (s *Server) GenerateCards(
	req *pb.GenerateCardsRequest,
	stream pb.CardGenerationService_GenerateCardsServer,
) error {
	userID, err := s.authenticateStream(stream)
	if err != nil {
		return err
	}

	s.logger.Info("grpc GenerateCards",
		zap.Stringer("user_id", userID),
		zap.Uint32("count", req.Count),
		zap.String("deck_id", req.DeckId),
	)

	// Notify Flutter that generation has started.
	if sendErr := stream.Send(&pb.GenerateCardsStreamResponse{
		Status: &pb.StatusMessage{Message: "generation_started"},
	}); sendErr != nil {
		return sendErr
	}

	ctx := stream.Context()

	// Proxy to ML and forward each callback as a stream message.
	mlErr := s.mlClient.StreamGeneration(
		ctx,
		req.Text,
		req.Count,
		req.DeckId,
		func(card *pb.GeneratedCard) {
			if err := stream.Send(&pb.GenerateCardsStreamResponse{
				Card: card,
			}); err != nil {
				s.logger.Warn("grpc send card failed", zap.Error(err))
			}
		},
		func(msg string) {
			if err := stream.Send(&pb.GenerateCardsStreamResponse{
				Status: &pb.StatusMessage{Message: msg},
			}); err != nil {
				s.logger.Warn("grpc send status failed", zap.Error(err))
			}
		},
		func(id string) {
			if err := stream.Send(&pb.GenerateCardsStreamResponse{
				GenerationId: &pb.GenerationIdMessage{GenerationId: id},
			}); err != nil {
				s.logger.Warn("grpc send generation_id failed", zap.Error(err))
			}
		},
	)

	if mlErr != nil {
		// Surface ML error to Flutter via the stream, then close cleanly.
		_ = stream.Send(&pb.GenerateCardsStreamResponse{
			Error: &pb.ErrorMessage{Message: mlErr.Error()},
		})
		return nil
	}

	// Signal successful completion.
	return stream.Send(&pb.GenerateCardsStreamResponse{
		Completed: &pb.CompletedMessage{StoppedByUser: false},
	})
}

// authenticateStream extracts and validates the Bearer JWT from gRPC metadata.
func (s *Server) authenticateStream(stream pb.CardGenerationService_GenerateCardsServer) (uuid.UUID, error) {
	md, ok := metadata.FromIncomingContext(stream.Context())
	if !ok {
		return uuid.Nil, status.Error(codes.Unauthenticated, "missing metadata")
	}

	vals := md.Get("authorization")
	if len(vals) == 0 {
		return uuid.Nil, status.Error(codes.Unauthenticated, "missing authorization header")
	}

	tokenStr := strings.TrimPrefix(vals[0], "Bearer ")
	claims, err := s.jwtMgr.Parse(tokenStr)
	if err != nil {
		return uuid.Nil, status.Error(codes.Unauthenticated, "invalid token")
	}

	return claims.UserID, nil
}
