package eventstore

import (
	"context"
	"crypto/sha256"
	"encoding/hex"

	"github.com/google/uuid"
)

type contextKey string

const (
	requestIDKey      contextKey = "request_id"
	idempotencyKeyKey contextKey = "idempotency_key"
)

func WithRequestID(ctx context.Context, requestID string) context.Context {
	return context.WithValue(ctx, requestIDKey, requestID)
}

func RequestIDFromContext(ctx context.Context) string {
	if value, ok := ctx.Value(requestIDKey).(string); ok && value != "" {
		return value
	}
	return ""
}

func WithIdempotencyKey(ctx context.Context, key string) context.Context {
	return context.WithValue(ctx, idempotencyKeyKey, key)
}

func IdempotencyKeyFromContext(ctx context.Context) string {
	if value, ok := ctx.Value(idempotencyKeyKey).(string); ok && value != "" {
		return value
	}
	return ""
}

func IdempotencyKey(ctx context.Context, prefix string) string {
	parent := IdempotencyKeyFromContext(ctx)
	if parent == "" {
		return prefix + ":" + uuid.NewString()
	}
	sum := sha256.Sum256([]byte(parent + "\n" + prefix))
	return parent + ":" + hex.EncodeToString(sum[:])
}

func NewID(ctx context.Context, kind string) string {
	parent := IdempotencyKeyFromContext(ctx)
	if parent == "" {
		return uuid.NewString()
	}
	return uuid.NewSHA1(uuid.NameSpaceOID, []byte(kind+"\n"+parent)).String()
}

func CommandKey(ctx context.Context, aggregateType, aggregateID, eventType string) string {
	return IdempotencyKey(ctx, aggregateType+":"+aggregateID+":"+eventType)
}
