package oauth

import (
	"testing"
	"time"

	. "github.com/smartystreets/goconvey/convey"
)

func TestOfflineGrantResolveRefreshToken(t *testing.T) {
	Convey("OfflineGrant.ResolveRefreshToken", t, func() {
		now := time.Now().UTC()
		newHash := "rotated-hash"
		token := OfflineGrantRefreshToken{
			InitialTokenHash: "initial-hash",
			ClientID:         "client",
			CreatedAt:        now,
			Scopes:           []string{"openid", "read:orders"},
			AuthorizationID:  "authz-id",
			ResourceURI:      "https://api.example.com/orders",
			RotatedTokenHash: &newHash,
			RotatedAt:        &now,
		}
		grant := &OfflineGrant{
			ID:              "grant-id",
			InitialClientID: "client",
			RefreshTokens:   []OfflineGrantRefreshToken{token},
		}

		Convey("looking up by the rotated (current) hash preserves ResourceURI", func() {
			session, ok := grant.ResolveRefreshToken(newHash)
			So(ok, ShouldBeTrue)
			So(session.ResourceURI, ShouldEqual, "https://api.example.com/orders")
		})

		Convey("looking up by the initial hash (pre-rotation) also preserves ResourceURI", func() {
			session, ok := grant.ResolveRefreshToken("initial-hash")
			So(ok, ShouldBeTrue)
			So(session.ResourceURI, ShouldEqual, "https://api.example.com/orders")
		})

		Convey("a token with no resource bound has an empty ResourceURI", func() {
			plainGrant := &OfflineGrant{
				ID:              "grant-id-2",
				InitialClientID: "client",
				RefreshTokens: []OfflineGrantRefreshToken{{
					InitialTokenHash: "plain-hash",
					ClientID:         "client",
					CreatedAt:        now,
				}},
			}
			session, ok := plainGrant.ResolveRefreshToken("plain-hash")
			So(ok, ShouldBeTrue)
			So(session.ResourceURI, ShouldEqual, "")
		})

		Convey("takes every field from the matched refresh token", func() {
			session, ok := grant.ResolveRefreshToken(newHash)
			So(ok, ShouldBeTrue)
			So(session.OfflineGrant, ShouldEqual, grant)
			So(session.InitialTokenHash, ShouldEqual, "initial-hash")
			So(session.ClientID, ShouldEqual, "client")
			So(session.CreatedAt, ShouldEqual, now)
			So(session.Scopes, ShouldResemble, []string{"openid", "read:orders"})
			So(session.AuthorizationID, ShouldEqual, "authz-id")
		})

		Convey("an unknown hash does not resolve", func() {
			_, ok := grant.ResolveRefreshToken("unknown-hash")
			So(ok, ShouldBeFalse)
		})

		Convey("a legacy grant resolves from its own fields, by an empty or its own hash", func() {
			legacy := &OfflineGrant{
				ID:                         "legacy-grant-id",
				InitialClientID:            "legacy-client",
				CreatedAt:                  now,
				Deprecated_TokenHash:       "legacy-hash",
				Deprecated_Scopes:          []string{"openid", "offline_access"},
				Deprecated_AuthorizationID: "legacy-authz-id",
			}
			for _, hash := range []string{"", "legacy-hash"} {
				session, ok := legacy.ResolveRefreshToken(hash)
				So(ok, ShouldBeTrue)
				So(session.InitialTokenHash, ShouldEqual, "legacy-hash")
				So(session.ClientID, ShouldEqual, "legacy-client")
				So(session.CreatedAt, ShouldEqual, now)
				So(session.Scopes, ShouldResemble, []string{"openid", "offline_access"})
				So(session.AuthorizationID, ShouldEqual, "legacy-authz-id")
				So(session.ResourceURI, ShouldEqual, "")
			}
		})

		Convey("an empty hash resolves a grant without legacy fields to empty fields", func() {
			// An access token issued without offline_access has no refresh token
			// hash, so it resolves this way. Pinned as current behaviour.
			session, ok := grant.ResolveRefreshToken("")
			So(ok, ShouldBeTrue)
			So(session.Scopes, ShouldBeEmpty)
			So(session.AuthorizationID, ShouldEqual, "")
		})
	})
}

func TestOfflineGrantScopesByResourceURI(t *testing.T) {
	Convey("OfflineGrant.ScopesByResourceURI", t, func() {
		const orders = "https://api.example.com/orders"
		const inventory = "https://api.example.com/inventory"

		Convey("a legacy grant with only grant-level scopes is unbound", func() {
			grant := &OfflineGrant{
				InitialClientID:   "mobile",
				Deprecated_Scopes: []string{"openid", "offline_access"},
			}
			So(grant.ScopesByResourceURI("mobile"), ShouldResemble, map[string][]string{
				"": {"openid", "offline_access"},
			})
		})

		Convey("refresh tokens bound to different resources are grouped", func() {
			grant := &OfflineGrant{
				InitialClientID: "mobile",
				RefreshTokens: []OfflineGrantRefreshToken{
					{ClientID: "mobile", Scopes: []string{"openid", "offline_access"}},
					{ClientID: "mobile", Scopes: []string{"openid", "read:orders"}, ResourceURI: orders},
					{ClientID: "mobile", Scopes: []string{"read:orders", "write:orders"}, ResourceURI: orders},
					{ClientID: "mobile", Scopes: []string{"read:stock"}, ResourceURI: inventory},
				},
			}
			So(grant.ScopesByResourceURI("mobile"), ShouldResemble, map[string][]string{
				"":        {"openid", "offline_access"},
				orders:    {"openid", "read:orders", "write:orders"},
				inventory: {"read:stock"},
			})
		})

		Convey("refresh tokens of another client are excluded", func() {
			grant := &OfflineGrant{
				InitialClientID: "mobile",
				RefreshTokens: []OfflineGrantRefreshToken{
					{ClientID: "mobile", Scopes: []string{"openid"}},
					{ClientID: "web", Scopes: []string{"read:orders"}, ResourceURI: orders},
				},
			}
			So(grant.ScopesByResourceURI("mobile"), ShouldResemble, map[string][]string{
				"": {"openid"},
			})
			So(grant.ScopesByResourceURI("other"), ShouldResemble, map[string][]string{})
		})
	})
}
