// Package pgxlisten provides a Listener that connects to a PostgreSQL server,
// listens for notifications, and dispatches them to handlers based on channel.
//
// It uses the github.com/jackc/pgx/v5 PostgreSQL driver.
//
// Example usage:
//
//	func run() error {
//		pool, err := pgxpool.New(context.Background(), "postgres://postgres:@localhost:5432/postgres")
//		if err != nil {
//			return err
//		}
//		defer pool.Close()
//		listener := NewListener(PgxPoolConnector(pool), options...)
//		if err := listener.Handle("channel_name", pgxlisten.HandlerFunc(handle)); err != nil {
//			return err
//		}
//
//		// call Listen in a separate goroutine or as the last thing in your main function
//		if err := listener.Listen(context.Background()); err != nil {
//			return err
//		}
//		return nil
//	}
//
//	func handle(ctx context.Context, n *pgxlisten.Notification) error {
//		fmt.Printf("received notification from channel %q: %q\n", n.Channel, n.Payload)
//		return nil
//	}
package pgxlisten

import (
	"cmp"
	"context"
	"errors"
	"fmt"
	"runtime"
	"sync"
	"sync/atomic"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

// Notification is a message received from the PostgreSQL LISTEN/NOTIFY system
type Notification struct {
	PID     uint32 // backend pid that sent the notification
	Channel string // channel from which notification was received
	Payload string // payload of the notification
}

// ErrChannelNotFound is returned when there's no handler registered for a channel.
var ErrChannelNotFound = errors.New("channel not found")

// HandleError is an error is pass to error handler when processing a notification fails.
type HandleError struct {
	Notification *Notification
	Err          error
}

// newHandleError creates a new HandleError.
func newHandleError(notification *Notification, err error) *HandleError {
	return &HandleError{
		Notification: notification,
		Err:          err,
	}
}

func (e *HandleError) Error() string {
	return fmt.Sprintf("pgxlisten: handle notification from channel %q: %v", e.Notification.Channel, e.Err)
}

func (e *HandleError) Unwrap() error {
	return e.Err
}

// PanicError is an error that contains the stack trace of
// a panic that occurred while processing a notification by a handler.
type PanicError struct {
	PCs          []uintptr
	Value        any
	Notification *Notification
}

func (e *PanicError) Error() string {
	return fmt.Sprintf("pgxlisten: panic while handling channel %q notification: %v", e.Notification.Channel, e.Value)
}

// Handler is the interface by which notifications are handled.
type Handler interface {
	// HandleNotification is synchronously called by Listener to handle a notification. If processing the notification can
	// take any significant amount of time this method should process it asynchronously (e.g. via goroutine with a
	// different database connection). If an error is returned it will be logged with the Listener.LogError function.
	HandleNotification(ctx context.Context, notification *Notification) error
}

// HandlerFunc is an adapter to allow use of a function as a Handler.
type HandlerFunc func(ctx context.Context, notification *Notification) error

// HandleNotification calls f(ctx, notification, conn).
func (f HandlerFunc) HandleNotification(ctx context.Context, notification *Notification) error {
	return f(ctx, notification)
}

// Connector is an interface that wraps the method to get a connection for the Listener.
type Connector interface {
	// Connect establishes or otherwise gets a connection for the exclusive use of the Listener.
	// Listener takes responsibility for closing any connection it receives. Connect is required.
	Connect(ctx context.Context) (*pgx.Conn, error)

	// Release is responsible to release any resources associated with the Connector.
	Release(ctx context.Context) error
}

// poolConnector is a Connector that uses a pgxpool.Pool to acquire a connection.
type poolConnector struct {
	pool *pgxpool.Pool

	conn *pgxpool.Conn
}

func (pc *poolConnector) Connect(ctx context.Context) (*pgx.Conn, error) {
	conn, err := pc.pool.Acquire(ctx)
	if err != nil {
		return nil, fmt.Errorf("pgxlisten pool acquire conn: %w", err)
	}
	pc.conn = conn
	return conn.Conn(), nil
}

func (pc *poolConnector) Release(ctx context.Context) error {
	if pc.conn != nil {
		pc.conn.Release()
		pc.conn = nil
	}
	return nil
}

// PgxPoolConnector creates a [Connector] that uses [pgxpool.Pool] to acquire a new connection.
func PgxPoolConnector(pool *pgxpool.Pool) Connector {
	if pool == nil {
		panic("pgxlisten: pool is nil")
	}

	return &poolConnector{pool: pool}
}

// executor holds a Handler and its associated channel and process notifications
// in a separate goroutine.
type executor struct {
	h Handler

	// channel is used to receive notifications and process them
	// in a separate goroutine, so notifications per each channel are processed
	// in parallel, but at the same time, notifications for the same channel
	// are processed one at a time, in order they were received from PostgreSQL.
	ch chan *Notification
}

// Listener connects to a PostgreSQL server, listens for notifications,
// and dispatches them to handlers based on channel.
type Listener struct {
	// connector is used to get a connection for the Listener.
	connector Connector

	// ctx and ctxCancelFunc are used to manage the lifecycle of the Listener.
	ctx           context.Context
	ctxCancelFunc context.CancelFunc

	// handlers maps a given channel to the Handler
	// that should be startedwhen a notification is received on that channel.
	handlers map[string]executor

	// see [WithErrorHandler] for details.
	errorHandler func(context.Context, error)

	// see [WithPanicHandler] for details.
	panicHandler func(context.Context, *PanicError)

	// see [WithReconnectDelay] for details.
	reconnectDelay time.Duration

	// defaultChannelBufferSize is the default size of the buffer
	// for every channel if not set explicitly via [WithChannelBuffer].
	//
	// Can be configured via [WithDefaultBufferSize].
	defaultChannelBufferSize int

	// see [WithChannelBufferSize] for details.
	channelsBufferSize map[string]int

	// see [WithSkipOnFull] for details.
	skipOnFull bool

	// see [WithChannelSkipOnFull] for details.
	channelSkipOnFull map[string]bool

	// started prevents further modification of the Listener after
	// Listen has been started.
	started atomic.Bool

	// closed indicates whether the Listener has been closed.
	closed atomic.Bool

	// done channel is used to synchronize shutdown of all goroutines
	// when Listener is closed.
	done chan struct{}

	// stopped is used to wait for all goroutines to stop processing notifications
	stopped sync.WaitGroup

	// listenExeced is called after exec listen is completed.
	// for now this is only used in tests.
	//
	// exposing this field is not considered part of the public API, because
	// if this function blocks, it will block the entire Listener
	listenExeced func()
}

// Option is a configuration option for [Listener].
type Option func(*Listener)

// WithErrorHandler sets the function that will be called when a non-fatal error occurs.
//
// errorHandler is called by [Listener.Listen] when a non-fatal error occurs.
// Most errors are non-fatal. For example, a database connection failure is considered
// non-fatal as it may be due to a temporary outage and the connection should be
// attempted again later. LogError is optional.
func WithErrorHandler(f func(context.Context, error)) Option {
	return func(l *Listener) {
		l.errorHandler = f
	}
}

// WithPanicHandler sets the function that will be called when a panic occurs
// while processing a notification by a handler.
//
// If panic handler is not set, then error handler is called with a [PanicError].
func WithPanicHandler(f func(context.Context, *PanicError)) Option {
	return func(l *Listener) {
		l.panicHandler = f
	}
}

// Default values for Listener options
const (
	// DefaultReconnectDelay is the default amount of time to wait before reconnecting
	// in case the connection to the database is lost.
	DefaultReconnectDelay = time.Minute

	// DefaultChannelBufferSize is the default size of the buffer
	// for every channel if not set explicitly via [WithChannelBuffer].
	DefaultChannelBufferSize = 1024

	// DefaultSkipOnFull controls whether to skip notifications
	// when the channel buffer is full.
	DefaultSkipOnFull = true
)

// WithReconnectDelay configures the amount of time to wait before reconnecting
// in case the connection to the database is lost.
//
// A negative value disables the timeout entirely.
// By default, the reconnect delay is [DefaultReconnectDelay].
func WithReconnectDelay(d time.Duration) Option {
	return func(l *Listener) {
		l.reconnectDelay = d
	}
}

// WithChannelBuffer sets the size of the buffer for given channel.
//
// By default, channels have [DefaultChannelBufferSize] or [WithDefaultBufferSize] size buffer.
// This option takes precedence over [WithDefaultBufferSize] for the given channel.
func WithChannelBufferSize(channel string, size int) Option {
	return func(l *Listener) {
		l.channelsBufferSize[channel] = size
	}
}

// WithDefaultBufferSize sets the default size of the buffer for every channel
func WithDefaultBufferSize(size int) Option {
	return func(l *Listener) {
		l.defaultChannelBufferSize = size
	}
}

// WithSkipOnFull configures the [Listener] to skip notifications
// when the channel buffer is full and cannot accept new notifications.
//
// This options can be used to avoid blocking the Listener when
// there's a slow notification handler.
//
// Similar to channel buffer size configuration, this option can be set
// globally for every channel, or per channel using [WithChannelSkipOnFull].
//
// By default, this option is set to [DefaultSkipOnFull].
func WithSkipOnFull(skip bool) Option {
	return func(l *Listener) {
		l.skipOnFull = skip
	}
}

// WithChannelSkipOnFull configures the [Listener] to skip notifications
// for the given channel when the channel buffer is full and cannot accept new notifications.
func WithChannelSkipOnFull(channel string, skip bool) Option {
	return func(l *Listener) {
		l.channelSkipOnFull[channel] = skip
	}
}

// NewListener creates a new [Listener] with the provided [Connector] and [Option]s.
//
// This function panics if connector is nil.
func NewListener(connector Connector, options ...Option) *Listener {
	if connector == nil {
		panic("pgxlisten: connector is nil")
	}

	l := &Listener{
		connector:                connector,
		handlers:                 make(map[string]executor),
		done:                     make(chan struct{}),
		reconnectDelay:           DefaultReconnectDelay,
		defaultChannelBufferSize: DefaultChannelBufferSize,
		channelsBufferSize:       make(map[string]int),
		skipOnFull:               DefaultSkipOnFull,
		channelSkipOnFull:        make(map[string]bool),
	}
	for _, option := range options {
		option(l)
	}
	return l
}

// Handle sets the handler for notifications sent to channel.
func (l *Listener) Handle(channel string, h Handler) error {
	if l.started.Load() {
		return errors.New("pgxlisten: cannot add handler after Listen has been started")
	}

	if channel == "" {
		return errors.New("pgxlisten: channel is empty")
	}

	if h == nil {
		return fmt.Errorf("pgxlisten: channel %q has nil handler", channel)
	}

	if _, ok := l.handlers[channel]; ok {
		return fmt.Errorf("pgxlisten: handler already registered for channel %q", channel)
	}

	channelSize := cmp.Or(l.channelsBufferSize[channel], l.defaultChannelBufferSize)
	l.handlers[channel] = executor{
		h:  h,
		ch: make(chan *Notification, channelSize),
	}
	return nil
}

// Listen listens for and handles notifications.
//
// Call to this method will block until the context is cancelled or a fatal error occurs.
// Listen always returns a non-nil error.
//
// Because Listen is intended to continue running even when there is a network or database outage
// most errors are not considered fatal. For example, if connecting to the database fails
// it will wait a while and try to reconnect.
func (l *Listener) Listen(ctx context.Context) error {
	if len(l.handlers) == 0 {
		return errors.New("pgxlisten: no handlers registered")
	}

	// first check is to make sure listen is not called multiple times
	// and return an error immediately.
	if l.started.Load() {
		return errors.New("pgxlisten: Listen has already been started")
	}

	// Using Store is not sufficient here as two goroutines could
	// call Listen at the same time and both see the old value of false.
	// Using Swap ensures only one will succeed.
	if l.started.Swap(true) {
		return errors.New("pgxlisten: Listen has already been started")
	}

	// add context cancellation to Listener context
	// so it can be cancelled when Listener is [Listener.Close]d
	l.ctx, l.ctxCancelFunc = context.WithCancel(ctx)
	defer l.ctxCancelFunc()

	l.startChannelProcessors()

	err := l.start()
	l.stopChannelProcessors()
	return err
}

// Close stops the [Listener] and waits for all goroutines to stop processing notifications.
//
// By default close will wait indefinitely for all goroutines to stop.
// This can be changed by providing a context with a timeout or deadline.
func (l *Listener) Close(ctx context.Context) error {
	if !l.started.Load() {
		// Listener was never started, nothing to close
		return nil
	}

	if l.closed.Swap(true) {
		return nil // already closed
	}

	// stop all processing
	l.ctxCancelFunc()
	close(l.done)

	ch := make(chan struct{})

	// wait for all goroutines to stop in a separate goroutine
	// so we can select on ctx.Done() and avoid deadlock.
	go func() {
		l.stopped.Wait()
		close(ch)
	}()

	select {
	case <-ctx.Done():
		return ctx.Err()
	case <-ch:
		return nil
	}
}

// start is the main loop that connects to the database as well as
// handles reconnections in case of connection loss.
func (l *Listener) start() error {
	for {
		err := l.listenAndNotify()
		if err != nil {
			l.error(l.ctx, err)
		}

		if l.reconnectDelay < 0 {
			// no delay for reconnect
			// check if context is done, by checking ctx.Err()
			if err := l.ctx.Err(); err != nil {
				return err
			}
			continue
		}

		select {
		case <-l.ctx.Done():
			return l.ctx.Err()
		case <-time.After(l.reconnectDelay):
		// try to reconnect
		case <-l.done:
			return nil
		}
	}
}

// listenAndNotify connects to the database, starts listening on all channels
// and dispatches notifications to the appropriate handlers.
func (l *Listener) listenAndNotify() error {
	conn, err := l.connector.Connect(l.ctx)
	if err != nil {
		return fmt.Errorf("pgxlisten connect error: %w", err)
	}

	defer func() {
		if err := conn.Close(l.ctx); err != nil {
			l.error(l.ctx, fmt.Errorf("pgxlisten close connection: %w", err))
		}

		if err := l.connector.Release(l.ctx); err != nil {
			l.error(l.ctx, fmt.Errorf("pgxlisten release connector: %w", err))
		}
	}()

	for channel := range l.handlers {
		_, err := conn.Exec(l.ctx, "listen "+pgx.Identifier{channel}.Sanitize())
		if err != nil {
			return fmt.Errorf("pgxlisten exec listen %q: %w", channel, err)
		}
	}

	if l.listenExeced != nil {
		l.listenExeced()
	}

	for {
		pgxnotification, err := conn.WaitForNotification(l.ctx)
		if err != nil {
			return fmt.Errorf("waiting for notification: %w", err)
		}

		if pgxnotification == nil {
			// this should never happen, but just in case let's be safe
			continue
		}

		notification := &Notification{
			PID:     pgxnotification.PID,
			Channel: pgxnotification.Channel,
			Payload: pgxnotification.Payload,
		}

		if h, ok := l.handlers[notification.Channel]; ok {
			skip := cmp.Or(l.channelSkipOnFull[notification.Channel], l.skipOnFull)
			if skip {
				select {
				case h.ch <- notification:
				default:
					continue // skip notification
				}
			} else {
				h.ch <- notification
			}
		} else {
			l.error(l.ctx, newHandleError(notification, ErrChannelNotFound))
		}
	}
}

// startChannelProcessors starts a goroutine for each channel
func (l *Listener) startChannelProcessors() {
	// this wait group is used to reduce the chance of processor
	// not being started before notifications are received.
	//
	// this is not a big issue, as the notification channels
	// are buffered, but this makes the time between processor
	// and potential notification even shorter.
	var wg sync.WaitGroup

	for channel := range l.handlers {
		wg.Add(1)
		go func() {
			wg.Done()
			l.startChannelProcessor(channel)
		}()
	}

	wg.Wait() // wait for all channel processors to be registered
}

// stopChannelProcessor closes the all notification channels.
//
// this method must be called when the Listener is stopped to avoid
// sending notifications to a closed channel.
func (l *Listener) stopChannelProcessors() {
	for _, h := range l.handlers {
		close(h.ch)
	}
}

// startChannelProcessor starts a loop that processes notifications for the given channel.
//
// this method is expected to be called in a separate goroutine.
func (l *Listener) startChannelProcessor(channel string) {
	handler := l.handlers[channel]

	l.stopped.Add(1)
	defer l.stopped.Done()

	for {
		// due to nature of select (case order is not guaranteed),
		// we need to check l.done in a separate select to give
		// close/shutdown the higier priority
		//
		// without this check, the notification channel can
		// receive notifications even the done channel is closed
		//
		// there might be a chance that done is closed after this
		// select and still notification is processed, but
		// this is acceptable, as this will happen only once.
		select {
		case <-l.done:
			return
		default:
		}

		select {
		case <-l.done:
			return
		case notification := <-handler.ch:
			l.call(handler.h, notification)
		}
	}
}

// error calls the error handler if one is configured.
func (l *Listener) error(ctx context.Context, err error) {
	if l.errorHandler != nil {
		l.errorHandler(ctx, err)
	}
}

// call calls handler and handles error and panics
func (l *Listener) call(h Handler, notification *Notification) {
	defer func() {
		if r := recover(); r != nil {
			pcs := make([]uintptr, 32)
			n := runtime.Callers(3, pcs)
			pcs = pcs[:n]

			panicErr := &PanicError{
				PCs:          pcs,
				Value:        r,
				Notification: notification,
			}

			if l.panicHandler != nil {
				l.panicHandler(l.ctx, panicErr)
			} else {
				l.error(l.ctx, panicErr)
			}
		}
	}()

	if err := h.HandleNotification(l.ctx, notification); err != nil {
		l.error(l.ctx, newHandleError(notification, err))
	}
}
