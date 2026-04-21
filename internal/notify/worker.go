package notify

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"runtime"
	"sync"
)

// Event is one unit of notification work.
type Event struct {
	Kind    string // "order.paid", "order.cancelled", ...
	UserID  string
	OrderID string
	Amount  int64
	Note    string
}

// Sink is the outbound side (email, SMS, push). Concrete sinks live
// outside this sample — the fanout pattern is what matters.
type Sink interface {
	Deliver(ctx context.Context, e Event) error
}

// ErrQueueFull is returned by Enqueue when the buffered channel is at
// capacity. Handlers translate this to a 503 rather than blocking the
// request goroutine.
var ErrQueueFull = errors.New("notification queue full")

// Enqueuer is the handler-facing entry point. Thin wrapper over a
// buffered channel so producers can't block.
type Enqueuer struct {
	ch chan Event
}

// NewEnqueuer constructs an Enqueuer backed by a buffered channel of
// `bufferSize` (256 is typical).
func NewEnqueuer(bufferSize int) *Enqueuer {
	return &Enqueuer{ch: make(chan Event, bufferSize)}
}

// Enqueue pushes an event non-blockingly. Returns ErrQueueFull when
// the buffer is saturated.
func (e *Enqueuer) Enqueue(ev Event) error {
	select {
	case e.ch <- ev:
		return nil
	default:
		return fmt.Errorf("Enqueue: %w", ErrQueueFull)
	}
}

// Channel exposes the underlying channel for a Worker to consume.
// Package-private intent: only the Worker below should read from it.
func (e *Enqueuer) Channel() <-chan Event {
	return e.ch
}

// Worker is the fan-out consumer. It owns N goroutines that read from
// the Enqueuer's channel and deliver via the given Sink. Shutdown is
// context-driven; Wait blocks until all goroutines drain.
type Worker struct {
	source <-chan Event
	sink   Sink
	log    *slog.Logger
	n      int

	wg     sync.WaitGroup
	once   sync.Once
	closed chan struct{}
}

// NewWorker constructs a Worker with `n` parallel consumers. Pass n <= 0
// for runtime.NumCPU().
func NewWorker(source <-chan Event, sink Sink, log *slog.Logger, n int) *Worker {
	if n <= 0 {
		n = runtime.NumCPU()
	}
	if log == nil {
		log = slog.Default()
	}
	return &Worker{
		source: source,
		sink:   sink,
		log:    log,
		n:      n,
		closed: make(chan struct{}),
	}
}

// Start spawns the fan-out goroutines. They exit when ctx is cancelled
// OR when the source channel is closed.
func (w *Worker) Start(ctx context.Context) {
	w.wg.Add(w.n)
	for i := 0; i < w.n; i++ {
		id := i
		go w.loop(ctx, id)
	}
}

// loop is the per-worker event-processing loop.
func (w *Worker) loop(ctx context.Context, id int) {
	defer w.wg.Done()
	for {
		select {
		case <-ctx.Done():
			w.log.Info("notify.Worker: ctx cancelled", "worker", id)
			return
		case ev, ok := <-w.source:
			if !ok {
				w.log.Info("notify.Worker: source closed", "worker", id)
				return
			}
			if err := w.sink.Deliver(ctx, ev); err != nil {
				// Never crash on delivery error — log and continue.
				w.log.Error(
					"notify.Worker: deliver failed",
					"worker", id,
					"kind", ev.Kind,
					"err", err,
				)
			}
		}
	}
}

// Wait blocks until all worker goroutines have returned.
func (w *Worker) Wait() {
	w.wg.Wait()
	w.once.Do(func() { close(w.closed) })
}
