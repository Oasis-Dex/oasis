package math

import (
	"github.com/osmosis-labs/osmosis/oasismath"
	"github.com/dubious-tom/oasis/v31/x/concentrated-liquidity/types"
)

var (
	sdkOneDec      = oasismath.OneDec()
	sdkTenDec      = oasismath.NewDec(10)
	powersOfTen    []oasismath.Dec
	negPowersOfTen []oasismath.Dec

	oasismathBigOneDec = oasismath.NewBigDec(1)
	oasismathBigTenDec = oasismath.NewBigDec(10)
	bigPowersOfTen    []oasismath.BigDec
	bigNegPowersOfTen []oasismath.BigDec

	// 9 * 10^(-types.ExponentAtPriceOne), where types.ExponentAtPriceOne is non-positive and is s.t.
	// this answer fits well within an int64.
	geometricExponentIncrementDistanceInTicks = 9 * oasismath.NewDec(10).PowerMut(uint64(-types.ExponentAtPriceOne)).TruncateInt64()
)

// Builds metadata for every additive tickspacing exponent, namely:
// * what is the first price this tick spacing applies to
// * what is the first tick this applies for
// * (saves on pre-compute) what is the additive increment per tick.
//
// This would be stored in a map, keyed by:
// 0 => (1.00, 10^(types.ExponentAtPriceOne), 0)
// 1 => (10, 10^(1 + types.ExponentAtPriceOne), 9 * types.ExponentAtPriceOne)
// 2 => (100, 10^(2 + types.ExponentAtPriceOne), 9 * (types.ExponentAtPriceOne + 1))
// -1 => (0.1, 10^(types.ExponentAtPriceOne - 1), 9 * (types.ExponentAtPriceOne - 1))
type tickExpIndexData struct {
	// if price < initialPrice, we are not in this exponent range.
	initialPrice oasismath.BigDec
	// if price >= maxPrice, we are not in this exponent range.
	maxPrice oasismath.BigDec
	// TODO: Change to normal Dec, if min spot price increases.
	// additive increment per tick here.
	additiveIncrementPerTick oasismath.BigDec
	// the tick that corresponds to initial price
	initialTick int64
}

var tickExpCache map[int64]*tickExpIndexData = make(map[int64]*tickExpIndexData)

func buildTickExpCache() {
	// build positive indices first
	maxPrice := oasismathBigOneDec
	curExpIndex := int64(0)
	for maxPrice.LT(oasismath.BigDecFromDec(types.MaxSpotPrice)) {
		tickExpCache[curExpIndex] = &tickExpIndexData{
			// price range 10^curExpIndex to 10^(curExpIndex + 1). (10, 100)
			initialPrice:             oasismathBigTenDec.PowerInteger(uint64(curExpIndex)),
			maxPrice:                 oasismathBigTenDec.PowerInteger(uint64(curExpIndex + 1)),
			additiveIncrementPerTick: powTenBigDec(types.ExponentAtPriceOne + curExpIndex),
			initialTick:              geometricExponentIncrementDistanceInTicks * curExpIndex,
		}
		maxPrice = tickExpCache[curExpIndex].maxPrice
		curExpIndex += 1
	}

	minPrice := oasismathBigOneDec
	curExpIndex = -1
	for minPrice.GT(oasismath.NewBigDecWithPrec(1, 30)) {
		tickExpCache[curExpIndex] = &tickExpIndexData{
			// price range 10^curExpIndex to 10^(curExpIndex + 1). (0.001, 0.01)
			initialPrice:             powTenBigDec(curExpIndex),
			maxPrice:                 powTenBigDec(curExpIndex + 1),
			additiveIncrementPerTick: powTenBigDec(types.ExponentAtPriceOne + curExpIndex),
			initialTick:              geometricExponentIncrementDistanceInTicks * curExpIndex,
		}
		minPrice = tickExpCache[curExpIndex].initialPrice
		curExpIndex -= 1
	}
}

// Set precision multipliers
func init() {
	negPowersOfTen = make([]oasismath.Dec, oasismath.DecPrecision+1)
	for i := 0; i <= oasismath.DecPrecision; i++ {
		negPowersOfTen[i] = sdkOneDec.Quo(sdkTenDec.Power(uint64(i)))
	}
	// 10^77 < oasismath.MaxInt < 10^78
	powersOfTen = make([]oasismath.Dec, 77)
	for i := 0; i <= 76; i++ {
		powersOfTen[i] = sdkTenDec.Power(uint64(i))
	}

	bigNegPowersOfTen = make([]oasismath.BigDec, oasismath.BigDecPrecision+1)
	for i := 0; i <= oasismath.BigDecPrecision; i++ {
		bigNegPowersOfTen[i] = oasismathBigOneDec.Quo(oasismathBigTenDec.PowerInteger(uint64(i)))
	}
	// 10^308 < oasismath.MaxInt < 10^309
	bigPowersOfTen = make([]oasismath.BigDec, 309)
	for i := 0; i <= 308; i++ {
		bigPowersOfTen[i] = oasismathBigTenDec.PowerInteger(uint64(i))
	}

	buildTickExpCache()
}
