package handlers

import (
	"context"
	"os"
	"strings"

	"github.com/golang-jwt/jwt/v5"
	"google.golang.org/grpc"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/metadata"
	"google.golang.org/grpc/status"
)

type contextKey string

const UserIDKey contextKey = "user_id"

var (
	NoMetadata = status.Error(codes.Unauthenticated, "missing metadata")
	BadToken   = status.Error(codes.Unauthenticated, "invalid authorization header")
)

func AuthInterceptor(ctx context.Context, req interface{}, info *grpc.UnaryServerInfo, handler grpc.UnaryHandler) (interface{}, error) {
	// validate JWT here
	// add user_id to context
	md, ok := metadata.FromIncomingContext(ctx)
	if !ok {
		return nil, NoMetadata
	}
	tokens := md["authorization"]
	if len(tokens) == 0 {
		return nil, NoMetadata
	}
	tok := tokens[0]
	tokenStr, match := strings.CutPrefix(tok, "Bearer ")
	if !match {
		return nil, BadToken
	}
	token, err := jwt.Parse(tokenStr, func(t *jwt.Token) (any, error) {
		if _, ok := t.Method.(*jwt.SigningMethodHMAC); !ok {
			return nil, status.Error(codes.Unauthenticated, "invalid token")
		}
		return []byte(os.Getenv("JWT_SECRET_KEY")), nil
	})
	if err != nil {
		return nil, status.Error(codes.Unauthenticated, "invalid token")
	}
	claims, ok := token.Claims.(jwt.MapClaims)
	if !ok || !token.Valid {
		return nil, status.Error(codes.Unauthenticated, "invalid token")
	}
	userId := claims["user_id"].(string)
	ctx = context.WithValue(ctx, UserIDKey, userId)
	return handler(ctx, req)
}
