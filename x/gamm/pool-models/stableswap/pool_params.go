package stableswap

import (
	"github.com/osmosis-labs/osmosis/oasismath"
	"github.com/dubious-tom/oasis/v31/x/gamm/types"
)

func (params PoolParams) Validate() error {
	if params.ExitFee.IsNegative() {
		return types.ErrNegativeExitFee
	}

	if params.ExitFee.GTE(oasismath.OneDec()) {
		return types.ErrTooMuchExitFee
	}

	if params.SwapFee.IsNegative() {
		return types.ErrNegativeSpreadFactor
	}

	if params.SwapFee.GTE(oasismath.OneDec()) {
		return types.ErrTooMuchSpreadFactor
	}
	return nil
}
