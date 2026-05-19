package mongo

import (
	"context"

	"apimind/pkg/mongocompat"
	"go.mongodb.org/mongo-driver/mongo"
)

type SequenceStore = mongocompat.SequenceStore

// ensureIndexes applies all provided index models to the collection.
func ensureIndexes(ctx context.Context, coll *mongo.Collection, models []mongo.IndexModel) error {
	return mongocompat.EnsureIndexes(ctx, coll, models)
}
