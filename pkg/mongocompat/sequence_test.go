package mongocompat

import (
	"context"
	"fmt"
	"os"
	"sync"
	"testing"
	"time"

	"go.mongodb.org/mongo-driver/bson"
)

func TestSequenceStoreIntegration(t *testing.T) {
	uri := os.Getenv("APIMIND_MONGO_TEST_URI")
	if uri == "" {
		t.Skip("set APIMIND_MONGO_TEST_URI to run Mongo sequence compatibility tests")
	}

	ctx, cancel := context.WithTimeout(context.Background(), 20*time.Second)
	defer cancel()
	client, err := Connect(ctx, uri)
	if err != nil {
		t.Fatal(err)
	}
	defer client.Disconnect(context.Background())

	db := client.Database(fmt.Sprintf("apimind_sequence_test_%d", time.Now().UnixNano()))
	defer db.Drop(context.Background())

	store, err := NewSequenceStore(ctx, db, 1)
	if err != nil {
		t.Fatal(err)
	}

	if _, err := db.Collection("user").InsertOne(ctx, bson.M{"_id": int64(99)}); err != nil {
		t.Fatal(err)
	}
	if _, err := db.Collection("identitycounters").InsertOne(ctx, bson.M{"model": "user", "field": "_id", "count": int64(20)}); err != nil {
		t.Fatal(err)
	}

	next, err := store.Next(ctx, "user")
	if err != nil {
		t.Fatal(err)
	}
	if next != 100 {
		t.Fatalf("Next()=%d want 100", next)
	}

	if err := store.Promote(ctx, "user", 200); err != nil {
		t.Fatal(err)
	}
	next, err = store.Next(ctx, "user")
	if err != nil {
		t.Fatal(err)
	}
	if next != 201 {
		t.Fatalf("promoted Next()=%d want 201", next)
	}

	const workers = 8
	seen := make(map[int64]bool, workers)
	var mu sync.Mutex
	var wg sync.WaitGroup
	errs := make(chan error, workers)
	for i := 0; i < workers; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			id, err := store.Next(ctx, "user")
			if err != nil {
				errs <- err
				return
			}
			mu.Lock()
			defer mu.Unlock()
			if seen[id] {
				errs <- fmt.Errorf("duplicate id %d", id)
				return
			}
			seen[id] = true
		}()
	}
	wg.Wait()
	close(errs)
	for err := range errs {
		if err != nil {
			t.Fatal(err)
		}
	}
	if len(seen) != workers {
		t.Fatalf("parallel ids=%d want %d", len(seen), workers)
	}
}
