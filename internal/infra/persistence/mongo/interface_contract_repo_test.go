package mongo

import "testing"

func TestInterfaceCategoryRepositoryFindByProjectAndName(t *testing.T) {
	filter := interfaceCategoryByProjectAndNameFilter(101, " Default ")
	if filter["project_id"] != int64(101) || filter["name"] != "Default" {
		t.Fatalf("unexpected filter: %#v", filter)
	}
}

func TestInterfaceRepositorySearchByProject(t *testing.T) {
	filter := interfaceSearchByProjectFilter(101, "order")
	if filter["project_id"] != int64(101) {
		t.Fatalf("missing project scope: %#v", filter)
	}
	if _, ok := filter["$or"]; !ok {
		t.Fatalf("missing title/path search: %#v", filter)
	}
}
