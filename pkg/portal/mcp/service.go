package mcp

import (
	"context"
	"errors"
	"fmt"

	"sigs.k8s.io/yaml"

	"github.com/authgear/authgear-server/pkg/api/event"
	"github.com/authgear/authgear-server/pkg/api/event/nonblocking"
	"github.com/authgear/authgear-server/pkg/lib/config"
	"github.com/authgear/authgear-server/pkg/lib/config/configsource"
	"github.com/authgear/authgear-server/pkg/portal/appresource"
	"github.com/authgear/authgear-server/pkg/portal/model"
	"github.com/authgear/authgear-server/pkg/portal/service"
)

//go:generate go tool mockgen -source=service.go -destination=service_mock_test.go -package mcp

type AppService interface {
	GetAppList(ctx context.Context, userID string) ([]*model.AppListItem, error)
	Get(ctx context.Context, id string) (*model.App, error)
	LoadRawAppConfigFile(ctx context.Context, app *model.App) ([]byte, string, error)
	UpdateResources(ctx context.Context, app *model.App, updates []appresource.Update) error
}

type AuthzService interface {
	CheckAccessOfViewer(ctx context.Context, appID string) (userID string, err error)
}

type AuditService interface {
	Log(ctx context.Context, app *model.App, payload event.NonBlockingPayload) error
}

type Service struct {
	AppService   AppService
	AuthzService AuthzService
	AuditService AuditService
}

type Project struct {
	ProjectID    string `json:"project_id"`
	PublicOrigin string `json:"public_origin"`
}

type ProjectConfig struct {
	Config        string `json:"config"`
	Checksum      string `json:"checksum"`
	Documentation string `json:"documentation"`
}

func (s *Service) ListProjects(ctx context.Context, userID string) ([]Project, error) {
	items, err := s.AppService.GetAppList(ctx, userID)
	if err != nil {
		return nil, err
	}

	projects := make([]Project, 0, len(items))
	for _, item := range items {
		projects = append(projects, Project{
			ProjectID:    item.AppID,
			PublicOrigin: item.PublicOrigin,
		})
	}
	return projects, nil
}

func (s *Service) GetProjectConfig(ctx context.Context, projectID string) (*ProjectConfig, error) {
	if err := s.authorize(ctx, projectID); err != nil {
		return nil, err
	}

	app, err := s.AppService.Get(ctx, projectID)
	if err != nil {
		return nil, err
	}

	data, checksum, err := s.AppService.LoadRawAppConfigFile(ctx, app)
	if err != nil {
		return nil, err
	}

	return &ProjectConfig{
		Config:   string(data),
		Checksum: checksum,
	}, nil
}

func (s *Service) UpdateProjectConfig(ctx context.Context, projectID string, configYAML string, checksum string) (newChecksum string, err error) {
	if err := s.authorize(ctx, projectID); err != nil {
		return "", err
	}

	// An empty checksum would skip the conflict check in appresource.
	if checksum == "" {
		return "", ChecksumRequired.New("checksum is required")
	}

	// Only MCP takes authgear.yaml as text, and the spec gives a YAML syntax
	// error its own message, which config.Parse does not tell apart.
	if _, err := yaml.YAMLToJSON([]byte(configYAML)); err != nil {
		return "", ConfigNotYAML.New(fmt.Sprintf("config is not valid YAML: %v", err))
	}

	app, err := s.AppService.Get(ctx, projectID)
	if err != nil {
		return "", err
	}
	oldConfig := app.Context.Config.AppConfig

	err = s.AppService.UpdateResources(ctx, app, []appresource.Update{
		{
			Path:     configsource.AuthgearYAML,
			Data:     []byte(configYAML),
			Checksum: checksum,
		},
	})
	if err != nil {
		return "", err
	}

	newApp, err := s.AppService.Get(ctx, projectID)
	if err != nil {
		return "", err
	}
	newConfig := newApp.Context.Config.AppConfig

	diff, err := config.DiffAppConfig(oldConfig, newConfig)
	if err != nil {
		return "", err
	}

	err = s.AuditService.Log(ctx, newApp, &nonblocking.ProjectAppUpdatedEventPayload{
		AppConfigOld:  oldConfig,
		AppConfigNew:  newConfig,
		AppConfigDiff: diff,
		// Empty, not nil, as the portal's updateApp sends them.
		UpdatedSecrets:   []string{},
		UpdatedResources: []string{},
	})
	if err != nil {
		return "", err
	}

	_, newChecksum, err = s.AppService.LoadRawAppConfigFile(ctx, newApp)
	if err != nil {
		return "", err
	}
	return newChecksum, nil
}

func (s *Service) authorize(ctx context.Context, projectID string) error {
	_, err := s.AuthzService.CheckAccessOfViewer(ctx, projectID)
	if errors.Is(err, service.ErrForbidden) {
		return ProjectNotFound.New("project not found, or you are not a collaborator of it")
	}
	return err
}
