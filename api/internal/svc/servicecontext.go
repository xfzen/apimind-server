package svc

import (
	"apimind/config"
	"apimind/pkg/mongocompat"
	"context"
	"fmt"

	"go.mongodb.org/mongo-driver/mongo"
)

type ServiceContext struct {
	Config      config.Config
	MongoClient *mongo.Client
	MongoDB     *mongo.Database
	Sequences   *mongocompat.SequenceStore
}

func NewServiceContext(c config.Config) *ServiceContext {
	ctx := context.Background()
	client, err := mongocompat.Connect(ctx, c.Mongo.URI)
	if err != nil {
		panic(fmt.Sprintf("connect MongoDB %s: %v", c.Mongo.URI, err))
	}
	db := client.Database(c.Mongo.Database)
	sequences, err := mongocompat.NewSequenceStore(ctx, db, c.Yapi.SequenceStep)
	if err != nil {
		_ = client.Disconnect(context.Background())
		panic(fmt.Sprintf("initialize MongoDB identity counters: %v", err))
	}
	return &ServiceContext{
		Config:      c,
		MongoClient: client,
		MongoDB:     db,
		Sequences:   sequences,
	}
}
