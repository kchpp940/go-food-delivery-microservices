package config

import "go.uber.org/fx"

// Module provided to fxlog
// https://uber-go.github.io/fx/modules.html
var Module = fx.Module("appconfigfx",
	fx.Provide(
		NewConfig,
		NewGrpcClients,
		ProvideProductsServiceClient,
	),
)
