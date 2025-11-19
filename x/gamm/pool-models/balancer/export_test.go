package balancer

import (
	sdk "github.com/cosmos/cosmos-sdk/types"

	"github.com/osmosis-labs/osmosis/oasismath"
)

const (
	ErrMsgFormatRepeatingPoolAssetsNotAllowed = formatRepeatingPoolAssetsNotAllowedErrFormat
	ErrMsgFormatNoPoolAssetFound              = formatNoPoolAssetFoundErrFormat
)

var (
	ErrMsgFormatFailedInterimLiquidityUpdate = failedInterimLiquidityUpdateErrFormat

	CalcPoolSharesOutGivenSingleAssetIn   = calcPoolSharesOutGivenSingleAssetIn
	CalcSingleAssetInGivenPoolSharesOut   = calcSingleAssetInGivenPoolSharesOut
	UpdateIntermediaryPoolAssetsLiquidity = updateIntermediaryPoolAssetsLiquidity

	GetPoolAssetsByDenom = getPoolAssetsByDenom
	EnsureDenomInPool    = ensureDenomInPool
)

func (p *Pool) CalcSingleAssetJoin(tokenIn sdk.Coin, spreadFactor oasismath.Dec, tokenInPoolAsset PoolAsset, totalShares oasismath.Int) (numShares oasismath.Int, err error) {
	return p.calcSingleAssetJoin(tokenIn, spreadFactor, tokenInPoolAsset, totalShares)
}

func (p *Pool) CalcJoinSingleAssetTokensIn(tokensIn sdk.Coins, totalSharesSoFar oasismath.Int, poolAssetsByDenom map[string]PoolAsset, spreadFactor oasismath.Dec) (oasismath.Int, sdk.Coins, error) {
	return p.calcJoinSingleAssetTokensIn(tokensIn, totalSharesSoFar, poolAssetsByDenom, spreadFactor)
}
