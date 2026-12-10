package v501

import (
	"context"

	storetypes "cosmossdk.io/store/types"
	upgradetypes "cosmossdk.io/x/upgrade/types"
	"github.com/cosmos/cosmos-sdk/types/module"

	"github.com/irisnet/irishub/v5/app/upgrades"
)

// Upgrade coordinates the security dependency refresh. It has no store changes
// or module migrations, but all validators must switch binaries at the same
// height because CometBFT changes block-time validation.
var Upgrade = upgrades.Upgrade{
	UpgradeName:   "v5.0.1",
	StoreUpgrades: &storetypes.StoreUpgrades{},
	UpgradeHandlerConstructor: func(m *module.Manager, c module.Configurator, _ upgrades.Toolbox) upgradetypes.UpgradeHandler {
		return func(ctx context.Context, _ upgradetypes.Plan, fromVM module.VersionMap) (module.VersionMap, error) {
			return m.RunMigrations(ctx, c, fromVM)
		}
	},
}
