package service

import (
	"context"
	"fmt"
	"log/slog"

	"math-platform/internal/logger"
)

func SendVerificationCode(ctx context.Context, to, code string) error {
	logger.Slog(ctx, slog.LevelInfo, "sending verification code", "to", to, "code", code)
	fmt.Printf("\n=== VERIFICATION CODE ===\nEmail: %s\nCode: %s\n========================\n\n", to, code)
	return nil
}
