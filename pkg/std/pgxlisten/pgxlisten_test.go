package pgxlisten

import (
	"context"
	"errors"
	"fmt"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
)

func TestMain(m *testing.M) {
	// do not run tests for now
}

// suite is a helper struct for run a test with a pgx connection pool.
type suite struct {
	*pgxpool.Pool

	l               *Listener
	listenCtx       context.Context
	listenCtxCancel context.CancelFunc

	done         chan struct{}
	listenExeced chan struct{}

	// errors returned during test execution
	emx  sync.Mutex
	errs []error
}

func newSuite(t testing.TB, options ...Option) *suite {
	t.Helper()
	pool, err := pgxpool.New(t.Context(), "postgres://postgres:@localhost:5432/postgres")
	if err != nil {
		t.Fatalf("unable to create connection pool: %v", err)
	}
	t.Cleanup(pool.Close)

	ctx, cancel := context.WithCancel(t.Context())
	t.Cleanup(cancel)

	listener := NewListener(PgxPoolConnector(pool), options...)

	s := &suite{
		Pool:            pool,
		l:               listener,
		listenCtx:       ctx,
		listenCtxCancel: cancel,
		done:            make(chan struct{}),
		listenExeced:    make(chan struct{}),
	}

	listener.listenExeced = func() {
		close(s.listenExeced)
	}

	t.Cleanup(func() {
		if len(s.errs) > 0 {
			t.Errorf("errors during test execution:")
			for _, err := range s.errs {
				t.Errorf(" - %v", err)
			}
		}
	})
	return s
}

func (s *suite) error(err error) {
	s.emx.Lock()
	s.errs = append(s.errs, err)
	s.emx.Unlock()
}

func (s *suite) notify(t *testing.T, channel, payload string) {
	t.Helper()
	_, err := s.Exec(t.Context(), `select pg_notify($1, $2)`, channel, payload)
	if err != nil {
		t.Fatalf("failed to send notification %q to channel %s: %v", payload, channel, err)
	}
}

func (s *suite) register(t *testing.T, th *testHandler) {
	if err := s.l.Handle(th.channel, th); err != nil {
		t.Fatalf("failed to register handler %q: %v", th.channel, err)
	}
}

func (s *suite) close(t *testing.T) {
	t.Helper()
	s.listenCtxCancel()

	ctx, cancel := context.WithTimeout(t.Context(), 5*time.Second)
	defer cancel()

	if err := s.l.Close(ctx); err != nil {
		t.Fatalf("failed to close listener: %v", err)
	}

	select {
	case <-s.done:
	case <-time.After(5 * time.Second):
		t.Fatal("listen did not stop")
	}
}

func (s *suite) listen(t *testing.T) {
	t.Helper()
	go func() {
		defer close(s.done)

		if err := s.l.Listen(s.listenCtx); err != nil &&
			!errors.Is(err, context.DeadlineExceeded) &&
			!errors.Is(err, context.Canceled) {
			s.error(err)
		}
	}()
	s.waitListenExeced(t)
}

func (s *suite) waitListenExeced(t *testing.T) {
	t.Helper()
	select {
	case <-s.listenExeced:
	case <-time.After(5 * time.Second):
		t.Fatal("listen did not start in time")
	}
}

type testHandler struct {
	channel string
	ch      chan *Notification
	counter atomic.Int64
	err     error
	panic   bool
}

func newTestHandler(channel string, buffer int) *testHandler {
	return &testHandler{
		channel: channel,
		ch:      make(chan *Notification, buffer),
	}
}

func (th *testHandler) recv(t *testing.T) *Notification {
	t.Helper()
	select {
	case n := <-th.ch:
		if n.Channel != th.channel {
			t.Fatalf("received notification for unexpected channel: got %q, want %q", n.Channel, th.channel)
		}
		return n
	case <-time.After(5 * time.Second):
		t.Fatal("did not receive notification in time")
		return nil
	}
}

func (th *testHandler) HandleNotification(ctx context.Context, n *Notification) error {
	th.counter.Add(1)
	select {
	case th.ch <- n:
	case <-ctx.Done():
	}

	if th.panic {
		panic("panic")
	}
	return th.err
}

func TestListenChannel(t *testing.T) {
	s := newSuite(t)
	th := newTestHandler("test_channel", 0)
	s.register(t, th)
	s.listen(t)

	payload := "test_payload"
	s.notify(t, th.channel, payload)

	if n := th.recv(t); n.Payload != payload {
		t.Fatalf("unexpected notification: %+v", n)
	}
	if c := th.counter.Load(); c != 1 {
		t.Fatalf("unexpected notification count: got %d, want 1", c)
	}

	s.close(t)
}

func TestListenChannels(t *testing.T) {
	s := newSuite(t)

	const n = 100 // number of channels

	ch := make(chan *Notification, n)

	ths := make([]*testHandler, n)
	for i := range n {
		ths[i] = &testHandler{
			channel: fmt.Sprintf("test_channel_%d", i),
			ch:      ch,
		}
		s.register(t, ths[i])
	}

	s.listen(t)

	for _, th := range ths {
		s.notify(t, th.channel, "test_payload")
	}

	for range n {
		select {
		case <-ch:
		case <-time.After(5 * time.Second):
			t.Fatal("did not receive notification in time")
		}
	}

	s.close(t)
}

func TestListenErrorHandler(t *testing.T) {
	terr := errors.New("test error")

	var errorHandlerCalled atomic.Bool
	s := newSuite(t,
		WithErrorHandler(func(ctx context.Context, err error) {
			// only process the first error which should be from the handler
			if errorHandlerCalled.Load() {
				return
			}

			if !errors.Is(err, terr) {
				t.Fatalf("unexpected error in error handler: %v", err)
			}
			errorHandlerCalled.Store(true)
		}),
	)

	th := &testHandler{
		channel: "test_channel",
		ch:      make(chan *Notification, 1),
		err:     terr,
	}
	s.register(t, th)
	s.listen(t)
	s.notify(t, th.channel, "test_payload")
	th.recv(t)
	s.close(t)

	if !errorHandlerCalled.Load() {
		t.Fatal("error handler was not called")
	}
}

func TestListenPanicHandler(t *testing.T) {
	var panicHandlerCalled atomic.Bool
	s := newSuite(t,
		WithPanicHandler(func(ctx context.Context, err *PanicError) {
			panicHandlerCalled.Store(true)
			if err == nil || err.Value != "panic" {
				t.Fatalf("unexpected panic error in panic handler: %v", err)
			}
			if err.Notification.Channel != "test_channel" {
				t.Fatalf("unexpected channel in panic error: %v", err.Notification.Channel)
			}
			if err.Notification.Payload != "test_payload" {
				t.Fatalf("unexpected channel in panic error: %v", err.Notification.Channel)
			}
		}),
	)

	th := &testHandler{
		channel: "test_channel",
		ch:      make(chan *Notification, 1),
		panic:   true,
	}
	s.register(t, th)
	s.listen(t)
	s.notify(t, th.channel, "test_payload")
	th.recv(t)
	s.close(t)

	if !panicHandlerCalled.Load() {
		t.Fatal("panic handler was not called")
	}
}

func TestListenSkipFull(t *testing.T) {
	s := newSuite(
		t,
		WithDefaultBufferSize(1),
	)
	th := newTestHandler("test_channel", 0)
	s.register(t, th)
	s.listen(t)

	s.notify(t, th.channel, "test_payload")

	for range 1000 {
		// this one should be skipped, because the th.ch is not buffered
		// and the recv is not called yet
		s.notify(t, th.channel, "test_payload")
	}

	if c := th.counter.Load(); c != 1 {
		t.Fatalf("unexpected notification count: got %d, want 1", c)
	}

	s.close(t)
}

func TestListenConnectionReconnect(t *testing.T) {
	s := newSuite(t, WithReconnectDelay(-1))
	th := newTestHandler("test_channel", 0)
	s.register(t, th)
	s.listen(t)

	s.Reset()
	s.waitListenExeced(t)

	payload := "test_payload"
	s.notify(t, th.channel, payload)

	if n := th.recv(t); n.Payload != payload {
		t.Fatalf("unexpected notification: %+v", n)
	}
	if c := th.counter.Load(); c != 1 {
		t.Fatalf("unexpected notification count: got %d, want 1", c)
	}

	s.close(t)
}

func TestListenErrors(t *testing.T) {
	s := newSuite(t)

	t.Run("empty channel", func(t *testing.T) {
		if err := s.l.Handle("", nil); err == nil {
			t.Fatalf("error expected")
		}
	})

	t.Run("nil handler", func(t *testing.T) {
		if err := s.l.Handle("test_channel", nil); err == nil {
			t.Fatalf("error expected")
		}
	})

	t.Run("listen without any handler", func(t *testing.T) {
		if err := s.l.Listen(t.Context()); err == nil {
			t.Fatalf("error expected")
		}
	})

	t.Run("handler register twice", func(t *testing.T) {
		h := func(ctx context.Context, notification *Notification) error { return nil }

		if err := s.l.Handle("test_channel", HandlerFunc(h)); err != nil {
			t.Fatalf("failed to register handler: %v", err)
		}

		if err := s.l.Handle("test_channel", HandlerFunc(h)); err == nil {
			t.Fatalf("error expected")
		}
	})

	t.Run("close not started listener ", func(t *testing.T) {
		if err := s.l.Close(t.Context()); err != nil {
			t.Fatalf("failed to close listener: %v", err)
		}
	})
}

func TestListenOptions(t *testing.T) {
	s := newSuite(t,
		WithErrorHandler(func(ctx context.Context, err error) {}),
		WithPanicHandler(func(ctx context.Context, err *PanicError) {}),
		WithReconnectDelay(1*time.Hour),
		WithDefaultBufferSize(20),
		WithChannelBufferSize("test_channel", 10),
		WithSkipOnFull(false),
		WithChannelSkipOnFull("test_channel", true),
	)

	if s.l.errorHandler == nil {
		t.Fatalf("errorHandler must be non-nil")
	}
	if s.l.panicHandler == nil {
		t.Fatalf("panicHandler must be non-nil")
	}
	if s.l.reconnectDelay != 1*time.Hour {
		t.Fatalf("reconnectDelay must eq 1 time.Hour")
	}
	if s.l.defaultChannelBufferSize != 20 {
		t.Fatalf("defaultChannelBufferSize must eq 20")
	}
	if s.l.channelsBufferSize["test_channel"] != 10 {
		t.Fatalf("channelsBufferSize[test_channel] must eq 10")
	}
	if s.l.skipOnFull != false {
		t.Fatalf("skipOnFull must eq false")
	}
	if s.l.channelSkipOnFull["test_channel"] != true {
		t.Fatalf("channelSkipOnFull[test_channel] must eq true")
	}
}
