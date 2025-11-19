// This file defines helpers for querying
// the cosmwasm pool contract from the cosmwasm pool module.
package msg

import (
	sdk "github.com/cosmos/cosmos-sdk/types"

	"github.com/osmosis-labs/osmosis/oasismath"
)

// CalcOutAmtGivenIn
func NewCalcOutAmtGivenInRequest(tokenIn sdk.Coin, tokenOutDenom string, swapFee oasismath.Dec) CalcOutAmtGivenInRequest {
	return CalcOutAmtGivenInRequest{
		CalcOutAmtGivenIn: CalcOutAmtGivenIn{
			TokenIn:       tokenIn,
			TokenOutDenom: tokenOutDenom,
			SwapFee:       swapFee,
		},
	}
}

// CalcInAmtGivenOut
func NewCalcInAmtGivenOutRequest(tokenInDenom string, tokenOut sdk.Coin, swapFee oasismath.Dec) CalcInAmtGivenOutRequest {
	return CalcInAmtGivenOutRequest{
		CalcInAmtGivenOut: CalcInAmtGivenOut{
			TokenInDenom: tokenInDenom,
			TokenOut:     tokenOut,
			SwapFee:      swapFee,
		},
	}
}
