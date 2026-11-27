package mcp

import (
	"context"
	"testing"

	"github.com/golang/mock/gomock"
	. "github.com/smartystreets/goconvey/convey"

	"github.com/authgear/authgear-server/pkg/api/apierrors"
	"github.com/authgear/authgear-server/pkg/api/event/nonblocking"
	"github.com/authgear/authgear-server/pkg/lib/config"
	"github.com/authgear/authgear-server/pkg/lib/config/configsource"
	"github.com/authgear/authgear-server/pkg/portal/appresource"
	"github.com/authgear/authgear-server/pkg/portal/model"
	"github.com/authgear/authgear-server/pkg/portal/service"
)

func hasReason(err error, kind apierrors.Kind) bool {
	return apierrors.IsAPIErrorWithCondition(err, func(e *apierrors.APIError) bool {
		return e.Reason == kind.Reason
	})
}

func TestService(t *testing.T) {
	Convey("Service", t, func() {
		ctrl := gomock.NewController(t)
		defer ctrl.Finish()

		ctx := context.Background()
		apps := NewMockAppService(ctrl)
		authz := NewMockAuthzService(ctrl)
		audit := NewMockAuditService(ctrl)
		svc := &Service{AppService: apps, AuthzService: authz, AuditService: audit}

		makeApp := func(id string, origin string) *model.App {
			return &model.App{
				ID: id,
				Context: &config.AppContext{
					Config: &config.Config{
						AppConfig: &config.AppConfig{
							ID:   config.AppID(id),
							HTTP: &config.HTTPConfig{PublicOrigin: origin},
						},
					},
				},
			}
		}

		Convey("ListProjects", func() {
			Convey("maps the app list", func() {
				apps.EXPECT().GetAppList(ctx, "user-1").Return([]*model.AppListItem{
					{AppID: "a", PublicOrigin: "https://a.example.com"},
					{AppID: "b", PublicOrigin: "https://b.example.com"},
				}, nil)
				projects, err := svc.ListProjects(ctx, "user-1")
				So(err, ShouldBeNil)
				So(projects, ShouldResemble, []Project{
					{ProjectID: "a", PublicOrigin: "https://a.example.com"},
					{ProjectID: "b", PublicOrigin: "https://b.example.com"},
				})
			})

			Convey("returns an empty list, not nil", func() {
				apps.EXPECT().GetAppList(ctx, "user-1").Return(nil, nil)
				projects, err := svc.ListProjects(ctx, "user-1")
				So(err, ShouldBeNil)
				So(projects, ShouldNotBeNil)
				So(projects, ShouldHaveLength, 0)
			})
		})

		Convey("GetProjectConfig", func() {
			Convey("returns the stored file and checksum", func() {
				app := makeApp("a", "https://a.example.com")
				authz.EXPECT().CheckAccessOfViewer(ctx, "a").Return("user-1", nil)
				apps.EXPECT().Get(ctx, "a").Return(app, nil)
				apps.EXPECT().LoadRawAppConfigFile(ctx, app).Return([]byte("id: a\n"), "sum", nil)
				cfg, err := svc.GetProjectConfig(ctx, "a")
				So(err, ShouldBeNil)
				So(cfg, ShouldResemble, &ProjectConfig{Config: "id: a\n", Checksum: "sum"})
			})

			Convey("hides whether a project exists from a non-collaborator", func() {
				authz.EXPECT().CheckAccessOfViewer(ctx, "a").Return("", service.ErrForbidden)
				_, err := svc.GetProjectConfig(ctx, "a")
				So(hasReason(err, ProjectNotFound), ShouldBeTrue)
			})
		})

		Convey("UpdateProjectConfig", func() {
			const newYAML = "id: a\nhttp:\n  public_origin: https://a.example.com\n"

			Convey("rejects a non-collaborator", func() {
				authz.EXPECT().CheckAccessOfViewer(ctx, "a").Return("", service.ErrForbidden)
				_, err := svc.UpdateProjectConfig(ctx, "a", newYAML, "sum")
				So(hasReason(err, ProjectNotFound), ShouldBeTrue)
			})

			Convey("with access", func() {
				authz.EXPECT().CheckAccessOfViewer(ctx, "a").Return("user-1", nil)

				Convey("rejects an empty checksum", func() {
					_, err := svc.UpdateProjectConfig(ctx, "a", newYAML, "")
					So(hasReason(err, ChecksumRequired), ShouldBeTrue)
				})

				Convey("rejects invalid YAML", func() {
					_, err := svc.UpdateProjectConfig(ctx, "a", "id: [a\n", "sum")
					So(hasReason(err, ConfigNotYAML), ShouldBeTrue)
				})

				Convey("calling UpdateResources", func() {
					app := makeApp("a", "https://a.example.com")
					apps.EXPECT().Get(ctx, "a").Return(app, nil)
					update := apps.EXPECT().UpdateResources(ctx, app, []appresource.Update{
						{Path: configsource.AuthgearYAML, Data: []byte(newYAML), Checksum: "sum"},
					})

					Convey("returns an update error as is", func() {
						conflict := appresource.ResourceUpdateConflict.New("resource update conflict: authgear.yaml")
						update.Return(conflict)
						_, err := svc.UpdateProjectConfig(ctx, "a", newYAML, "sum")
						So(err, ShouldEqual, conflict)
					})

					Convey("logs an audit entry and returns the new checksum", func() {
						update.Return(nil)
						newApp := makeApp("a", "https://a.example.com")
						apps.EXPECT().Get(ctx, "a").Return(newApp, nil)
						audit.EXPECT().Log(ctx, newApp, gomock.Any()).DoAndReturn(func(_ context.Context, _ *model.App, payload any) error {
							p := payload.(*nonblocking.ProjectAppUpdatedEventPayload)
							So(p.AppConfigOld, ShouldEqual, app.Context.Config.AppConfig)
							So(p.AppConfigNew, ShouldEqual, newApp.Context.Config.AppConfig)
							So(p.UpdatedSecrets, ShouldResemble, []string{})
							So(p.UpdatedResources, ShouldResemble, []string{})
							return nil
						})
						apps.EXPECT().LoadRawAppConfigFile(ctx, newApp).Return([]byte(newYAML), "newsum", nil)

						checksum, err := svc.UpdateProjectConfig(ctx, "a", newYAML, "sum")
						So(err, ShouldBeNil)
						So(checksum, ShouldEqual, "newsum")
					})
				})
			})
		})
	})
}
