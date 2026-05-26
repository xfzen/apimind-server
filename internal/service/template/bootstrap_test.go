package template

import (
	"context"
	"testing"
)

func TestBootstrapCreatesSystemWorkspaceProjectAndTemplates(t *testing.T) {
	stores := newFakeStores()
	stores.groups = nil
	boot := NewBootstrap(fakeBootstrapDeps(stores))

	if err := boot.Ensure(context.Background()); err != nil {
		t.Fatal(err)
	}
	if stores.countGroupsByName("_system") != 1 {
		t.Fatalf("system workspace count=%d", stores.countGroupsByName("_system"))
	}
	if stores.countProjectsByName("_templates") != 1 {
		t.Fatalf("templates project count=%d", stores.countProjectsByName("_templates"))
	}
	if stores.countTemplates() < 7 {
		t.Fatalf("templates count=%d, want at least 7", stores.countTemplates())
	}
}

func TestBootstrapIsIdempotent(t *testing.T) {
	stores := newFakeStores()
	stores.groups = nil
	boot := NewBootstrap(fakeBootstrapDeps(stores))

	if err := boot.Ensure(context.Background()); err != nil {
		t.Fatal(err)
	}
	if err := boot.Ensure(context.Background()); err != nil {
		t.Fatal(err)
	}
	if stores.countProjectsByName("_templates") != 1 {
		t.Fatalf("duplicated project")
	}
	if stores.countTemplateByKey("api-integration-spec") != 1 {
		t.Fatalf("duplicated template")
	}
}

func TestBootstrapDoesNotOverwriteManualEdit(t *testing.T) {
	stores := newFakeStores()
	stores.groups = nil
	boot := NewBootstrap(fakeBootstrapDeps(stores))

	if err := boot.Ensure(context.Background()); err != nil {
		t.Fatal(err)
	}
	stores.manualEditTemplate("api-integration-spec", "# Manual")
	if err := boot.Ensure(context.Background()); err != nil {
		t.Fatal(err)
	}
	got := stores.templateMarkdown("api-integration-spec")
	if got != "# Manual" {
		t.Fatalf("manual edit overwritten: %q", got)
	}
}

func fakeBootstrapDeps(stores *fakeStores) BootstrapDeps {
	return BootstrapDeps{
		Groups:     fakeBootstrapGroups{stores},
		Projects:   fakeBootstrapProjects{stores},
		Categories: fakeBootstrapCategories{stores},
		Interfaces: fakeBootstrapInterfaces{stores},
	}
}
