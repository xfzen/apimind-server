package mongo

import (
	"reflect"
	"testing"

	"go.mongodb.org/mongo-driver/bson"
)

func TestVisibleWorkspaceListFilterIncludesSystemWorkspaces(t *testing.T) {
	want := bson.M{"type": bson.M{"$in": []string{"public", "system"}}}
	if got := visibleWorkspaceListFilter(); !reflect.DeepEqual(got, want) {
		t.Fatalf("filter=%#v, want %#v", got, want)
	}
}
