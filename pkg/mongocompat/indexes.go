package mongocompat

import (
	"context"
	"errors"

	"go.mongodb.org/mongo-driver/mongo"
)

func EnsureIndexes(ctx context.Context, coll *mongo.Collection, models []mongo.IndexModel) error {
	if len(models) == 0 {
		return nil
	}
	_, err := coll.Indexes().CreateMany(ctx, models)
	if err != nil && !errors.Is(err, mongo.ErrNilDocument) {
		return err
	}
	return nil
}
