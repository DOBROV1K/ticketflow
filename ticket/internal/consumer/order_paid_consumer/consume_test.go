package orderpaidconsumer

import (
	"context"
	"errors"
	"testing"

	"github.com/segmentio/kafka-go"
	"github.com/stretchr/testify/require"
)

type retryProcessor struct{ calls int }

func (p *retryProcessor) Handle(ctx context.Context, data []byte) error {
	p.calls++
	if p.calls == 1 {
		return errors.New("temporary database failure")
	}
	return nil
}

type testReader struct {
	cancel                            context.CancelFunc
	processor                         *retryProcessor
	fetched, committed, callsAtCommit int
	closed                            bool
}

func (r *testReader) FetchMessage(ctx context.Context) (kafka.Message, error) {
	if ctx.Err() != nil {
		return kafka.Message{}, ctx.Err()
	}
	r.fetched++
	return kafka.Message{Offset: 17}, nil
}
func (r *testReader) CommitMessages(ctx context.Context, messages ...kafka.Message) error {
	r.callsAtCommit = r.processor.calls
	r.committed = len(messages)
	r.cancel()
	return nil
}
func (r *testReader) Close() error { r.closed = true; return nil }

func TestCommitAfterRetry(t *testing.T) {
	ctx, cancel := context.WithCancel(t.Context())
	defer cancel()
	processor := &retryProcessor{}
	reader := &testReader{cancel: cancel, processor: processor}
	consumer := OrderPaidConsumer{processor: processor, reader: reader}
	require.NoError(t, consumer.Consume(ctx))
	require.Equal(t, 1, reader.fetched)
	require.Equal(t, 2, reader.callsAtCommit)
	require.Equal(t, 1, reader.committed)
	require.True(t, reader.closed)
}
