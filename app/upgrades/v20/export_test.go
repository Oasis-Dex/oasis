package v20

import (
	sdk "github.com/cosmos/cosmos-sdk/types"

	"github.com/dubious-tom/oasis/v31/app/keepers"
)

func CreateGroupsForIncentivePairs(ctx sdk.Context, keepers *keepers.AppKeepers) error {
	return createGroupsForIncentivePairs(ctx, keepers)
}
