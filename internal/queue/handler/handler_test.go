package handler_test

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/bitmagnet-io/bitmagnet/internal/model"
	"github.com/bitmagnet-io/bitmagnet/internal/queue/handler"
	"github.com/stretchr/testify/require"
)

func TestExec_Success(t *testing.T) {
	t.Parallel()

	h := handler.New("test", func(context.Context, model.QueueJob) error {
		return nil
	}, handler.JobTimeout(time.Second))

	require.NoError(t, handler.Exec(context.Background(), h, model.QueueJob{}))
}

func TestExec_HandlerError(t *testing.T) {
	t.Parallel()

	errHandler := errors.New("handler error")

	h := handler.New("test", func(context.Context, model.QueueJob) error {
		return errHandler
	}, handler.JobTimeout(time.Second))

	require.ErrorIs(t, handler.Exec(context.Background(), h, model.QueueJob{}), errHandler)
}

func TestExec_Panic(t *testing.T) {
	t.Parallel()

	h := handler.New("test", func(context.Context, model.QueueJob) error {
		panic("boom")
	}, handler.JobTimeout(time.Second))

	require.ErrorContains(t, handler.Exec(context.Background(), h, model.QueueJob{}), "panic")
}

// TestExec_TimeoutCancelsHandler checks that a job which exceeds its timeout is told to stop,
// rather than being left running in the background after Exec has returned.
func TestExec_TimeoutCancelsHandler(t *testing.T) {
	t.Parallel()

	stopped := make(chan error, 1)

	h := handler.New("test", func(ctx context.Context, _ model.QueueJob) error {
		select {
		case <-ctx.Done():
			stopped <- ctx.Err()
		case <-time.After(5 * time.Second):
			stopped <- nil
		}

		return ctx.Err()
	}, handler.JobTimeout(50*time.Millisecond))

	err := handler.Exec(context.Background(), h, model.QueueJob{})
	require.ErrorIs(t, err, context.DeadlineExceeded)

	select {
	case handlerErr := <-stopped:
		require.ErrorIs(t, handlerErr, context.DeadlineExceeded)
	case <-time.After(time.Second):
		t.Fatal("handler was not cancelled when the job timed out")
	}
}
