package declarative

import (
	"github.com/authgear/authgear-server/pkg/lib/config"
)

func GeneratePromoteFlowConfig(cfg *config.AppConfig) *config.AuthenticationFlowSignupFlow {
	return GeneratePromoteFlowConfigWithOptions(cfg, GenerateOptions{})
}

func GeneratePromoteFlowConfigWithOptions(cfg *config.AppConfig, opts GenerateOptions) *config.AuthenticationFlowSignupFlow {
	return GenerateSignupFlowConfigWithOptions(cfg, opts)
}
