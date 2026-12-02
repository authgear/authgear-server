package viewmodels

import (
	"github.com/authgear/authgear-server/pkg/api/apierrors"
	"github.com/authgear/authgear-server/pkg/api/model"
)

type OAuthErrorViewModel struct {
	OAuthError error
}

func NewOAuthErrorViewModel(rawError *apierrors.APIError) OAuthErrorViewModel {

	getOAuthError := func() error {
		if rawError == nil {
			return nil
		}
		// An IdP button reaches UserNotFound only through the login flow, which AuthUI uses when public signup is disabled.
		if rawError.Reason == "UserNotFound" && (rawError.Info_ReadOnly["IdentityTypeExisting"] != nil ||
			rawError.Info_ReadOnly["IdentityTypeIncoming"] == string(model.IdentityTypeOAuth)) {
			return rawError
		} else if rawError.Reason == "InvariantViolated" {
			cause, ok := rawError.Info_ReadOnly["cause"].(map[string]any)
			if !ok {
				return nil
			}
			kind, ok := cause["kind"].(string)
			if !ok {
				return nil
			}
			if kind == "DuplicatedIdentity" {
				return rawError
			}
		}

		return nil
	}

	return OAuthErrorViewModel{
		OAuthError: getOAuthError(),
	}
}
