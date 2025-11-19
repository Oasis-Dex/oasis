package stableswap

import (
	"math/rand"
	"testing"

	"github.com/osmosis-labs/osmosis/oasismath"
)

func BenchmarkCFMM(b *testing.B) {
	// Uses solveCfmm
	for i := 0; i < b.N; i++ {
		runCalcCFMM(solveCfmm)
	}
}

func BenchmarkBinarySearchMultiAsset(b *testing.B) {
	for i := 0; i < b.N; i++ {
		runCalcMultiAsset(solveCFMMBinarySearchMulti)
	}
}

func runCalcCFMM(solve func(oasismath.BigDec, oasismath.BigDec, []oasismath.BigDec, oasismath.BigDec) oasismath.BigDec) {
	xReserve := oasismath.NewBigDec(rand.Int63n(100000) + 50000)
	yReserve := oasismath.NewBigDec(rand.Int63n(100000) + 50000)
	yIn := oasismath.NewBigDec(rand.Int63n(100000))
	solve(xReserve, yReserve, []oasismath.BigDec{}, yIn)
}

func runCalcTwoAsset(solve func(oasismath.BigDec, oasismath.BigDec, oasismath.BigDec) oasismath.BigDec) {
	xReserve := oasismath.NewBigDec(rand.Int63n(100000) + 50000)
	yReserve := oasismath.NewBigDec(rand.Int63n(100000) + 50000)
	yIn := oasismath.NewBigDec(rand.Int63n(100000))
	solve(xReserve, yReserve, yIn)
}

func runCalcMultiAsset(solve func(oasismath.BigDec, oasismath.BigDec, oasismath.BigDec, oasismath.BigDec) oasismath.BigDec) {
	xReserve := oasismath.NewBigDec(rand.Int63n(100000) + 50000)
	yReserve := oasismath.NewBigDec(rand.Int63n(100000) + 50000)
	mReserve := oasismath.NewBigDec(rand.Int63n(100000) + 50000)
	nReserve := oasismath.NewBigDec(rand.Int63n(100000) + 50000)
	w := mReserve.Mul(mReserve).Add(nReserve.Mul(nReserve))
	yIn := oasismath.NewBigDec(rand.Int63n(100000))
	solve(xReserve, yReserve, w, yIn)
}
