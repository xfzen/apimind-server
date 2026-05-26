package template

import (
	"context"
	"crypto/sha256"
	"embed"
	"encoding/hex"
	"fmt"
	"path/filepath"
	"strings"
	"time"

	"go.mongodb.org/mongo-driver/bson"

	"apimind/internal/domain"
)

//go:embed templates/system/*.md
var systemTemplates embed.FS

type BootstrapDeps struct {
	Groups     BootstrapGroupStore
	Projects   BootstrapProjectStore
	Categories BootstrapCategoryStore
	Interfaces BootstrapInterfaceStore
}

type BootstrapGroupStore interface {
	FindByName(ctx context.Context, name string) (*domain.Group, error)
	Create(ctx context.Context, group *domain.Group) error
	Update(ctx context.Context, id int64, updates bson.M) error
}

type BootstrapProjectStore interface {
	FindByGroupAndName(ctx context.Context, groupID int64, name string) (*domain.Project, error)
	Create(ctx context.Context, project *domain.Project) error
	Update(ctx context.Context, id int64, updates bson.M) error
}

type BootstrapCategoryStore interface {
	FindByProjectAndName(ctx context.Context, projectID int64, name string) (*domain.InterfaceCategory, error)
	Create(ctx context.Context, cat *domain.InterfaceCategory) error
}

type BootstrapInterfaceStore interface {
	FindByTemplateKey(ctx context.Context, projectID int64, key string) (*domain.Interface, error)
	Create(ctx context.Context, iface *domain.Interface) error
	Update(ctx context.Context, id int64, updateFields bson.M) error
}

type Bootstrap struct {
	deps BootstrapDeps
}

func NewBootstrap(deps BootstrapDeps) *Bootstrap {
	return &Bootstrap{deps: deps}
}

func (b *Bootstrap) Ensure(ctx context.Context) error {
	now := time.Now().Unix()
	workspace, err := b.ensureSystemWorkspace(ctx, now)
	if err != nil {
		return err
	}
	project, err := b.ensureTemplateProject(ctx, workspace.ID, now)
	if err != nil {
		return err
	}
	cats, err := b.ensureTemplateCategories(ctx, project.ID, now)
	if err != nil {
		return err
	}
	return b.ensureTemplateDocuments(ctx, project.ID, cats, now)
}

func (b *Bootstrap) ensureSystemWorkspace(ctx context.Context, now int64) (*domain.Group, error) {
	group, err := b.deps.Groups.FindByName(ctx, SystemWorkspaceName)
	if err != nil {
		return nil, err
	}
	if group == nil {
		group = &domain.Group{
			Name:    SystemWorkspaceName,
			Type:    "system",
			Hidden:  true,
			AddTime: now,
			UpTime:  now,
		}
		if err := b.deps.Groups.Create(ctx, group); err != nil {
			return nil, err
		}
		return group, nil
	}
	updates := bson.M{}
	if group.Type != "system" {
		updates["type"] = "system"
		group.Type = "system"
	}
	if !group.Hidden {
		updates["hidden"] = true
		group.Hidden = true
	}
	if len(updates) > 0 {
		updates["up_time"] = now
		if err := b.deps.Groups.Update(ctx, group.ID, updates); err != nil {
			return nil, err
		}
	}
	return group, nil
}

func (b *Bootstrap) ensureTemplateProject(ctx context.Context, groupID, now int64) (*domain.Project, error) {
	project, err := b.deps.Projects.FindByGroupAndName(ctx, groupID, SystemTemplatesName)
	if err != nil {
		return nil, err
	}
	if project == nil {
		project = &domain.Project{
			Name:        SystemTemplatesName,
			GroupID:     groupID,
			ProjectType: "private",
			Kind:        ProjectKindTemplate,
			Desc:        "System Markdown templates for ApiMind agents and users.",
			AddTime:     now,
			UpTime:      now,
		}
		if err := b.deps.Projects.Create(ctx, project); err != nil {
			return nil, err
		}
		return project, nil
	}
	updates := bson.M{}
	if project.Kind != ProjectKindTemplate {
		updates["kind"] = ProjectKindTemplate
		project.Kind = ProjectKindTemplate
	}
	if project.ProjectType == "" {
		updates["project_type"] = "private"
		project.ProjectType = "private"
	}
	if len(updates) > 0 {
		if err := b.deps.Projects.Update(ctx, project.ID, updates); err != nil {
			return nil, err
		}
	}
	return project, nil
}

func (b *Bootstrap) ensureTemplateCategories(ctx context.Context, projectID, now int64) (map[string]domain.InterfaceCategory, error) {
	cats := map[string]domain.InterfaceCategory{}
	for i, name := range templateCategoryNames() {
		cat, err := b.deps.Categories.FindByProjectAndName(ctx, projectID, name)
		if err != nil {
			return nil, err
		}
		if cat == nil {
			cat = &domain.InterfaceCategory{
				Name:      name,
				ProjectID: projectID,
				AddTime:   now,
				UpTime:    now,
				Index:     int64(i),
				Source:    "system",
			}
			if err := b.deps.Categories.Create(ctx, cat); err != nil {
				return nil, err
			}
		}
		cats[name] = *cat
	}
	return cats, nil
}

func (b *Bootstrap) ensureTemplateDocuments(ctx context.Context, projectID int64, cats map[string]domain.InterfaceCategory, now int64) error {
	for i, seed := range defaultTemplateSeeds() {
		markdown, err := systemTemplateMarkdown(seed.File)
		if err != nil {
			return err
		}
		seedHash := hashMarkdown(markdown)
		cat, ok := cats[seed.Category]
		if !ok {
			return fmt.Errorf("template category %q not found", seed.Category)
		}
		existing, err := b.deps.Interfaces.FindByTemplateKey(ctx, projectID, seed.Key)
		if err != nil {
			return err
		}
		if existing == nil {
			iface := &domain.Interface{
				Title:            seed.Title,
				ProjectID:        projectID,
				CatID:            cat.ID,
				Desc:             seed.Description,
				Markdown:         markdown,
				AddTime:          now,
				UpTime:           now,
				Type:             "static",
				Status:           "done",
				Index:            int64(i),
				AssetType:        seed.AssetType,
				TemplateKey:      seed.Key,
				TemplateSeedHash: seedHash,
				Source:           "system",
			}
			if err := b.deps.Interfaces.Create(ctx, iface); err != nil {
				return err
			}
			continue
		}
		updates := bson.M{
			"title":      seed.Title,
			"desc":       seed.Description,
			"catid":      cat.ID,
			"asset_type": seed.AssetType,
			"source":     templateSource(existing.Source),
		}
		if existing.TemplateSeedHash != "" && hashMarkdown(existing.Markdown) == existing.TemplateSeedHash && existing.TemplateSeedHash != seedHash {
			updates["markdown"] = markdown
			updates["template_seed_hash"] = seedHash
		} else if existing.TemplateSeedHash == "" {
			updates["template_seed_hash"] = seedHash
		}
		if err := b.deps.Interfaces.Update(ctx, existing.ID, updates); err != nil {
			return err
		}
	}
	return nil
}

type templateSeed struct {
	Key         string
	Title       string
	Category    string
	AssetType   string
	Description string
	File        string
}

func defaultTemplateSeeds() []templateSeed {
	return []templateSeed{
		{Key: "api-integration-spec", Title: "API Integration Spec Template", Category: "API", AssetType: "doc_template", Description: "API integration documentation template.", File: "api-integration-spec.md"},
		{Key: "webhook-callback-spec", Title: "Webhook Callback Template", Category: "Webhook", AssetType: "doc_template", Description: "Webhook callback documentation template.", File: "webhook-callback-spec.md"},
		{Key: "mq-message-contract", Title: "MQ Message Contract Template", Category: "MQ", AssetType: "mq_contract", Description: "Message queue contract template.", File: "mq-message-contract.md"},
		{Key: "tcp-protocol-spec", Title: "TCP Serial Protocol Spec Template", Category: "TCP-Serial", AssetType: "tcp_contract", Description: "TCP and serial protocol documentation template.", File: "tcp-protocol-spec.md"},
		{Key: "e2e-test-report", Title: "E2E Test Report Template", Category: "Testing", AssetType: "test_template", Description: "End-to-end test report template.", File: "e2e-test-report.md"},
		{Key: "deployment-guide", Title: "Deployment Guide Template", Category: "Deployment", AssetType: "doc_template", Description: "Deployment guide template.", File: "deployment-guide.md"},
		{Key: "adr", Title: "Architecture Decision Record Template", Category: "ADR", AssetType: "doc_template", Description: "Architecture decision record template.", File: "adr.md"},
	}
}

func templateCategoryNames() []string {
	return []string{"API", "Webhook", "MQ", "TCP-Serial", "Testing", "Deployment", "ADR"}
}

func systemTemplateMarkdown(name string) (string, error) {
	data, err := systemTemplates.ReadFile(filepath.ToSlash(filepath.Join("templates/system", name)))
	if err != nil {
		return "", err
	}
	return strings.TrimRight(string(data), "\n") + "\n", nil
}

func hashMarkdown(markdown string) string {
	sum := sha256.Sum256([]byte(markdown))
	return hex.EncodeToString(sum[:])
}
