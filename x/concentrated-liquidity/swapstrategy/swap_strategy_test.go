package swapstrategy_test

import (
	"fmt"
	"testing"

	sdk "github.com/cosmos/cosmos-sdk/types"
	"github.com/stretchr/testify/suite"

	"github.com/osmosis-labs/osmosis/oasismath"
	"github.com/osmosis-labs/osmosis/osmoutils/osmoassert"
	"github.com/dubious-tom/oasis/v31/app/apptesting"
	cl "github.com/dubious-tom/oasis/v31/x/concentrated-liquidity"
	"github.com/dubious-tom/oasis/v31/x/concentrated-liquidity/swapstrategy"
	"github.com/dubious-tom/oasis/v31/x/concentrated-liquidity/types"
)

type StrategyTestSuite struct {
	apptesting.KeeperTestHelper
}

type position struct {
	lowerTick int64
	upperTick int64
}

const (
	defaultPoolId      = uint64(1)
	initialCurrentTick = int64(0)
	ETH                = "eth"
	USDC               = "usdc"
)

var (
	zero                    = oasismath.NewDec(0)
	one                     = oasismath.NewDec(1)
	two                     = oasismath.NewDec(2)
	three                   = oasismath.NewDec(3)
	four                    = oasismath.NewDec(4)
	five                    = oasismath.NewDec(5)
	zeroBigDec              = oasismath.ZeroBigDec()
	sqrt5000                = oasismath.MustNewDecFromStr("70.710678118654752440") // 5000
	defaultSqrtPriceLower   = oasismath.MustNewDecFromStr("70.688664163408836321") // approx 4996.89
	defaultSqrtPriceUpper   = sqrt5000
	defaultAmountOne        = oasismath.MustNewDecFromStr("66829187.967824033199646915")
	defaultAmountZero       = oasismath.MustNewDecFromStr("13369.999999999998920002")
	defaultAmountZeroBigDec = oasismath.MustNewBigDecFromStr("13369.999999999998920003259839786649584880")
	defaultLiquidity        = oasismath.MustNewDecFromStr("3035764687.503020836176699298")
	defaultSpreadReward     = oasismath.MustNewDecFromStr("0.03")
	defaultTickSpacing      = uint64(100)
	defaultAmountReserves   = oasismath.NewInt(1_000_000_000)
	DefaultCoins            = sdk.NewCoins(sdk.NewCoin(ETH, defaultAmountReserves), sdk.NewCoin(USDC, defaultAmountReserves))
	oneULPDec               = oasismath.SmallestDec()
	oneULPBigDec            = oasismath.SmallestBigDec()
)

func TestStrategyTestSuite(t *testing.T) {
	suite.Run(t, new(StrategyTestSuite))
}

func (suite *StrategyTestSuite) SetupTest() {
	suite.Setup()
}

type tickIteratorTest struct {
	currentTick     int64
	preSetPositions []position
	tickSpacing     uint64

	expectIsValid  bool
	expectNextTick int64
	expectError    error
}

func (suite *StrategyTestSuite) runTickIteratorTest(strategy swapstrategy.SwapStrategy, tc tickIteratorTest) {
	pool := suite.PrepareCustomConcentratedPool(suite.TestAccs[0], ETH, USDC, tc.tickSpacing, oasismath.ZeroDec())
	suite.setupPresetPositions(pool.GetId(), tc.preSetPositions)

	// refetch pool
	pool, err := suite.App.ConcentratedLiquidityKeeper.GetConcentratedPoolById(suite.Ctx, pool.GetId())
	suite.Require().NoError(err)

	currentTick := pool.GetCurrentTick()
	suite.Require().Equal(int64(0), currentTick)

	iter := strategy.InitializeNextTickIterator(suite.Ctx, defaultPoolId, currentTick)
	defer iter.Close()

	suite.Require().Equal(tc.expectIsValid, iter.Valid())
	if tc.expectIsValid {
		actualNextTick, err := types.TickIndexFromBytes(iter.Key())
		suite.Require().NoError(err)
		suite.Require().Equal(tc.expectNextTick, actualNextTick)
	}
}

func (suite *StrategyTestSuite) setupPresetPositions(poolId uint64, positions []position) {
	clMsgServer := cl.NewMsgServerImpl(suite.App.ConcentratedLiquidityKeeper)
	for _, pos := range positions {
		suite.FundAcc(suite.TestAccs[0], DefaultCoins.Add(DefaultCoins...))
		_, err := clMsgServer.CreatePosition(suite.Ctx, &types.MsgCreatePosition{
			PoolId:          poolId,
			Sender:          suite.TestAccs[0].String(),
			LowerTick:       pos.lowerTick,
			UpperTick:       pos.upperTick,
			TokensProvided:  DefaultCoins.Add(sdk.NewCoin(USDC, oasismath.OneInt())),
			TokenMinAmount0: oasismath.ZeroInt(),
			TokenMinAmount1: oasismath.ZeroInt(),
		})
		suite.Require().NoError(err)
	}
}

// TestComputeSwapState_Inverse validates that out given in and in given out compute swap steps
// for one strategy produce the same results as the other given inverse inputs.
// That is, if we swap in A of token0 and expect to get out B of token 1,
// we should be able to get A of token 0 in when swapping out for B of token 1.
// Note that the expected values in this test are
// computed with x/concentrated-liquidity/python/clmath.py
func (suite *StrategyTestSuite) TestComputeSwapState_Inverse() {
	var (
		errToleranceOne = oasismath.ErrTolerance{
			AdditiveTolerance: oasismath.OneDec(),
			RoundingDir:       oasismath.RoundUp,
		}

		errToleranceSmall = oasismath.ErrTolerance{
			AdditiveTolerance: oasismath.NewDecFromIntWithPrec(oasismath.OneInt(), 5),
		}
	)

	testCases := map[string]struct {
		sqrtPriceCurrent oasismath.Dec
		sqrtPriceTarget  oasismath.Dec
		liquidity        oasismath.Dec
		amountIn         oasismath.Dec
		amountOut        oasismath.Dec
		zeroForOne       bool
		spreadFactor     oasismath.Dec

		expectedSqrtPriceNextOutGivenIn oasismath.BigDec
		expectedSqrtPriceNextInGivenOut oasismath.BigDec
		expectedAmountIn                oasismath.Dec
		expectedAmountOut               oasismath.Dec
	}{
		"1: one_for_zero__not_equal_target__no_spread_reward": {
			sqrtPriceCurrent: sqrt5000,                                            // 5000
			sqrtPriceTarget:  oasismath.MustNewDecFromStr("70.724818840347693039"), // 5002
			liquidity:        oasismath.MustNewDecFromStr("3035764687.503020836176699298"),
			amountIn:         oasismath.NewDec(42000000),
			amountOut:        oasismath.NewDec(8398),
			zeroForOne:       false,
			spreadFactor:     oasismath.ZeroDec(),

			// get_next_sqrt_price_from_amount1_in_round_down(liquidity, sqrtPriceCurrent, tokenIn)
			expectedSqrtPriceNextOutGivenIn: oasismath.MustNewBigDecFromStr("70.724513183069625078753200000000838853"), // approx 5001.96

			// tokenOut = round_sdk_prec_down(calc_amount_zero_delta(liquidity, Decimal('70.724513183069625078753200000000838853'), sqrtPriceCurrent, False))
			// get_next_sqrt_price_from_amount0_out_round_up(liquidity, sqrtPriceCurrent, tokenOut)
			expectedSqrtPriceNextInGivenOut: oasismath.MustNewBigDecFromStr("70.724513183069625078753199315615320286"), // approx 5001.96

			expectedAmountIn:  oasismath.NewDec(42000000),
			expectedAmountOut: oasismath.NewDec(8398),
		},
		"2: zero_for_one__not_equal_target_no_spread_reward": {
			sqrtPriceCurrent: sqrt5000,                                            // 5000
			sqrtPriceTarget:  oasismath.MustNewDecFromStr("70.682388188289167342"), // 4996
			liquidity:        oasismath.MustNewDecFromStr("3035764687.503020836176699298"),
			amountIn:         oasismath.NewDec(13370),
			amountOut:        oasismath.NewDec(66829187),
			zeroForOne:       true,
			spreadFactor:     oasismath.ZeroDec(),

			// get_next_sqrt_price_from_amount0_in_round_up(liquidity, sqrtPriceCurrent, tokenIn)
			expectedSqrtPriceNextOutGivenIn: oasismath.MustNewBigDecFromStr("70.688664163408836319222318760848762802"), // approx 4996.89

			// tokenOut = round_sdk_prec_down(calc_amount_one_delta(liquidity, Decimal('70.688664163408836319222318760848762802'), sqrtPriceCurrent, False))
			// get_next_sqrt_price_from_amount1_out_round_down(liquidity, sqrtPriceCurrent, tokenOut)
			expectedSqrtPriceNextInGivenOut: oasismath.MustNewBigDecFromStr("70.688664163408836319222318761064639455"), // approx 4996.89

			expectedAmountIn:  oasismath.NewDec(13370),
			expectedAmountOut: oasismath.NewDec(66829187),
		},
		"3: one_for_zero__equal_target__no_spread_reward": {
			sqrtPriceCurrent: sqrt5000,                                            // 5000
			sqrtPriceTarget:  oasismath.MustNewDecFromStr("70.724513183069625078"), // approx 5001.96
			liquidity:        oasismath.MustNewDecFromStr("3035764687.503020836176699298"),
			amountIn:         oasismath.NewDec(42000000),
			amountOut:        oasismath.NewDec(8398),
			spreadFactor:     oasismath.ZeroDec(),

			zeroForOne: false,
			// same as target
			expectedSqrtPriceNextOutGivenIn: oasismath.MustNewBigDecFromStr("70.724513183069625078"), // approx 5001.96

			// tokenOut = round_sdk_prec_down(calc_amount_zero_delta(liquidity, Decimal('70.724513183069625078'), sqrtPriceCurrent, False))
			// get_next_sqrt_price_from_amount0_out_round_up(liquidity, sqrtPriceCurrent, tokenOut)
			expectedSqrtPriceNextInGivenOut: oasismath.MustNewBigDecFromStr("70.724513183069625077999998811165066229"), // approx 5001.96

			expectedAmountIn:  oasismath.NewDec(42000000),
			expectedAmountOut: oasismath.NewDec(8398),
		},
		"4: zero_for_one__equal_target__no_spread_reward": {
			sqrtPriceCurrent: sqrt5000,                                            // 5000
			sqrtPriceTarget:  oasismath.MustNewDecFromStr("70.688664163408836320"), // approx 4996.89
			liquidity:        oasismath.MustNewDecFromStr("3035764687.503020836176699298"),
			amountIn:         oasismath.NewDec(13370),
			amountOut:        oasismath.NewDec(66829187),
			zeroForOne:       true,
			spreadFactor:     oasismath.ZeroDec(),

			// same as target
			expectedSqrtPriceNextOutGivenIn: oasismath.MustNewBigDecFromStr("70.688664163408836320"), // approx 4996.89

			// tokenOut = round_sdk_prec_down(calc_amount_one_delta(liquidity, Decimal('70.688664163408836320'), sqrtPriceCurrent, False))
			// get_next_sqrt_price_from_amount1_out_round_down(liquidity, sqrtPriceCurrent, tokenOut)
			expectedSqrtPriceNextInGivenOut: oasismath.MustNewBigDecFromStr("70.688664163408836320000000000232703515"), // approx 4996.89

			expectedAmountIn:  oasismath.NewDec(13370),
			expectedAmountOut: oasismath.NewDec(66829187),
		},
	}

	for name, tc := range testCases {
		tc := tc
		suite.Run(name, func() {
			sut := swapstrategy.New(tc.zeroForOne, oasismath.ZeroBigDec(), suite.App.GetKey(types.ModuleName), oasismath.ZeroDec())
			sqrtPriceNextOutGivenIn, amountInOutGivenIn, amountOutOutGivenIn, _ := sut.ComputeSwapWithinBucketOutGivenIn(oasismath.BigDecFromDec(tc.sqrtPriceCurrent), oasismath.BigDecFromDec(tc.sqrtPriceTarget), tc.liquidity, tc.amountIn)
			suite.Require().Equal(tc.expectedSqrtPriceNextOutGivenIn.String(), sqrtPriceNextOutGivenIn.String())

			fmt.Println("amountOutOutGivenIn", amountOutOutGivenIn)

			sqrtPriceNextInGivenOut, amountOutInGivenOut, amountInInGivenOut, _ := sut.ComputeSwapWithinBucketInGivenOut(oasismath.BigDecFromDec(tc.sqrtPriceCurrent), oasismath.BigDecFromDec(tc.sqrtPriceTarget), tc.liquidity, amountOutOutGivenIn)

			suite.Require().Equal(tc.expectedSqrtPriceNextInGivenOut.String(), sqrtPriceNextInGivenOut.String())

			// Tolerance of 1 with rounding up because we round up for in given out.
			// This is to ensure that inflow into the pool is rounded in favor of the pool.
			osmoassert.Equal(suite.T(), errToleranceOne,
				oasismath.BigDecFromDec(amountInOutGivenIn),
				oasismath.BigDecFromDec(amountInInGivenOut),
			)

			// These should be approximately equal. The difference stems from minor roundings and truncations in the intermediary calculations.
			osmoassert.Equal(suite.T(), errToleranceSmall,
				oasismath.BigDecFromDec(amountOutOutGivenIn),
				oasismath.BigDecFromDec(amountOutInGivenOut),
			)
		})
	}
}

func (suite *StrategyTestSuite) TestGetPriceLimit() {
	tests := map[string]struct {
		zeroForOne bool
		expected   oasismath.BigDec
	}{
		"zero for one -> min": {
			zeroForOne: true,
			expected:   types.MinSpotPriceBigDec,
		},
		"one for zero -> max": {
			zeroForOne: false,
			expected:   types.MaxSpotPriceBigDec,
		},
	}

	for name, tc := range tests {
		suite.Run(name, func() {
			priceLimit := swapstrategy.GetPriceLimit(tc.zeroForOne)
			suite.Require().Equal(tc.expected, priceLimit)
		})
	}
}

// validates that the correct sqrt price limits are returned
// as dictated by the GetSqrtPriceLimit spec.
// Tests that the correct sqrt function is used depending
// on the value of the priceLimit input. Below min, the big dec sqrt is used.
// Above min, the dec sqrt is used.
func (suite *StrategyTestSuite) TestGetSqrtPriceLimit() {
	var (
		// The ULP difference between the values is made for testing
		// the execution flow of `GetSqrtPriceLimit`. This is unrelated
		// to testing monotonicity of tick-to-sqrt price conversions
		// that can be found in the rest of the test suite.
		oneULPUnderThreshold = types.MinSpotPriceBigDec.Sub(oneULPBigDec)
		atThreshold          = types.MinSpotPriceBigDec
		oneULPAboveThreshold = types.MinSpotPriceBigDec.Add(oneULPBigDec)
	)

	tests := map[string]struct {
		zeroForOne bool
		priceLimit oasismath.BigDec
		expected   oasismath.BigDec

		expectedError error
	}{
		"zero for one -> min": {
			zeroForOne: true,
			priceLimit: types.MinSpotPriceBigDec,
			expected:   types.MinSqrtPriceBigDec,
		},
		"one for zero -> max": {
			zeroForOne: false,
			priceLimit: types.MaxSpotPriceBigDec,
			expected:   types.MaxSqrtPriceBigDec,
		},
		"zero and zero for one -> min": {
			zeroForOne: true,
			priceLimit: zeroBigDec,
			expected:   types.MinSqrtPriceBigDec,
		},
		"zero and one for zero -> max": {
			zeroForOne: false,
			priceLimit: zeroBigDec,
			expected:   types.MaxSqrtPriceBigDec,
		},
		"higher than max and zero for one -> overflow error": {
			zeroForOne: false,
			priceLimit: types.MaxSpotPriceBigDec.Add(oneULPBigDec),

			expectedError: types.PriceBoundError{ProvidedPrice: types.MaxSpotPriceBigDec.Add(oneULPBigDec), MinSpotPrice: types.MinSpotPriceV2, MaxSpotPrice: types.MaxSpotPrice},
		},
		"higher than max and one for zero -> overflow error": {
			zeroForOne: true,
			priceLimit: types.MaxSpotPriceBigDec.Add(oneULPBigDec),

			expectedError: types.PriceBoundError{ProvidedPrice: types.MaxSpotPriceBigDec.Add(oneULPBigDec), MinSpotPrice: types.MinSpotPriceV2, MaxSpotPrice: types.MaxSpotPrice},
		},
		"under 10^-12, big dec sqrt is used": {
			zeroForOne: true,
			priceLimit: oneULPUnderThreshold,

			expected: oasismath.MustMonotonicSqrtBigDec(oneULPUnderThreshold),
		},
		"at 10^-12 price threshold, dec sqrt is used": {
			zeroForOne: true,
			priceLimit: atThreshold,

			expected: oasismath.BigDecFromDec(oasismath.MustMonotonicSqrt(atThreshold.Dec())),
		},
		"above 10^-12, dec sqrt is used": {
			zeroForOne: true,
			priceLimit: oneULPAboveThreshold,

			expected: oasismath.BigDecFromDec(oasismath.MustMonotonicSqrt(oneULPAboveThreshold.Dec())),
		},
	}

	for name, tc := range tests {
		suite.Run(name, func() {
			priceLimit, err := swapstrategy.GetSqrtPriceLimit(tc.priceLimit, tc.zeroForOne)

			if tc.expectedError != nil {
				suite.Require().Error(err)
				suite.Require().Equal(tc.expectedError.Error(), err.Error())
				return
			}

			suite.Require().NoError(err)
			suite.Require().Equal(tc.expected, priceLimit)
		})
	}
}
