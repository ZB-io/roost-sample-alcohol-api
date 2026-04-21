// Command worker is a standalone notification worker (same package as
// the embedded worker in cmd/api — separated for horizontal scaling).
package main

import (
	"context"
	"log/slog"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/ZB-io/roost-sample-alcohol-api/internal/notify"
)

type logSink struct{ log *slog.Logger }

func (s *logSink) Deliver(_ context.Context, e notify.Event) error {
	s.log.Info("worker.Deliver", "kind", e.Kind, "order", e.OrderID)
	return nil
}

func main() {
	log := slog.New(slog.NewJSONHandler(os.Stdout, nil))
	ctx, cancel := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer cancel()

	// In production this reads from a shared bus (Kafka, NATS). Here we
	// just run a standalone Enqueuer to demonstrate the pattern.
	enq := notify.NewEnqueuer(256)
	worker := notify.NewWorker(enq.Channel(), &logSink{log: log}, log, 0)
	worker.Start(ctx)

	// Heartbeat loop: just shows an intent-to-tick select pattern.
	tick := time.NewTicker(30 * time.Second)
	defer tick.Stop()
	for {
		select {
		case <-ctx.Done():
			worker.Wait()
			log.Info("worker: bye")
			return
		case <-tick.C:
			log.Info("worker: heartbeat")
		}
	}
}
