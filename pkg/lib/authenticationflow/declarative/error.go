package declarative

import (
	"github.com/authgear/authgear-server/pkg/api/apierrors"
	"github.com/authgear/authgear-server/pkg/lib/authenticationflow"
)

var ErrFlowNotFound = apierrors.NotFound.WithReason("AuthenticationFlowFlowNotFound").New("flow not found")

var InvalidTargetStep = apierrors.InternalError.WithReason("AuthenticationFlowInvalidTargetStep")
var InvalidFlowConfig = apierrors.InternalError.WithReason("AuthenticationFlowInvalidFlowConfig")

var ErrDifferentUserID = authenticationflow.ErrDifferentUserID
var ErrNoUserID = authenticationflow.ErrNoUserID

// ErrNoAnonymousUserToPromote shares the reason of ErrNoUserID: the promote flow has no user.
var ErrNoAnonymousUserToPromote = apierrors.BadRequest.
	WithReason("AuthenticationFlowNoUserID").
	New("promote flow needs an anonymous login_hint with jwt or promotion_code")

var ErrNoPublicSignup = apierrors.Forbidden.
	WithReason("AuthenticationFlowNoPublicSignup").
	SkipLoggingToExternalService().
	New("public signup is disabled")

var ErrSelectAccountSessionChanged = apierrors.Unauthorized.
	WithReason("SelectAccountSessionChanged").
	New("session no longer matches the selected account")
