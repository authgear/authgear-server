package oauth

import (
	"context"
	"errors"
	"testing"

	"github.com/golang/mock/gomock"
	. "github.com/smartystreets/goconvey/convey"

	"github.com/authgear/authgear-server/pkg/lib/session"
	"github.com/authgear/authgear-server/pkg/lib/session/idpsession"
	"github.com/authgear/authgear-server/pkg/util/clock"
)

func TestResolverResolveAccessToken(t *testing.T) {
	Convey("Resolver.resolveAccessToken user-match backstop", t, func() {
		ctrl := gomock.NewController(t)
		defer ctrl.Finish()

		decoder := NewMockAccessTokenDecoder(ctrl)
		accessGrants := NewMockAccessGrantStore(ctrl)
		authzs := NewMockAuthorizationStore(ctrl)
		sessions := NewMockResolverSessionProvider(ctrl)

		re := &Resolver{
			Authorizations:     authzs,
			AccessGrants:       accessGrants,
			AccessTokenDecoder: decoder,
			Sessions:           sessions,
			Clock:              clock.NewMockClockAt("2020-01-01T00:00:00Z"),
		}

		const token = "the-access-token"
		const tokenHash = "the-hash"

		// An IDP-session-backed access grant resolves through the shared
		// post-switch check, so this exercises the backstop for both grant kinds.
		setup := func(grantUserID string, sessionUserID string) {
			decoder.EXPECT().DecodeAccessToken(token).Return(tokenHash, true, nil)
			accessGrants.EXPECT().GetAccessGrant(gomock.Any(), tokenHash).Return(&AccessGrant{
				AuthorizationID: "authz-id",
				UserID:          grantUserID,
				SessionID:       "idp-session-id",
				SessionKind:     GrantSessionKindSession,
				Scopes:          []string{ScopeOpenID, FullAccessScope},
			}, nil)
			authzs.EXPECT().GetByID(gomock.Any(), "authz-id").Return(&Authorization{ID: "authz-id"}, nil)
			sessions.EXPECT().AccessWithID(gomock.Any(), "idp-session-id", gomock.Any()).Return(&idpsession.IDPSession{
				ID:    "idp-session-id",
				Attrs: *session.NewAttrs(sessionUserID),
			}, nil)
		}

		Convey("rejects when the bound session belongs to a different user", func() {
			setup("user-a", "user-b")

			s, err := re.resolveAccessToken(context.Background(), token, session.ResolveOptions{})
			So(s, ShouldBeNil)
			So(errors.Is(err, session.ErrInvalidSession), ShouldBeTrue)
		})

		Convey("resolves when the bound session belongs to the grant's user", func() {
			setup("user-a", "user-a")

			s, err := re.resolveAccessToken(context.Background(), token, session.ResolveOptions{})
			So(err, ShouldBeNil)
			So(s, ShouldNotBeNil)
			So(s.GetAuthenticationInfo().UserID, ShouldEqual, "user-a")
		})

		Convey("skips the check for legacy grants without a recorded UserID", func() {
			// Grants created before UserID was recorded must still resolve, so
			// the guard only applies when grant.UserID is set.
			setup("", "user-b")

			s, err := re.resolveAccessToken(context.Background(), token, session.ResolveOptions{})
			So(err, ShouldBeNil)
			So(s, ShouldNotBeNil)
			So(s.GetAuthenticationInfo().UserID, ShouldEqual, "user-b")
		})
	})

	Convey("Resolver.resolveAccessToken full access requirement", t, func() {
		ctrl := gomock.NewController(t)
		defer ctrl.Finish()

		decoder := NewMockAccessTokenDecoder(ctrl)
		accessGrants := NewMockAccessGrantStore(ctrl)
		authzs := NewMockAuthorizationStore(ctrl)
		sessions := NewMockResolverSessionProvider(ctrl)

		re := &Resolver{
			Authorizations:     authzs,
			AccessGrants:       accessGrants,
			AccessTokenDecoder: decoder,
			Sessions:           sessions,
			Clock:              clock.NewMockClockAt("2020-01-01T00:00:00Z"),
		}

		const token = "the-access-token"
		const tokenHash = "the-hash"

		givenGrant := func(scopes []string) {
			decoder.EXPECT().DecodeAccessToken(token).Return(tokenHash, true, nil)
			accessGrants.EXPECT().GetAccessGrant(gomock.Any(), tokenHash).Return(&AccessGrant{
				AuthorizationID: "authz-id",
				UserID:          "user-a",
				SessionID:       "idp-session-id",
				SessionKind:     GrantSessionKindSession,
				Scopes:          scopes,
			}, nil)
		}
		expectResolved := func() {
			authzs.EXPECT().GetByID(gomock.Any(), "authz-id").Return(&Authorization{ID: "authz-id"}, nil)
			sessions.EXPECT().AccessWithID(gomock.Any(), "idp-session-id", gomock.Any()).Return(&idpsession.IDPSession{
				ID:    "idp-session-id",
				Attrs: *session.NewAttrs("user-a"),
			}, nil)
		}
		Convey("rejects a token without full access by default", func() {
			givenGrant([]string{ScopeOpenID, "email", OfflineAccess})

			s, err := re.resolveAccessToken(context.Background(), token, session.ResolveOptions{})
			So(s, ShouldBeNil)
			So(errors.Is(err, session.ErrInvalidSession), ShouldBeTrue)
		})

		Convey("rejects a token with full userinfo but not full access", func() {
			givenGrant([]string{ScopeOpenID, FullUserInfoScope})

			s, err := re.resolveAccessToken(context.Background(), token, session.ResolveOptions{})
			So(s, ShouldBeNil)
			So(errors.Is(err, session.ErrInvalidSession), ShouldBeTrue)
		})

		Convey("resolves a token with full access", func() {
			givenGrant([]string{ScopeOpenID, FullAccessScope})
			expectResolved()

			s, err := re.resolveAccessToken(context.Background(), token, session.ResolveOptions{})
			So(err, ShouldBeNil)
			So(s, ShouldNotBeNil)
		})

		Convey("resolves a token without full access on a route that allows any scope", func() {
			givenGrant([]string{ScopeOpenID})
			expectResolved()

			s, err := re.resolveAccessToken(context.Background(), token, session.ResolveOptions{AnyScope: true})
			So(err, ShouldBeNil)
			So(s, ShouldNotBeNil)
		})
	})
}

func TestIsAccessTokenAccepted(t *testing.T) {
	Convey("isAccessTokenAccepted", t, func() {
		cases := []struct {
			name     string
			opts     session.ResolveOptions
			scopes   []string
			accepted bool
		}{
			{"default requires full access", session.ResolveOptions{}, []string{ScopeOpenID, FullAccessScope}, true},
			{"default rejects without full access", session.ResolveOptions{}, []string{ScopeOpenID, FullUserInfoScope}, false},
			{"default rejects no scope", session.ResolveOptions{}, nil, false},
			{"any scope accepts anything", session.ResolveOptions{AnyScope: true}, []string{"email"}, true},
			{"any scope accepts no scope", session.ResolveOptions{AnyScope: true}, nil, true},
			{"any-of accepts one match", session.ResolveOptions{RequireAnyOfScopes: []string{ScopeOpenID, FullUserInfoScope}}, []string{FullUserInfoScope}, true},
			{"any-of rejects no match", session.ResolveOptions{RequireAnyOfScopes: []string{ScopeOpenID, FullUserInfoScope}}, []string{FullAccessScope}, false},
			{"all-of accepts every match", session.ResolveOptions{RequireAllOfScopes: []string{ScopeOpenID, "email"}}, []string{ScopeOpenID, "email", "phone"}, true},
			{"all-of rejects a missing one", session.ResolveOptions{RequireAllOfScopes: []string{ScopeOpenID, "email"}}, []string{ScopeOpenID}, false},
			{"all-of does not add full access", session.ResolveOptions{RequireAllOfScopes: []string{ScopeOpenID}}, []string{ScopeOpenID}, true},
			{"both lists must hold", session.ResolveOptions{RequireAnyOfScopes: []string{"a", "b"}, RequireAllOfScopes: []string{"c"}}, []string{"b", "c"}, true},
			{"both lists, any-of fails", session.ResolveOptions{RequireAnyOfScopes: []string{"a", "b"}, RequireAllOfScopes: []string{"c"}}, []string{"c"}, false},
			{"both lists, all-of fails", session.ResolveOptions{RequireAnyOfScopes: []string{"a", "b"}, RequireAllOfScopes: []string{"c"}}, []string{"a"}, false},
		}
		for _, c := range cases {
			Convey(c.name, func() {
				So(isAccessTokenAccepted(c.opts, c.scopes), ShouldEqual, c.accepted)
			})
		}
	})
}
