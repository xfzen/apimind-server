package wiki

import (
	"context"
	"fmt"
	"html"
	"strings"

	"apimind/internal/domain"
	"apimind/pkg/yapi/timeutil"
	"go.mongodb.org/mongo-driver/bson"
)

type Store interface {
	Get(ctx context.Context, projectID int64) (*domain.Wiki, error)
	Create(ctx context.Context, wiki *domain.Wiki) error
	Update(ctx context.Context, id int64, updates bson.M) error
	UpdateEditUID(ctx context.Context, id, uid int64) error
}

type LogStore interface {
	Create(ctx context.Context, log *domain.Log) error
}

type UpInput struct {
	ProjectID int64
	Desc      string
	Markdown  string
	UID       int64
	Username  string
	Origin    string
}

type Service struct {
	Wikis Store
	Logs  LogStore
}

func NewService(wikis Store, logs LogStore) *Service {
	return &Service{Wikis: wikis, Logs: logs}
}

func (s *Service) Get(ctx context.Context, projectID int64) (*domain.Wiki, int64, string, error) {
	if projectID <= 0 {
		return nil, 400, "项目id不能为空", nil
	}
	wiki, err := s.Wikis.Get(ctx, projectID)
	if err != nil {
		return nil, 0, "", err
	}
	return wiki, 0, "成功！", nil
}

func (s *Service) Up(ctx context.Context, input UpInput) (any, int64, string, error) {
	if input.ProjectID <= 0 {
		return nil, 400, "项目id不能为空", nil
	}
	if input.UID == 0 {
		input.UID = 999999
	}
	input.Username = strings.TrimSpace(input.Username)
	if input.Username == "" {
		input.Username = fmt.Sprintf("User-%d", input.UID)
	}

	now := timeutil.NowUnixSeconds()
	old, err := s.Wikis.Get(ctx, input.ProjectID)
	if err != nil {
		return nil, 0, "", err
	}
	var oldSnapshot *domain.Wiki
	if old != nil {
		cp := *old
		oldSnapshot = &cp
	}
	var data any
	if old == nil {
		item := &domain.Wiki{
			ProjectID: input.ProjectID,
			Username:  input.Username,
			UID:       input.UID,
			EditUID:   0,
			Desc:      input.Desc,
			Markdown:  input.Markdown,
			AddTime:   now,
			UpTime:    now,
		}
		if err := s.Wikis.Create(ctx, item); err != nil {
			return nil, 0, "", err
		}
		data = item
	} else {
		updates := bson.M{
			"project_id": input.ProjectID,
			"desc":       input.Desc,
			"markdown":   input.Markdown,
			"username":   input.Username,
			"uid":        input.UID,
		}
		if err := s.Wikis.Update(ctx, old.ID, updates); err != nil {
			return nil, 0, "", err
		}
		data = map[string]any{"ok": 1}
	}
	if s.Logs != nil {
		if err := s.Logs.Create(ctx, wikiLog(input, oldSnapshot)); err != nil {
			return nil, 0, "", err
		}
	}
	return data, 0, "成功！", nil
}

func (s *Service) UpdateEditUID(ctx context.Context, projectID, uid int64) error {
	wiki, err := s.Wikis.Get(ctx, projectID)
	if err != nil || wiki == nil {
		return err
	}
	return s.Wikis.UpdateEditUID(ctx, wiki.ID, uid)
}

func wikiLog(input UpInput, old *domain.Wiki) *domain.Log {
	oldDesc := ""
	if old != nil {
		oldDesc = old.Desc
	}
	wikiURL := fmt.Sprintf("/project/%d/wiki", input.ProjectID)
	if input.Origin != "" {
		wikiURL = strings.TrimRight(input.Origin, "/") + wikiURL
	}
	return &domain.Log{
		UID:      input.UID,
		TypeID:   input.ProjectID,
		Type:     "project",
		Username: input.Username,
		Content:  fmt.Sprintf(`<a href="/user/profile/%d">%s</a> 更新了 <a href="%s">wiki</a> 的信息`, input.UID, html.EscapeString(input.Username), html.EscapeString(wikiURL)),
		Data: bson.M{
			"type":       "wiki",
			"project_id": input.ProjectID,
			"current":    input.Desc,
			"old":        oldDesc,
		},
	}
}
