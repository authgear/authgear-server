package mcp

import (
	"github.com/google/wire"
)

var DependencySet = wire.NewSet(
	wire.Struct(new(TokenVerifier), "*"),
	wire.Struct(new(Service), "*"),
	wire.Struct(new(ResourceChecker), "*"),
)
