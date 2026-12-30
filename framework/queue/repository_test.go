package queue

import (
	"fmt"
	"os"
	"testing"
	"time"

	"github.com/king-glitch/hexag/framework/ports"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"go.mongodb.org/mongo-driver/v2/bson"
	"go.mongodb.org/mongo-driver/v2/mongo"
	"go.mongodb.org/mongo-driver/v2/mongo/options"
)

func TestRepositoryLeases(t *testing.T) {
	uri := os.Getenv("TEST_MONGO_URI")
	if uri == "" {
		t.Skip("TEST_MONGO_URI not set")
	}

	ctx := t.Context()
	client, err := mongo.Connect(options.Client().ApplyURI(uri))
	require.NoError(t, err)
	db := client.Database(fmt.Sprintf("hexag_test_%d", time.Now().UnixNano()))
	defer func() { assert.NoError(t, db.Drop(ctx)) }()

	require.NoError(t, EnsureIndexes(ctx, db))
	collection := db.Collection(ports.QueueModel{}.CollectionName())
	repository := NewRepository(db)

	insert := func(status ports.QueueItemStatus) bson.ObjectID {
		id, err := repository.InsertItem(ctx, ports.QueueModel{Id: bson.NewObjectID(), Tag: "t", Status: status})
		require.NoError(t, err)
		return id
	}
	claim := func() []ports.QueueModel {
		items, err := repository.ClaimReadyItems(ctx, "t", time.Now(), 10)
		require.NoError(t, err)
		return items
	}
	expire := func(id bson.ObjectID) {
		past := time.Now().Add(-time.Second)
		_, err := collection.UpdateByID(ctx, id, bson.D{{Key: "$set", Value: bson.D{Queue.LeaseExpiresAt.Eq(&past)}}})
		require.NoError(t, err)
	}

	id := insert(ports.ItemStatusPending)
	insert(ports.ItemStatusDequeued) // stuck since before leases existed: must never be claimed

	require.Len(t, claim(), 1)
	assert.Empty(t, claim(), "a leased item belongs to its worker")

	expire(id)
	require.NoError(t, repository.RenewLeases(ctx, []bson.ObjectID{id}))
	assert.Empty(t, claim(), "a renewed lease is not expired")

	expire(id)
	items := claim()
	require.Len(t, items, 1)
	assert.Equal(t, id, items[0].Id)
	assert.Equal(t, 2, items[0].Attempts)

	require.NoError(t, repository.UpdateStatus(ctx, id, ports.ItemStatusCompleted, ""))
	require.NoError(t, repository.RenewLeases(ctx, []bson.ObjectID{id}))
	item, err := repository.FindByID(ctx, id)
	require.NoError(t, err)
	assert.Nil(t, item.LeaseExpiresAt)
	assert.Empty(t, claim())
}
