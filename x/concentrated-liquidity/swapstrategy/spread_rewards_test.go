package swapstrategy_test

import (
	"github.com/osmosis-labs/osmosis/oasismath"
	"github.com/osmosis-labs/osmosis/osmoutils/osmoassert"
	"github.com/dubious-tom/oasis/v31/x/concentrated-liquidity/swapstrategy"
)

var onePercentSpreadFactor = oasismath.NewDecWithPrec(1, 2)

func (suite *StrategyTestSuite) TestComputespreadRewardChargePerSwapStepOutGivenIn() {
	tests := map[string]struct {
		currentSqrtPrice         oasismath.Dec
		hasReachedTarget         bool
		amountIn                 oasismath.Dec
		amountSpecifiedRemaining oasismath.Dec
		spreadFactor             oasismath.Dec

		expectedspreadRewardCharge oasismath.Dec
		expectPanic                bool
	}{
		"reached target -> charge spread factor on amount in": {
			hasReachedTarget:         true,
			amountIn:                 oasismath.NewDec(100),
			amountSpecifiedRemaining: five,
			spreadFactor:             onePercentSpreadFactor,

			// amount in * spread factor / (1 - spread factor)
			expectedspreadRewardCharge: swapstrategy.ComputeSpreadRewardChargeFromAmountIn(oasismath.NewDec(100), onePercentSpreadFactor),
		},
		"did not reach target -> charge spread factor on the difference between amount remaining and amount in": {
			hasReachedTarget:         false,
			amountIn:                 five,
			amountSpecifiedRemaining: oasismath.NewDec(100),
			spreadFactor:             onePercentSpreadFactor,

			expectedspreadRewardCharge: oasismath.MustNewDecFromStr("95"),
		},
		"zero spread factor": {
			hasReachedTarget:           true,
			amountIn:                   five,
			amountSpecifiedRemaining:   oasismath.NewDec(100),
			spreadFactor:               oasismath.ZeroDec(),
			expectedspreadRewardCharge: oasismath.ZeroDec(),
		},
		"negative spread factor - panic": {
			hasReachedTarget:         false,
			amountIn:                 oasismath.NewDec(100),
			amountSpecifiedRemaining: five,
			spreadFactor:             oasismath.OneDec().Neg(),

			expectPanic: true,
		},
		"amount specified remaining < amount in leads to negative spread factor - panic": {
			hasReachedTarget:         false,
			amountIn:                 oasismath.NewDec(102),
			amountSpecifiedRemaining: oasismath.NewDec(101),
			spreadFactor:             onePercentSpreadFactor,

			// 101 - 102 = -1 -> panic
			expectPanic: true,
		},
	}

	for name, tc := range tests {
		tc := tc
		suite.Run(name, func() {
			suite.SetupTest()

			osmoassert.ConditionalPanic(suite.T(), tc.expectPanic, func() {
				actualspreadRewardCharge := swapstrategy.ComputeSpreadRewardChargePerSwapStepOutGivenIn(tc.hasReachedTarget, tc.amountIn, tc.amountSpecifiedRemaining, tc.spreadFactor)

				suite.Require().Equal(tc.expectedspreadRewardCharge, actualspreadRewardCharge)
			})
		})
	}
}
