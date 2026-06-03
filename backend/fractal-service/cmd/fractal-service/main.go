package main

import (
	"context"
	"log"
	"os"
	"os/signal"

	"github.com/ykshvn/ad-hoc/fractal-service/internal/app"
	"github.com/ykshvn/ad-hoc/fractal-service/internal/logger"
	"go.uber.org/zap"
)

func main() {
	l, err := logger.NewLogger()
	if err != nil {
		log.Fatal(err)
	}
	defer l.Sync()

	if err := realMain(l); err != nil {
		l.Error(err.Error())
	}
}

func realMain(log *zap.Logger) error {
	ctx, cancel := signal.NotifyContext(context.Background(), os.Interrupt)
	defer cancel()

	// app := app.NewApp(l)

	return app.Run(ctx, log)
}
