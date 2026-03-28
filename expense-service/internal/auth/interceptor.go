package auth

import (
	"context"
	"strings"

	"google.golang.org/grpc"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/metadata"
	"google.golang.org/grpc/status"
)

func ExtractUserIDFromToken(ctx context.Context) (string, error) {
	md, ok := metadata.FromIncomingContext(ctx)
	if !ok {
		return "", status.Error(codes.Unauthenticated, "missing metadata")
	}

	tokens := md.Get("authorization")
	if len(tokens) == 0 {
		return "", status.Error(codes.Unauthenticated, "missing authorization token")
	}

	tokenString := strings.TrimPrefix(tokens[0], "Bearer ")
	if tokenString == tokens[0] {
		return "", status.Error(codes.Unauthenticated, "invalid token format")
	}

	userID, err := ValidateToken(tokenString)
	if err != nil {
		return "", status.Error(codes.Unauthenticated, "invalid token")
	}

	return userID, nil
}

func UnaryAuthInterceptor(ctx context.Context, req interface{}, info *grpc.UnaryServerInfo, handler grpc.UnaryHandler) (interface{}, error) {
	userID, err := ExtractUserIDFromToken(ctx)
	if err != nil {
		return nil, err
	}

	ctx = context.WithValue(ctx, "user_id", userID)

	return handler(ctx, req)
}
