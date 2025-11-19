package swapstrategy

import "github.com/osmosis-labs/osmosis/oasismath"

func ComputeSpreadRewardChargePerSwapStepOutGivenIn(hasReachedTarget bool, amountIn, amountSpecifiedRemaining, spreadFactor oasismath.Dec) oasismath.Dec {
	spreadFactorOverOneMinusSpreadFactorGetter := func() oasismath.Dec {
		return spreadFactor.QuoRoundUp(oneDec.Sub(spreadFactor))
	}
	return computeSpreadRewardChargePerSwapStepOutGivenIn(hasReachedTarget, amountIn, amountSpecifiedRemaining, spreadFactor, spreadFactorOverOneMinusSpreadFactorGetter)
}

func ComputeSpreadRewardChargeFromAmountIn(amountIn, spreadFactor oasismath.Dec) oasismath.Dec {
	return computeSpreadRewardChargeFromAmountIn(amountIn, spreadFactor.QuoRoundUp(oneDec.Sub(spreadFactor)))
}
