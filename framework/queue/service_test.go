package queue

import (
	"context"
	"testing"
	"time"

	"github.com/king-glitch/hexag/framework/ports"
	"github.com/pkg/errors"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"go.mongodb.org/mongo-driver/v2/bson"
)

type settleRepository struct {
	ports.QueueRepository
	settled []ports.QueueItemStatus
}

func (r *settleRepository) ClaimReadyItems(context.Context, string, time.Time, int) ([]ports.QueueModel, error) {
	return []ports.QueueModel{{Tag: "done"}, {Tag: "retry"}, {Tag: "fail"}}, nil
}

func (r *settleRepository) UpdateStatus(ctx context.Context, _ bson.ObjectID, status ports.QueueItemStatus, _ string) error {
	if ctx.Err() == nil {
		r.settled = append(r.settled, status)
	}
	return ctx.Err()
}

func (r *settleRepository) RescheduleItem(ctx context.Context, _ bson.ObjectID, _ time.Time, _ string) error {
	return r.UpdateStatus(ctx, bson.ObjectID{}, ports.ItemStatusRetry, "")
}

type tagTransformer struct{}

func (tagTransformer) Transform(m ports.QueueModel) (ports.QueueItem, error) {
	return NewItem(ports.ActionType(m.Tag), m.Data), nil
}

func TestDequeueSettlesClaimedItemsAfterCancel(t *testing.T) {
	repository := &settleRepository{}
	service := NewService(stubContext{}, "test", repository, tagTransformer{})
	ctx, cancel := context.WithCancel(t.Context())

	require.NoError(t, service.DequeueWithManualAck(
		ctx,
		func(item ports.QueueItem) (ports.QueueItemStatus, error) {
			cancel()
			switch item.GetActionType() {
			case "done":
				return ports.ItemStatusCompleted, nil
			case "retry":
				return ports.ItemStatusRetry, nil
			default:
				return "", errors.New("boom")
			}
		},
	))

	assert.Equal(
		t,
		[]ports.QueueItemStatus{ports.ItemStatusCompleted, ports.ItemStatusRetry, ports.ItemStatusFailed},
		repository.settled,
	)
}

type exhaustedRepository struct {
	settleRepository
}

func (r *exhaustedRepository) ClaimReadyItems(context.Context, string, time.Time, int) ([]ports.QueueModel, error) {
	return []ports.QueueModel{{Attempts: 3}}, nil
}

func TestDequeueFailsItemThatKeepsKillingWorkers(t *testing.T) {
	repository := &exhaustedRepository{}
	service := NewService(stubContext{}, "test", repository, tagTransformer{}, WithMaxAttempts(2))

	require.NoError(t, service.Dequeue(t.Context(), func(ports.QueueItem) error {
		t.Error("handler must not run")
		return nil
	}))
	assert.Equal(t, []ports.QueueItemStatus{ports.ItemStatusFailed}, repository.settled)
}
