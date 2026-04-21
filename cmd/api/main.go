// Command api is the HTTP + gRPC server. See ARCHITECTURE.md.
package main

import (
	"context"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/ZB-io/roost-sample-alcohol-api/internal/auth"
	"github.com/ZB-io/roost-sample-alcohol-api/internal/compliance"
	"github.com/ZB-io/roost-sample-alcohol-api/internal/notify"
	"github.com/ZB-io/roost-sample-alcohol-api/internal/order"
	"github.com/ZB-io/roost-sample-alcohol-api/internal/payment"
	"github.com/ZB-io/roost-sample-alcohol-api/internal/user"
	"github.com/gin-gonic/gin"
)

// stdoutSink is a no-op sink so the build compiles without external deps.
type stdoutSink struct {
	log *slog.Logger
}

func (s *stdoutSink) Deliver(_ context.Context, e notify.Event) error {
	s.log.Info("notify.Deliver", "kind", e.Kind, "order", e.OrderID, "user", e.UserID)
	return nil
}

func main() {
	log := slog.New(slog.NewJSONHandler(os.Stdout, nil))

	secret := []byte(getEnv("JWT_SECRET", "change-me-dev-secret-at-least-32-bytes-long"))
	issuer := auth.NewTokenIssuer(secret)

	// Wire dependencies.
	repo := user.NewInMemoryRepo()
	gate := compliance.NewAgeGate(nil)
	users := user.NewService(repo, gate)
	stripe := payment.NewStripe(getEnv("STRIPE_KEY", ""))
	paypal := payment.NewPayPal(getEnv("PAYPAL_CLIENT", ""), getEnv("PAYPAL_SECRET", ""))
	family := order.NewProviderFamily(stripe, paypal, nil)

	enq := notify.NewEnqueuer(256)
	worker := notify.NewWorker(enq.Channel(), &stdoutSink{log: log}, log, 0)
	ctx, cancel := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer cancel()
	worker.Start(ctx)

	orders := order.NewService(users, family, enq)
	handler := order.NewHandler(orders, issuer)

	r := gin.New()
	r.Use(gin.Recovery())
	handler.Register(r)
	r.GET("/healthz", func(c *gin.Context) { c.JSON(http.StatusOK, gin.H{"ok": true}) })

	srv := &http.Server{
		Addr:         ":" + getEnv("PORT", "8080"),
		Handler:      r,
		ReadTimeout:  10 * time.Second,
		WriteTimeout: 15 * time.Second,
	}
	go func() {
		log.Info("http listening", "addr", srv.Addr)
		_ = srv.ListenAndServe()
	}()

	<-ctx.Done()
	shutdownCtx, shutdownCancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer shutdownCancel()
	_ = srv.Shutdown(shutdownCtx)
	worker.Wait()
	log.Info("bye")
}

func getEnv(key, def string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return def
}
