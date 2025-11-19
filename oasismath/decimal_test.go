package oasismath_test

import (
	"bytes"
	"encoding/json"
	"fmt"
	"math/big"
	"testing"

	"github.com/stretchr/testify/require"
	"github.com/stretchr/testify/suite"
	"gopkg.in/yaml.v2"

	"github.com/osmosis-labs/osmosis/oasismath"
)

type decimalTestSuite struct {
	suite.Suite
}

var (
	zeroAdditiveErrTolerance = oasismath.ErrTolerance{
		AdditiveTolerance: oasismath.ZeroDec(),
	}
)

func TestDecimalTestSuite(t *testing.T) {
	suite.Run(t, new(decimalTestSuite))
}

// assertMutResult given expected value after applying a math operation, a start value,
// mutative and non mutative results with start values, asserts that mutation are only applied
// to the mutative versions. Also, asserts that both results match the expected value.
func (s *decimalTestSuite) assertMutResult(expectedResult, startValue, mutativeResult, nonMutativeResult, mutativeStartValue, nonMutativeStartValue oasismath.BigDec) {
	// assert both results are as expected.
	s.Require().Equal(expectedResult, mutativeResult)
	s.Require().Equal(expectedResult, nonMutativeResult)

	// assert that mutative method mutated the receiver
	s.Require().Equal(mutativeStartValue, expectedResult)
	// assert that non-mutative method did not mutate the receiver
	s.Require().Equal(nonMutativeStartValue, startValue)
}

func (s *decimalTestSuite) TestAddMut() {
	toAdd := oasismath.MustNewBigDecFromStr("10")
	tests := map[string]struct {
		startValue        oasismath.BigDec
		expectedMutResult oasismath.BigDec
	}{
		"0":  {oasismath.NewBigDec(0), oasismath.NewBigDec(10)},
		"1":  {oasismath.NewBigDec(1), oasismath.NewBigDec(11)},
		"10": {oasismath.NewBigDec(10), oasismath.NewBigDec(20)},
	}

	for name, tc := range tests {
		s.Run(name, func() {
			startMut := tc.startValue.Clone()
			startNonMut := tc.startValue.Clone()

			resultMut := startMut.AddMut(toAdd)
			resultNonMut := startNonMut.Add(toAdd)

			s.assertMutResult(tc.expectedMutResult, tc.startValue, resultMut, resultNonMut, startMut, startNonMut)
		})
	}
}

func (s *decimalTestSuite) TestQuoMut() {
	quoBy := oasismath.MustNewBigDecFromStr("2")
	tests := map[string]struct {
		startValue        oasismath.BigDec
		expectedMutResult oasismath.BigDec
	}{
		"0":  {oasismath.NewBigDec(0), oasismath.NewBigDec(0)},
		"1":  {oasismath.NewBigDec(1), oasismath.MustNewBigDecFromStr("0.5")},
		"10": {oasismath.NewBigDec(10), oasismath.NewBigDec(5)},
	}

	for name, tc := range tests {
		s.Run(name, func() {
			startMut := tc.startValue.Clone()
			startNonMut := tc.startValue.Clone()

			resultMut := startMut.QuoMut(quoBy)
			resultNonMut := startNonMut.Quo(quoBy)

			s.assertMutResult(tc.expectedMutResult, tc.startValue, resultMut, resultNonMut, startMut, startNonMut)
		})
	}
}
func TestDecApproxEq(t *testing.T) {
	// d1 = 0.55, d2 = 0.6, tol = 0.1
	d1 := oasismath.NewBigDecWithPrec(55, 2)
	d2 := oasismath.NewBigDecWithPrec(6, 1)
	tol := oasismath.NewBigDecWithPrec(1, 1)

	require.True(oasismath.DecApproxEq(t, d1, d2, tol))

	// d1 = 0.55, d2 = 0.6, tol = 1E-5
	d1 = oasismath.NewBigDecWithPrec(55, 2)
	d2 = oasismath.NewBigDecWithPrec(6, 1)
	tol = oasismath.NewBigDecWithPrec(1, 5)

	require.False(oasismath.DecApproxEq(t, d1, d2, tol))

	// d1 = 0.6, d2 = 0.61, tol = 0.01
	d1 = oasismath.NewBigDecWithPrec(6, 1)
	d2 = oasismath.NewBigDecWithPrec(61, 2)
	tol = oasismath.NewBigDecWithPrec(1, 2)

	require.True(oasismath.DecApproxEq(t, d1, d2, tol))
}

// create a decimal from a decimal string (ex. "1234.5678")
func (s *decimalTestSuite) MustNewDecFromStr(str string) (d oasismath.BigDec) {
	d, err := oasismath.NewBigDecFromStr(str)
	s.Require().NoError(err)

	return d
}

func (s *decimalTestSuite) TestNewDecFromStr() {
	largeBigInt, success := new(big.Int).SetString("3144605511029693144278234343371835", 10)
	s.Require().True(success)

	tests := []struct {
		decimalStr string
		expErr     bool
		exp        oasismath.BigDec
	}{
		{"", true, oasismath.BigDec{}},
		{"0.-75", true, oasismath.BigDec{}},
		{"0", false, oasismath.NewBigDec(0)},
		{"1", false, oasismath.NewBigDec(1)},
		{"1.1", false, oasismath.NewBigDecWithPrec(11, 1)},
		{"0.75", false, oasismath.NewBigDecWithPrec(75, 2)},
		{"0.8", false, oasismath.NewBigDecWithPrec(8, 1)},
		{"0.11111", false, oasismath.NewBigDecWithPrec(11111, 5)},
		{"314460551102969.31442782343433718353144278234343371835", true, oasismath.NewBigDec(3141203149163817869)},
		{
			"314460551102969314427823434337.18357180924882313501835718092488231350",
			true, oasismath.NewBigDecFromBigIntWithPrec(largeBigInt, 4),
		},
		{
			"314460551102969314427823434337.1835",
			false, oasismath.NewBigDecFromBigIntWithPrec(largeBigInt, 4),
		},
		{".", true, oasismath.BigDec{}},
		{".0", true, oasismath.NewBigDec(0)},
		{"1.", true, oasismath.NewBigDec(1)},
		{"foobar", true, oasismath.BigDec{}},
		{"0.foobar", true, oasismath.BigDec{}},
		{"0.foobar.", true, oasismath.BigDec{}},
		{"179769313486231590772930519078902473361797697894230657273430081157732675805500963132708477322407536021120113879871393357658789768814416622492847430639474124377767893424865485276302219601246094119453082952085005768838150682342462881473913110540827237163350510684586298239947245938479716304835356329624224137216", true, oasismath.BigDec{}},
	}

	for tcIndex, tc := range tests {
		res, err := oasismath.NewBigDecFromStr(tc.decimalStr)
		if tc.expErr {
			s.Require().NotNil(err, "error expected, decimalStr %v, tc %v", tc.decimalStr, tcIndex)
		} else {
			s.Require().Nil(err, "unexpected error, decimalStr %v, tc %v", tc.decimalStr, tcIndex)
			s.Require().True(res.Equal(tc.exp), "equality was incorrect, res %v, exp %v, tc %v", res, tc.exp, tcIndex)
		}

		// negative tc
		res, err = oasismath.NewBigDecFromStr("-" + tc.decimalStr)
		if tc.expErr {
			s.Require().NotNil(err, "error expected, decimalStr %v, tc %v", tc.decimalStr, tcIndex)
		} else {
			s.Require().Nil(err, "unexpected error, decimalStr %v, tc %v", tc.decimalStr, tcIndex)
			exp := tc.exp.Mul(oasismath.NewBigDec(-1))
			s.Require().True(res.Equal(exp), "equality was incorrect, res %v, exp %v, tc %v", res, exp, tcIndex)
		}
	}
}

var interestingDecNumbers = []string{
	"123456789012345678901234567890123456789012345678901234567890.123456789012345678901234567890123456",
	"111111111111111111111111111111111111111111111111111111111111.111111111111111111111111111111111111",
	"999999999999999999999999999999999999999999999999999999999999.999999999999999999999999999999999999",
	"3141592653589793238462643383279502884197169399375105820974944.592307816406286208998628034825342117", // Approximation of Pi, extended
	"1618033988749894848204586834365638117720309179805762862135448.622705260462818902449707207204189391", // Approximation of Phi, extended
	"2718281828459045235360287471352662497757247093699959574966967.627724076630353547594571382178525166", // Approximation of e, extended
	"101010101010101010101010101010101010101010101010101010101010.101010101010101010101010101010101010",  // Binary pattern extended
	"1234567899876543210123456789987654321012345678998765432101234.567899876543210123456789987654321012", // Ascending and descending pattern extended
	"1123581321345589144233377610987159725844181676510946173113801.986211915342546982272763642843251547", // Inspired by Fibonacci sequence, creatively adjusted
	"1428571428571428571428571428571428571428571428571428571428571.428571428571428571428571428571428571", // Repeating decimal for 1/7 extended
}

var interestingDecNumbersBigDec = []oasismath.BigDec{}
var interestingDecNumbersDec = []oasismath.Dec{}

func init() {
	for _, str := range interestingDecNumbers {
		d, err := oasismath.NewBigDecFromStr(str)
		if err != nil {
			panic(fmt.Sprintf("error parsing decimal string %v: %v", str, err))
		}
		interestingDecNumbersBigDec = append(interestingDecNumbersBigDec, d)
		interestingDecNumbersDec = append(interestingDecNumbersDec, d.Dec())
	}
}

func (s *decimalTestSuite) TestNewBigDecFromDecMulDec() {
	type testcase struct {
		s1, s2 oasismath.Dec
	}
	tests := []testcase{}
	for _, d1 := range interestingDecNumbersDec {
		for _, d2 := range interestingDecNumbersDec {
			tests = append(tests, testcase{d1, d2})
		}
	}
	s.Require().True(len(tests) > 20, "no tests to run")
	for _, tc := range tests {
		s.Run(fmt.Sprintf("d1=%v, d2=%v", tc.s1, tc.s2), func() {
			s1D := oasismath.BigDecFromDec(tc.s1)
			s2D := oasismath.BigDecFromDec(tc.s2)
			expected := s1D.MulMut(s2D)
			actual := oasismath.NewBigDecFromDecMulDec(tc.s1, tc.s2)
			s.Require().True(expected.Equal(actual), "expected %v, got %v", expected, actual)
		})
	}
}

func (s *decimalTestSuite) TestQuoRoundUpNextIntMut() {
	type testcase struct {
		s1, s2 oasismath.BigDec
	}
	tests := []testcase{}
	for _, d1 := range interestingDecNumbersBigDec {
		for _, d2 := range interestingDecNumbersBigDec {
			tests = append(tests, testcase{d1, d2})
		}
	}
	s.Require().True(len(tests) > 20, "no tests to run")
	for _, tc := range tests {
		s.Run(fmt.Sprintf("d1=%v, d2=%v", tc.s1, tc.s2), func() {
			expected := tc.s1.QuoRoundUp(tc.s2).CeilMut()
			actual := tc.s1.QuoRoundUpNextIntMut(tc.s2)
			s.Require().True(expected.Equal(actual), "expected %v, got %v", expected, actual)
		})
	}
}

func (s *decimalTestSuite) TestDecString() {
	tests := []struct {
		d    oasismath.BigDec
		want string
	}{
		{oasismath.NewBigDec(0), "0.000000000000000000000000000000000000"},
		{oasismath.NewBigDec(1), "1.000000000000000000000000000000000000"},
		{oasismath.NewBigDec(10), "10.000000000000000000000000000000000000"},
		{oasismath.NewBigDec(12340), "12340.000000000000000000000000000000000000"},
		{oasismath.NewBigDecWithPrec(12340, 4), "1.234000000000000000000000000000000000"},
		{oasismath.NewBigDecWithPrec(12340, 5), "0.123400000000000000000000000000000000"},
		{oasismath.NewBigDecWithPrec(12340, 8), "0.000123400000000000000000000000000000"},
		{oasismath.NewBigDecWithPrec(1009009009009009009, 17), "10.090090090090090090000000000000000000"},
		{oasismath.MustNewBigDecFromStr("10.090090090090090090090090090090090090"), "10.090090090090090090090090090090090090"},
	}
	for tcIndex, tc := range tests {
		s.Require().Equal(tc.want, tc.d.String(), "bad String(), index: %v", tcIndex)
	}
}

func (s *decimalTestSuite) TestDecFloat64() {
	tests := []struct {
		d    oasismath.BigDec
		want float64
	}{
		{oasismath.NewBigDec(0), 0.000000000000000000},
		{oasismath.NewBigDec(1), 1.000000000000000000},
		{oasismath.NewBigDec(10), 10.000000000000000000},
		{oasismath.NewBigDec(12340), 12340.000000000000000000},
		{oasismath.NewBigDecWithPrec(12340, 4), 1.234000000000000000},
		{oasismath.NewBigDecWithPrec(12340, 5), 0.123400000000000000},
		{oasismath.NewBigDecWithPrec(12340, 8), 0.000123400000000000},
		{oasismath.NewBigDecWithPrec(1009009009009009009, 17), 10.090090090090090090},
	}
	for tcIndex, tc := range tests {
		value, err := tc.d.Float64()
		s.Require().Nil(err, "error getting Float64(), index: %v", tcIndex)
		s.Require().Equal(tc.want, value, "bad Float64(), index: %v", tcIndex)
		s.Require().Equal(tc.want, tc.d.MustFloat64(), "bad MustFloat64(), index: %v", tcIndex)
	}
}

func (s *decimalTestSuite) TestSdkDec() {
	tests := []struct {
		d        oasismath.BigDec
		want     oasismath.Dec
		expPanic bool
	}{
		{oasismath.NewBigDec(0), oasismath.MustNewDecFromStr("0.000000000000000000"), false},
		{oasismath.NewBigDec(1), oasismath.MustNewDecFromStr("1.000000000000000000"), false},
		{oasismath.NewBigDec(10), oasismath.MustNewDecFromStr("10.000000000000000000"), false},
		{oasismath.NewBigDec(12340), oasismath.MustNewDecFromStr("12340.000000000000000000"), false},
		{oasismath.NewBigDecWithPrec(12340, 4), oasismath.MustNewDecFromStr("1.234000000000000000"), false},
		{oasismath.NewBigDecWithPrec(12340, 5), oasismath.MustNewDecFromStr("0.123400000000000000"), false},
		{oasismath.NewBigDecWithPrec(12340, 8), oasismath.MustNewDecFromStr("0.000123400000000000"), false},
		{oasismath.NewBigDecWithPrec(1009009009009009009, 17), oasismath.MustNewDecFromStr("10.090090090090090090"), false},
	}
	for tcIndex, tc := range tests {
		if tc.expPanic {
			s.Require().Panics(func() { tc.d.Dec() })
		} else {
			value := tc.d.Dec()
			s.Require().Equal(tc.want, value, "bad SdkDec(), index: %v", tcIndex)
		}
	}
}

func (s *decimalTestSuite) TestSdkDecRoundUp() {
	tests := []struct {
		d        oasismath.BigDec
		want     oasismath.Dec
		expPanic bool
	}{
		{oasismath.NewBigDec(0), oasismath.MustNewDecFromStr("0.000000000000000000"), false},
		{oasismath.NewBigDec(1), oasismath.MustNewDecFromStr("1.000000000000000000"), false},
		{oasismath.NewBigDec(10), oasismath.MustNewDecFromStr("10.000000000000000000"), false},
		{oasismath.NewBigDec(12340), oasismath.MustNewDecFromStr("12340.000000000000000000"), false},
		{oasismath.NewBigDecWithPrec(12340, 4), oasismath.MustNewDecFromStr("1.234000000000000000"), false},
		{oasismath.NewBigDecWithPrec(12340, 5), oasismath.MustNewDecFromStr("0.123400000000000000"), false},
		{oasismath.NewBigDecWithPrec(12340, 8), oasismath.MustNewDecFromStr("0.000123400000000000"), false},
		{oasismath.NewBigDecWithPrec(1009009009009009009, 17), oasismath.MustNewDecFromStr("10.090090090090090090"), false},
		{oasismath.NewBigDecWithPrec(1009009009009009009, 19), oasismath.MustNewDecFromStr("0.100900900900900901"), false},
	}
	for tcIndex, tc := range tests {
		if tc.expPanic {
			s.Require().Panics(func() { tc.d.DecRoundUp() })
		} else {
			value := tc.d.DecRoundUp()
			s.Require().Equal(tc.want, value, "bad SdkDec(), index: %v", tcIndex)
		}
	}
}

func (s *decimalTestSuite) TestBigDecFromSdkDec() {
	tests := []struct {
		d        oasismath.Dec
		want     oasismath.BigDec
		expPanic bool
	}{
		{oasismath.MustNewDecFromStr("0.000000000000000000"), oasismath.NewBigDec(0), false},
		{oasismath.MustNewDecFromStr("1.000000000000000000"), oasismath.NewBigDec(1), false},
		{oasismath.MustNewDecFromStr("10.000000000000000000"), oasismath.NewBigDec(10), false},
		{oasismath.MustNewDecFromStr("12340.000000000000000000"), oasismath.NewBigDec(12340), false},
		{oasismath.MustNewDecFromStr("1.234000000000000000"), oasismath.NewBigDecWithPrec(12340, 4), false},
		{oasismath.MustNewDecFromStr("0.123400000000000000"), oasismath.NewBigDecWithPrec(12340, 5), false},
		{oasismath.MustNewDecFromStr("0.000123400000000000"), oasismath.NewBigDecWithPrec(12340, 8), false},
		{oasismath.MustNewDecFromStr("10.090090090090090090"), oasismath.NewBigDecWithPrec(1009009009009009009, 17), false},
	}
	for tcIndex, tc := range tests {
		if tc.expPanic {
			s.Require().Panics(func() { oasismath.BigDecFromDec(tc.d) })
		} else {
			value := oasismath.BigDecFromDec(tc.d)
			s.Require().Equal(tc.want, value, "bad oasismath.BigDecFromDec(), index: %v", tcIndex)
		}
	}
}

func (s *decimalTestSuite) TestBigDecFromSdkInt() {
	tests := []struct {
		i        oasismath.Int
		want     oasismath.BigDec
		expPanic bool
	}{
		{oasismath.ZeroInt(), oasismath.NewBigDec(0), false},
		{oasismath.OneInt(), oasismath.NewBigDec(1), false},
		{oasismath.NewInt(10), oasismath.NewBigDec(10), false},
		{oasismath.NewInt(10090090090090090), oasismath.NewBigDecWithPrec(10090090090090090, 0), false},
	}
	for tcIndex, tc := range tests {
		if tc.expPanic {
			s.Require().Panics(func() { oasismath.BigDecFromSDKInt(tc.i) })
		} else {
			value := oasismath.BigDecFromSDKInt(tc.i)
			s.Require().Equal(tc.want, value, "bad oasismath.BigDecFromDec(), index: %v", tcIndex)
		}
	}
}

func (s *decimalTestSuite) TestBigDecFromSdkDecSlice() {
	tests := []struct {
		d        []oasismath.Dec
		want     []oasismath.BigDec
		expPanic bool
	}{
		{[]oasismath.Dec{oasismath.MustNewDecFromStr("0.000000000000000000")}, []oasismath.BigDec{oasismath.NewBigDec(0)}, false},
		{[]oasismath.Dec{oasismath.MustNewDecFromStr("0.000000000000000000"), oasismath.MustNewDecFromStr("1.000000000000000000")}, []oasismath.BigDec{oasismath.NewBigDec(0), oasismath.NewBigDec(1)}, false},
		{[]oasismath.Dec{oasismath.MustNewDecFromStr("1.000000000000000000"), oasismath.MustNewDecFromStr("0.000000000000000000"), oasismath.MustNewDecFromStr("0.000123400000000000")}, []oasismath.BigDec{oasismath.NewBigDec(1), oasismath.NewBigDec(0), oasismath.NewBigDecWithPrec(12340, 8)}, false},
		{[]oasismath.Dec{oasismath.MustNewDecFromStr("10.000000000000000000")}, []oasismath.BigDec{oasismath.NewBigDec(10)}, false},
		{[]oasismath.Dec{oasismath.MustNewDecFromStr("12340.000000000000000000")}, []oasismath.BigDec{oasismath.NewBigDec(12340)}, false},
		{[]oasismath.Dec{oasismath.MustNewDecFromStr("1.234000000000000000"), oasismath.MustNewDecFromStr("12340.000000000000000000")}, []oasismath.BigDec{oasismath.NewBigDecWithPrec(12340, 4), oasismath.NewBigDec(12340)}, false},
		{[]oasismath.Dec{oasismath.MustNewDecFromStr("0.123400000000000000"), oasismath.MustNewDecFromStr("12340.000000000000000000")}, []oasismath.BigDec{oasismath.NewBigDecWithPrec(12340, 5), oasismath.NewBigDec(12340)}, false},
		{[]oasismath.Dec{oasismath.MustNewDecFromStr("0.000123400000000000"), oasismath.MustNewDecFromStr("10.090090090090090090")}, []oasismath.BigDec{oasismath.NewBigDecWithPrec(12340, 8), oasismath.NewBigDecWithPrec(1009009009009009009, 17)}, false},
		{[]oasismath.Dec{oasismath.MustNewDecFromStr("10.090090090090090090"), oasismath.MustNewDecFromStr("10.090090090090090090")}, []oasismath.BigDec{oasismath.NewBigDecWithPrec(1009009009009009009, 17), oasismath.NewBigDecWithPrec(1009009009009009009, 17)}, false},
	}
	for tcIndex, tc := range tests {
		if tc.expPanic {
			s.Require().Panics(func() { oasismath.BigDecFromDecSlice(tc.d) })
		} else {
			value := oasismath.BigDecFromDecSlice(tc.d)
			s.Require().Equal(tc.want, value, "bad oasismath.BigDecFromDec(), index: %v", tcIndex)
		}
	}
}

func (s *decimalTestSuite) TestEqualities() {
	tests := []struct {
		d1, d2     oasismath.BigDec
		gt, lt, eq bool
	}{
		{oasismath.NewBigDec(0), oasismath.NewBigDec(0), false, false, true},
		{oasismath.NewBigDecWithPrec(0, 2), oasismath.NewBigDecWithPrec(0, 4), false, false, true},
		{oasismath.NewBigDecWithPrec(100, 0), oasismath.NewBigDecWithPrec(100, 0), false, false, true},
		{oasismath.NewBigDecWithPrec(-100, 0), oasismath.NewBigDecWithPrec(-100, 0), false, false, true},
		{oasismath.NewBigDecWithPrec(-1, 1), oasismath.NewBigDecWithPrec(-1, 1), false, false, true},
		{oasismath.NewBigDecWithPrec(3333, 3), oasismath.NewBigDecWithPrec(3333, 3), false, false, true},

		{oasismath.NewBigDecWithPrec(0, 0), oasismath.NewBigDecWithPrec(3333, 3), false, true, false},
		{oasismath.NewBigDecWithPrec(0, 0), oasismath.NewBigDecWithPrec(100, 0), false, true, false},
		{oasismath.NewBigDecWithPrec(-1, 0), oasismath.NewBigDecWithPrec(3333, 3), false, true, false},
		{oasismath.NewBigDecWithPrec(-1, 0), oasismath.NewBigDecWithPrec(100, 0), false, true, false},
		{oasismath.NewBigDecWithPrec(1111, 3), oasismath.NewBigDecWithPrec(100, 0), false, true, false},
		{oasismath.NewBigDecWithPrec(1111, 3), oasismath.NewBigDecWithPrec(3333, 3), false, true, false},
		{oasismath.NewBigDecWithPrec(-3333, 3), oasismath.NewBigDecWithPrec(-1111, 3), false, true, false},

		{oasismath.NewBigDecWithPrec(3333, 3), oasismath.NewBigDecWithPrec(0, 0), true, false, false},
		{oasismath.NewBigDecWithPrec(100, 0), oasismath.NewBigDecWithPrec(0, 0), true, false, false},
		{oasismath.NewBigDecWithPrec(3333, 3), oasismath.NewBigDecWithPrec(-1, 0), true, false, false},
		{oasismath.NewBigDecWithPrec(100, 0), oasismath.NewBigDecWithPrec(-1, 0), true, false, false},
		{oasismath.NewBigDecWithPrec(100, 0), oasismath.NewBigDecWithPrec(1111, 3), true, false, false},
		{oasismath.NewBigDecWithPrec(3333, 3), oasismath.NewBigDecWithPrec(1111, 3), true, false, false},
		{oasismath.NewBigDecWithPrec(-1111, 3), oasismath.NewBigDecWithPrec(-3333, 3), true, false, false},
	}

	for tcIndex, tc := range tests {
		s.Require().Equal(tc.gt, tc.d1.GT(tc.d2), "GT result is incorrect, tc %d", tcIndex)
		s.Require().Equal(tc.lt, tc.d1.LT(tc.d2), "LT result is incorrect, tc %d", tcIndex)
		s.Require().Equal(tc.eq, tc.d1.Equal(tc.d2), "equality result is incorrect, tc %d", tcIndex)
	}
}

func (s *decimalTestSuite) TestDecsEqual() {
	tests := []struct {
		d1s, d2s []oasismath.BigDec
		eq       bool
	}{
		{[]oasismath.BigDec{oasismath.NewBigDec(0)}, []oasismath.BigDec{oasismath.NewBigDec(0)}, true},
		{[]oasismath.BigDec{oasismath.NewBigDec(0)}, []oasismath.BigDec{oasismath.NewBigDec(1)}, false},
		{[]oasismath.BigDec{oasismath.NewBigDec(0)}, []oasismath.BigDec{}, false},
		{[]oasismath.BigDec{oasismath.NewBigDec(0), oasismath.NewBigDec(1)}, []oasismath.BigDec{oasismath.NewBigDec(0), oasismath.NewBigDec(1)}, true},
		{[]oasismath.BigDec{oasismath.NewBigDec(1), oasismath.NewBigDec(0)}, []oasismath.BigDec{oasismath.NewBigDec(1), oasismath.NewBigDec(0)}, true},
		{[]oasismath.BigDec{oasismath.NewBigDec(1), oasismath.NewBigDec(0)}, []oasismath.BigDec{oasismath.NewBigDec(0), oasismath.NewBigDec(1)}, false},
		{[]oasismath.BigDec{oasismath.NewBigDec(1), oasismath.NewBigDec(0)}, []oasismath.BigDec{oasismath.NewBigDec(1)}, false},
		{[]oasismath.BigDec{oasismath.NewBigDec(1), oasismath.NewBigDec(2)}, []oasismath.BigDec{oasismath.NewBigDec(2), oasismath.NewBigDec(4)}, false},
		{[]oasismath.BigDec{oasismath.NewBigDec(3), oasismath.NewBigDec(18)}, []oasismath.BigDec{oasismath.NewBigDec(1), oasismath.NewBigDec(6)}, false},
	}

	for tcIndex, tc := range tests {
		s.Require().Equal(tc.eq, oasismath.DecsEqual(tc.d1s, tc.d2s), "equality of decional arrays is incorrect, tc %d", tcIndex)
		s.Require().Equal(tc.eq, oasismath.DecsEqual(tc.d2s, tc.d1s), "equality of decional arrays is incorrect (converse), tc %d", tcIndex)
	}
}

func (s *decimalTestSuite) TestArithmetic() {
	tests := []struct {
		d1, d2                                oasismath.BigDec
		expMul, expMulTruncate, expMulRoundUp oasismath.BigDec
		expQuo, expQuoRoundUp, expQuoTruncate oasismath.BigDec
		expAdd, expSub                        oasismath.BigDec
	}{
		//  d1         d2         MUL    MulTruncate   MulRoundUp    QUO    QUORoundUp QUOTrunctate  ADD         SUB
		{oasismath.NewBigDec(0), oasismath.NewBigDec(0), oasismath.NewBigDec(0), oasismath.NewBigDec(0), oasismath.NewBigDec(0), oasismath.NewBigDec(0), oasismath.NewBigDec(0), oasismath.NewBigDec(0), oasismath.NewBigDec(0), oasismath.NewBigDec(0)},
		{oasismath.NewBigDec(1), oasismath.NewBigDec(0), oasismath.NewBigDec(0), oasismath.NewBigDec(0), oasismath.NewBigDec(0), oasismath.NewBigDec(0), oasismath.NewBigDec(0), oasismath.NewBigDec(0), oasismath.NewBigDec(1), oasismath.NewBigDec(1)},
		{oasismath.NewBigDec(0), oasismath.NewBigDec(1), oasismath.NewBigDec(0), oasismath.NewBigDec(0), oasismath.NewBigDec(0), oasismath.NewBigDec(0), oasismath.NewBigDec(0), oasismath.NewBigDec(0), oasismath.NewBigDec(1), oasismath.NewBigDec(-1)},
		{oasismath.NewBigDec(0), oasismath.NewBigDec(-1), oasismath.NewBigDec(0), oasismath.NewBigDec(0), oasismath.NewBigDec(0), oasismath.NewBigDec(0), oasismath.NewBigDec(0), oasismath.NewBigDec(0), oasismath.NewBigDec(-1), oasismath.NewBigDec(1)},
		{oasismath.NewBigDec(-1), oasismath.NewBigDec(0), oasismath.NewBigDec(0), oasismath.NewBigDec(0), oasismath.NewBigDec(0), oasismath.NewBigDec(0), oasismath.NewBigDec(0), oasismath.NewBigDec(0), oasismath.NewBigDec(-1), oasismath.NewBigDec(-1)},

		{oasismath.NewBigDec(1), oasismath.NewBigDec(1), oasismath.NewBigDec(1), oasismath.NewBigDec(1), oasismath.NewBigDec(1), oasismath.NewBigDec(1), oasismath.NewBigDec(1), oasismath.NewBigDec(1), oasismath.NewBigDec(2), oasismath.NewBigDec(0)},
		{oasismath.NewBigDec(-1), oasismath.NewBigDec(-1), oasismath.NewBigDec(1), oasismath.NewBigDec(1), oasismath.NewBigDec(1), oasismath.NewBigDec(1), oasismath.NewBigDec(1), oasismath.NewBigDec(1), oasismath.NewBigDec(-2), oasismath.NewBigDec(0)},
		{oasismath.NewBigDec(1), oasismath.NewBigDec(-1), oasismath.NewBigDec(-1), oasismath.NewBigDec(-1), oasismath.NewBigDec(-1), oasismath.NewBigDec(-1), oasismath.NewBigDec(-1), oasismath.NewBigDec(-1), oasismath.NewBigDec(0), oasismath.NewBigDec(2)},
		{oasismath.NewBigDec(-1), oasismath.NewBigDec(1), oasismath.NewBigDec(-1), oasismath.NewBigDec(-1), oasismath.NewBigDec(-1), oasismath.NewBigDec(-1), oasismath.NewBigDec(-1), oasismath.NewBigDec(-1), oasismath.NewBigDec(0), oasismath.NewBigDec(-2)},

		{
			oasismath.NewBigDec(3), oasismath.NewBigDec(7), oasismath.NewBigDec(21), oasismath.NewBigDec(21), oasismath.NewBigDec(21),
			oasismath.MustNewBigDecFromStr("0.428571428571428571428571428571428571"), oasismath.MustNewBigDecFromStr("0.428571428571428571428571428571428572"), oasismath.MustNewBigDecFromStr("0.428571428571428571428571428571428571"),
			oasismath.NewBigDec(10), oasismath.NewBigDec(-4),
		},
		{
			oasismath.NewBigDec(2), oasismath.NewBigDec(4), oasismath.NewBigDec(8), oasismath.NewBigDec(8), oasismath.NewBigDec(8), oasismath.NewBigDecWithPrec(5, 1), oasismath.NewBigDecWithPrec(5, 1), oasismath.NewBigDecWithPrec(5, 1),
			oasismath.NewBigDec(6), oasismath.NewBigDec(-2),
		},

		{oasismath.NewBigDec(100), oasismath.NewBigDec(100), oasismath.NewBigDec(10000), oasismath.NewBigDec(10000), oasismath.NewBigDec(10000), oasismath.NewBigDec(1), oasismath.NewBigDec(1), oasismath.NewBigDec(1), oasismath.NewBigDec(200), oasismath.NewBigDec(0)},

		{
			oasismath.NewBigDecWithPrec(15, 1), oasismath.NewBigDecWithPrec(15, 1), oasismath.NewBigDecWithPrec(225, 2), oasismath.NewBigDecWithPrec(225, 2), oasismath.NewBigDecWithPrec(225, 2),
			oasismath.NewBigDec(1), oasismath.NewBigDec(1), oasismath.NewBigDec(1), oasismath.NewBigDec(3), oasismath.NewBigDec(0),
		},
		{
			oasismath.NewBigDecWithPrec(3333, 4), oasismath.NewBigDecWithPrec(333, 4), oasismath.NewBigDecWithPrec(1109889, 8), oasismath.NewBigDecWithPrec(1109889, 8), oasismath.NewBigDecWithPrec(1109889, 8),
			oasismath.MustNewBigDecFromStr("10.009009009009009009009009009009009009"), oasismath.MustNewBigDecFromStr("10.009009009009009009009009009009009010"), oasismath.MustNewBigDecFromStr("10.009009009009009009009009009009009009"),
			oasismath.NewBigDecWithPrec(3666, 4), oasismath.NewBigDecWithPrec(3, 1),
		},
	}

	for tcIndex, tc := range tests {
		tc := tc
		resAdd := tc.d1.Add(tc.d2)
		resSub := tc.d1.Sub(tc.d2)
		resMul := tc.d1.Mul(tc.d2)
		resMulTruncate := tc.d1.MulTruncate(tc.d2)
		resMulRoundUp := tc.d1.MulRoundUp(tc.d2)
		s.Require().True(tc.expAdd.Equal(resAdd), "exp %v, res %v, tc %d", tc.expAdd, resAdd, tcIndex)
		s.Require().True(tc.expSub.Equal(resSub), "exp %v, res %v, tc %d", tc.expSub, resSub, tcIndex)
		s.Require().True(tc.expMul.Equal(resMul), "exp %v, res %v, tc %d", tc.expMul, resMul, tcIndex)
		s.Require().True(tc.expMulTruncate.Equal(resMulTruncate), "exp %v, res %v, tc %d", tc.expMulTruncate, resMulTruncate, tcIndex)
		s.Require().True(tc.expMulRoundUp.Equal(resMulRoundUp), "exp %v, res %v, tc %d", tc.expMulRoundUp, resMulRoundUp, tcIndex)

		if tc.d2.IsZero() { // panic for divide by zero
			s.Require().Panics(func() { tc.d1.Quo(tc.d2) })
		} else {
			resQuo := tc.d1.Quo(tc.d2)
			s.Require().True(tc.expQuo.Equal(resQuo), "exp %v, res %v, tc %d", tc.expQuo.String(), resQuo.String(), tcIndex)

			resQuoRoundUp := tc.d1.QuoRoundUp(tc.d2)
			s.Require().True(tc.expQuoRoundUp.Equal(resQuoRoundUp), "exp %v, res %v, tc %d",
				tc.expQuoRoundUp.String(), resQuoRoundUp.String(), tcIndex)

			resQuoRoundUpDec := tc.d1.QuoByDecRoundUp(tc.d2.Dec())
			expResQuoRoundUpDec := tc.d1.QuoRoundUp(oasismath.BigDecFromDec(tc.d2.Dec()))
			s.Require().True(expResQuoRoundUpDec.Equal(resQuoRoundUpDec), "exp %v, res %v, tc %d",
				expResQuoRoundUpDec.String(), resQuoRoundUpDec.String(), tcIndex)

			resQuoTruncate := tc.d1.QuoTruncate(tc.d2)
			s.Require().True(tc.expQuoTruncate.Equal(resQuoTruncate), "exp %v, res %v, tc %d",
				tc.expQuoTruncate.String(), resQuoTruncate.String(), tcIndex)
		}
	}
}

func (s *decimalTestSuite) TestMulRoundUp_RoundingAtPrecisionEnd() {
	var (
		a                = oasismath.MustNewBigDecFromStr("0.000000000000000000000000000000000009")
		b                = oasismath.MustNewBigDecFromStr("0.000000000000000000000000000000000009")
		expectedRoundUp  = oasismath.MustNewBigDecFromStr("0.000000000000000000000000000000000001")
		expectedTruncate = oasismath.MustNewBigDecFromStr("0.000000000000000000000000000000000000")
	)

	actualRoundUp := a.MulRoundUp(b)
	s.Require().Equal(expectedRoundUp.String(), actualRoundUp.String(), "exp %v, res %v", expectedRoundUp, actualRoundUp)

	actualTruncate := a.MulTruncate(b)
	s.Require().Equal(expectedTruncate.String(), actualTruncate.String(), "exp %v, res %v", expectedTruncate, actualTruncate)
}

func (s *decimalTestSuite) TestBankerRoundChop() {
	tests := []struct {
		d1  oasismath.BigDec
		exp int64
	}{
		{s.MustNewDecFromStr("0.25"), 0},
		{s.MustNewDecFromStr("0"), 0},
		{s.MustNewDecFromStr("1"), 1},
		{s.MustNewDecFromStr("0.75"), 1},
		{s.MustNewDecFromStr("0.5"), 0},
		{s.MustNewDecFromStr("7.5"), 8},
		{s.MustNewDecFromStr("1.5"), 2},
		{s.MustNewDecFromStr("2.5"), 2},
		{s.MustNewDecFromStr("0.545"), 1}, // 0.545-> 1 even though 5 is first decimal and 1 not even
		{s.MustNewDecFromStr("1.545"), 2},
	}

	for tcIndex, tc := range tests {
		resNeg := tc.d1.Neg().RoundInt64()
		s.Require().Equal(-1*tc.exp, resNeg, "negative tc %d", tcIndex)

		resPos := tc.d1.RoundInt64()
		s.Require().Equal(tc.exp, resPos, "positive tc %d", tcIndex)
	}
}

func (s *decimalTestSuite) TestTruncate() {
	tests := []struct {
		d1  oasismath.BigDec
		exp int64
	}{
		{s.MustNewDecFromStr("0"), 0},
		{s.MustNewDecFromStr("0.25"), 0},
		{s.MustNewDecFromStr("0.75"), 0},
		{s.MustNewDecFromStr("1"), 1},
		{s.MustNewDecFromStr("1.5"), 1},
		{s.MustNewDecFromStr("7.5"), 7},
		{s.MustNewDecFromStr("7.6"), 7},
		{s.MustNewDecFromStr("7.4"), 7},
		{s.MustNewDecFromStr("100.1"), 100},
		{s.MustNewDecFromStr("1000.1"), 1000},
	}

	for tcIndex, tc := range tests {
		resNeg := tc.d1.Neg().TruncateInt64()
		s.Require().Equal(-1*tc.exp, resNeg, "negative tc %d", tcIndex)

		resPos := tc.d1.TruncateInt64()
		s.Require().Equal(tc.exp, resPos, "positive tc %d", tcIndex)
	}
}

func (s *decimalTestSuite) TestStringOverflow() {
	// two random 64 bit primes
	dec1, err := oasismath.NewBigDecFromStr("51643150036226787134389711697696177267")
	s.Require().NoError(err)
	dec2, err := oasismath.NewBigDecFromStr("-31798496660535729618459429845579852627")
	s.Require().NoError(err)
	dec3 := dec1.Add(dec2)
	s.Require().Equal(
		"19844653375691057515930281852116324640.000000000000000000000000000000000000",
		dec3.String(),
	)
}

func (s *decimalTestSuite) TestDecMulInt() {
	tests := []struct {
		sdkDec oasismath.BigDec
		sdkInt oasismath.BigInt
		want   oasismath.BigDec
	}{
		{oasismath.NewBigDec(10), oasismath.NewBigInt(2), oasismath.NewBigDec(20)},
		{oasismath.NewBigDec(1000000), oasismath.NewBigInt(100), oasismath.NewBigDec(100000000)},
		{oasismath.NewBigDecWithPrec(1, 1), oasismath.NewBigInt(10), oasismath.NewBigDec(1)},
		{oasismath.NewBigDecWithPrec(1, 5), oasismath.NewBigInt(20), oasismath.NewBigDecWithPrec(2, 4)},
	}
	for i, tc := range tests {
		got := tc.sdkDec.MulInt(tc.sdkInt)
		s.Require().Equal(tc.want, got, "Incorrect result on test case %d", i)
	}
}

func (s *decimalTestSuite) TestDecCeil() {
	testCases := []struct {
		input    oasismath.BigDec
		expected oasismath.BigDec
	}{
		{oasismath.MustNewBigDecFromStr("0.001"), oasismath.NewBigDec(1)},   // 0.001 => 1.0
		{oasismath.MustNewBigDecFromStr("-0.001"), oasismath.ZeroBigDec()},  // -0.001 => 0.0
		{oasismath.ZeroBigDec(), oasismath.ZeroBigDec()},                    // 0.0 => 0.0
		{oasismath.MustNewBigDecFromStr("0.9"), oasismath.NewBigDec(1)},     // 0.9 => 1.0
		{oasismath.MustNewBigDecFromStr("4.001"), oasismath.NewBigDec(5)},   // 4.001 => 5.0
		{oasismath.MustNewBigDecFromStr("-4.001"), oasismath.NewBigDec(-4)}, // -4.001 => -4.0
		{oasismath.MustNewBigDecFromStr("4.7"), oasismath.NewBigDec(5)},     // 4.7 => 5.0
		{oasismath.MustNewBigDecFromStr("-4.7"), oasismath.NewBigDec(-4)},   // -4.7 => -4.0
	}

	for i, tc := range testCases {
		tc_input_copy := tc.input.Clone()
		res := tc.input.Ceil()
		s.Require().Equal(tc.input, tc_input_copy, "unexpected mutation of input in test case %d, input: %v", i, tc.input)
		s.Require().True(tc.expected.Equal(res), "unexpected result for test case %d, input: %v, got %v, expected %v:", i, tc.input, res, tc.expected)
	}
}

func (s *decimalTestSuite) TestDecEncoding() {
	testCases := []struct {
		input   oasismath.BigDec
		rawBz   string
		jsonStr string
		yamlStr string
	}{
		{
			oasismath.NewBigDec(0), "30",
			"\"0.000000000000000000000000000000000000\"",
			"\"0.000000000000000000000000000000000000\"\n",
		},
		{
			oasismath.NewBigDecWithPrec(4, 2),
			"3430303030303030303030303030303030303030303030303030303030303030303030",
			"\"0.040000000000000000000000000000000000\"",
			"\"0.040000000000000000000000000000000000\"\n",
		},
		{
			oasismath.NewBigDecWithPrec(-4, 2),
			"2D3430303030303030303030303030303030303030303030303030303030303030303030",
			"\"-0.040000000000000000000000000000000000\"",
			"\"-0.040000000000000000000000000000000000\"\n",
		},
		{
			oasismath.MustNewBigDecFromStr("1.414213562373095048801688724209698079"),
			"31343134323133353632333733303935303438383031363838373234323039363938303739",
			"\"1.414213562373095048801688724209698079\"",
			"\"1.414213562373095048801688724209698079\"\n",
		},
		{
			oasismath.MustNewBigDecFromStr("-1.414213562373095048801688724209698079"),
			"2D31343134323133353632333733303935303438383031363838373234323039363938303739",
			"\"-1.414213562373095048801688724209698079\"",
			"\"-1.414213562373095048801688724209698079\"\n",
		},
	}

	for _, tc := range testCases {
		bz, err := tc.input.Marshal()
		s.Require().NoError(err)
		s.Require().Equal(tc.rawBz, fmt.Sprintf("%X", bz))

		var other oasismath.BigDec
		s.Require().NoError((&other).Unmarshal(bz))
		s.Require().True(tc.input.Equal(other))

		bz, err = json.Marshal(tc.input)
		s.Require().NoError(err)
		s.Require().Equal(tc.jsonStr, string(bz))
		s.Require().NoError(json.Unmarshal(bz, &other))
		s.Require().True(tc.input.Equal(other))

		bz, err = yaml.Marshal(tc.input)
		s.Require().NoError(err)
		s.Require().Equal(tc.yamlStr, string(bz))
	}
}

// Showcase that different orders of operations causes different results.
func (s *decimalTestSuite) TestOperationOrders() {
	n1 := oasismath.NewBigDec(10)
	n2 := oasismath.NewBigDec(1000000010)
	s.Require().Equal(n1.Mul(n2).Quo(n2), oasismath.NewBigDec(10))
	s.Require().NotEqual(n1.Mul(n2).Quo(n2), n1.Quo(n2).Mul(n2))
}

func BenchmarkMarshalTo(b *testing.B) {
	b.ReportAllocs()
	bis := []struct {
		in   oasismath.BigDec
		want []byte
	}{
		{
			oasismath.NewBigDec(1e8), []byte{
				0x31, 0x30, 0x30, 0x30, 0x30, 0x30, 0x30, 0x30, 0x30,
				0x30, 0x30, 0x30, 0x30, 0x30, 0x30, 0x30, 0x30, 0x30,
				0x30, 0x30, 0x30, 0x30, 0x30, 0x30, 0x30, 0x30, 0x30,
			},
		},
		{oasismath.NewBigDec(0), []byte{0x30}},
	}
	data := make([]byte, 100)

	b.ReportAllocs()
	b.ResetTimer()

	for i := 0; i < b.N; i++ {
		for _, bi := range bis {
			if n, err := bi.in.MarshalTo(data); err != nil {
				b.Fatal(err)
			} else {
				if !bytes.Equal(data[:n], bi.want) {
					b.Fatalf("Mismatch\nGot:  % x\nWant: % x\n", data[:n], bi.want)
				}
			}
		}
	}
}

func (s *decimalTestSuite) TestLog2() {
	var expectedErrTolerance = oasismath.MustNewBigDecFromStr("0.000000000000000000000000000000000100")

	tests := map[string]struct {
		initialValue oasismath.BigDec
		expected     oasismath.BigDec

		expectedPanic bool
	}{
		"log_2{-1}; invalid; panic": {
			initialValue:  oasismath.OneBigDec().Neg(),
			expectedPanic: true,
		},
		"log_2{0}; invalid; panic": {
			initialValue:  oasismath.ZeroBigDec(),
			expectedPanic: true,
		},
		"log_2{0.001} = -9.965784284662087043610958288468170528": {
			initialValue: oasismath.MustNewBigDecFromStr("0.001"),
			// From: https://www.wolframalpha.com/input?i=log+base+2+of+0.999912345+with+33+digits
			expected: oasismath.MustNewBigDecFromStr("-9.965784284662087043610958288468170528"),
		},
		"log_2{0.56171821941421412902170941} = -0.832081497183140708984033250637831402": {
			initialValue: oasismath.MustNewBigDecFromStr("0.56171821941421412902170941"),
			// From: https://www.wolframalpha.com/input?i=log+base+2+of+0.56171821941421412902170941+with+36+digits
			expected: oasismath.MustNewBigDecFromStr("-0.832081497183140708984033250637831402"),
		},
		"log_2{0.999912345} = -0.000126464976533858080645902722235833": {
			initialValue: oasismath.MustNewBigDecFromStr("0.999912345"),
			// From: https://www.wolframalpha.com/input?i=log+base+2+of+0.999912345+with+37+digits
			expected: oasismath.MustNewBigDecFromStr("-0.000126464976533858080645902722235833"),
		},
		"log_2{1} = 0": {
			initialValue: oasismath.NewBigDec(1),
			expected:     oasismath.NewBigDec(0),
		},
		"log_2{2} = 1": {
			initialValue: oasismath.NewBigDec(2),
			expected:     oasismath.NewBigDec(1),
		},
		"log_2{7} = 2.807354922057604107441969317231830809": {
			initialValue: oasismath.NewBigDec(7),
			// From: https://www.wolframalpha.com/input?i=log+base+2+of+7+37+digits
			expected: oasismath.MustNewBigDecFromStr("2.807354922057604107441969317231830809"),
		},
		"log_2{512} = 9": {
			initialValue: oasismath.NewBigDec(512),
			expected:     oasismath.NewBigDec(9),
		},
		"log_2{580} = 9.179909090014934468590092754117374938": {
			initialValue: oasismath.NewBigDec(580),
			// From: https://www.wolframalpha.com/input?i=log+base+2+of+600+37+digits
			expected: oasismath.MustNewBigDecFromStr("9.179909090014934468590092754117374938"),
		},
		"log_2{1024} = 10": {
			initialValue: oasismath.NewBigDec(1024),
			expected:     oasismath.NewBigDec(10),
		},
		"log_2{1024.987654321} = 10.001390817654141324352719749259888355": {
			initialValue: oasismath.NewBigDecWithPrec(1024987654321, 9),
			// From: https://www.wolframalpha.com/input?i=log+base+2+of+1024.987654321+38+digits
			expected: oasismath.MustNewBigDecFromStr("10.001390817654141324352719749259888355"),
		},
		"log_2{912648174127941279170121098210.92821920190204131121} = 99.525973560175362367047484597337715868": {
			initialValue: oasismath.MustNewBigDecFromStr("912648174127941279170121098210.92821920190204131121"),
			// From: https://www.wolframalpha.com/input?i=log+base+2+of+912648174127941279170121098210.92821920190204131121+38+digits
			expected: oasismath.MustNewBigDecFromStr("99.525973560175362367047484597337715868"),
		},
		"log_2{Max Spot Price} = 128": {
			initialValue: oasismath.BigDecFromDec(oasismath.MaxSpotPrice), // 2^128 - 1
			// From: https://www.wolframalpha.com/input?i=log+base+2+of+%28%282%5E128%29+-+1%29+38+digits
			expected: oasismath.MustNewBigDecFromStr("128"),
		},
		// The value tested below is: gammtypes.MaxSpotPrice * 0.99 = (2^128 - 1) * 0.99
		"log_2{336879543251729078828740861357450529340.45} = 127.98550043030488492336620207564264562": {
			initialValue: oasismath.MustNewBigDecFromStr("336879543251729078828740861357450529340.45"),
			// From: https://www.wolframalpha.com/input?i=log+base+2+of+%28%28%282%5E128%29+-+1%29*0.99%29++38+digits
			expected: oasismath.MustNewBigDecFromStr("127.98550043030488492336620207564264562"),
		},
	}

	for name, tc := range tests {
		s.Run(name, func() {
			oasismath.ConditionalPanic(s.T(), tc.expectedPanic, func() {
				// Create a copy to test that the original was not modified.
				// That is, that LogbBase2() is non-mutative.
				initialCopy := tc.initialValue.Clone()

				res := tc.initialValue.LogBase2()
				require.True(oasismath.DecApproxEq(s.T(), tc.expected, res, expectedErrTolerance))
				require.Equal(s.T(), initialCopy, tc.initialValue)
			})
		})
	}
}

func (s *decimalTestSuite) TestLn() {
	var expectedErrTolerance = oasismath.MustNewBigDecFromStr("0.000000000000000000000000000000000100")

	tests := map[string]struct {
		initialValue oasismath.BigDec
		expected     oasismath.BigDec

		expectedPanic bool
	}{
		"log_e{-1}; invalid; panic": {
			initialValue:  oasismath.OneBigDec().Neg(),
			expectedPanic: true,
		},
		"log_e{0}; invalid; panic": {
			initialValue:  oasismath.ZeroBigDec(),
			expectedPanic: true,
		},
		"log_e{0.001} = -6.90775527898213705205397436405309262": {
			initialValue: oasismath.MustNewBigDecFromStr("0.001"),
			// From: https://www.wolframalpha.com/input?i=log0.001+to+36+digits+with+36+decimals
			expected: oasismath.MustNewBigDecFromStr("-6.90775527898213705205397436405309262"),
		},
		"log_e{0.56171821941421412902170941} = -0.576754943768592057376050794884207180": {
			initialValue: oasismath.MustNewBigDecFromStr("0.56171821941421412902170941"),
			// From: https://www.wolframalpha.com/input?i=log0.56171821941421412902170941+to+36+digits
			expected: oasismath.MustNewBigDecFromStr("-0.576754943768592057376050794884207180"),
		},
		"log_e{0.999912345} = -0.000087658841924023373535614212850888": {
			initialValue: oasismath.MustNewBigDecFromStr("0.999912345"),
			// From: https://www.wolframalpha.com/input?i=log0.999912345+to+32+digits
			expected: oasismath.MustNewBigDecFromStr("-0.000087658841924023373535614212850888"),
		},
		"log_e{1} = 0": {
			initialValue: oasismath.NewBigDec(1),
			expected:     oasismath.NewBigDec(0),
		},
		"log_e{e} = 1": {
			initialValue: oasismath.MustNewBigDecFromStr("2.718281828459045235360287471352662498"),
			// From: https://www.wolframalpha.com/input?i=e+with+36+decimals
			expected: oasismath.NewBigDec(1),
		},
		"log_e{7} = 1.945910149055313305105352743443179730": {
			initialValue: oasismath.NewBigDec(7),
			// From: https://www.wolframalpha.com/input?i=log7+up+to+36+decimals
			expected: oasismath.MustNewBigDecFromStr("1.945910149055313305105352743443179730"),
		},
		"log_e{512} = 6.238324625039507784755089093123589113": {
			initialValue: oasismath.NewBigDec(512),
			// From: https://www.wolframalpha.com/input?i=log512+up+to+36+decimals
			expected: oasismath.MustNewBigDecFromStr("6.238324625039507784755089093123589113"),
		},
		"log_e{580} = 6.36302810354046502061849560850445238": {
			initialValue: oasismath.NewBigDec(580),
			// From: https://www.wolframalpha.com/input?i=log580+up+to+36+decimals
			expected: oasismath.MustNewBigDecFromStr("6.36302810354046502061849560850445238"),
		},
		"log_e{1024.987654321} = 6.93243584693509415029056534690631614": {
			initialValue: oasismath.NewBigDecWithPrec(1024987654321, 9),
			// From: https://www.wolframalpha.com/input?i=log1024.987654321+to+36+digits
			expected: oasismath.MustNewBigDecFromStr("6.93243584693509415029056534690631614"),
		},
		"log_e{912648174127941279170121098210.92821920190204131121} = 68.986147965719214790400745338243805015": {
			initialValue: oasismath.MustNewBigDecFromStr("912648174127941279170121098210.92821920190204131121"),
			// From: https://www.wolframalpha.com/input?i=log912648174127941279170121098210.92821920190204131121+to+38+digits
			expected: oasismath.MustNewBigDecFromStr("68.986147965719214790400745338243805015"),
		},
	}

	for name, tc := range tests {
		s.Run(name, func() {
			oasismath.ConditionalPanic(s.T(), tc.expectedPanic, func() {
				// Create a copy to test that the original was not modified.
				// That is, that Ln() is non-mutative.
				initialCopy := tc.initialValue.Clone()

				res := tc.initialValue.Ln()
				require.True(oasismath.DecApproxEq(s.T(), tc.expected, res, expectedErrTolerance))
				require.Equal(s.T(), initialCopy, tc.initialValue)
			})
		})
	}
}

func (s *decimalTestSuite) TestTickLog() {
	tests := map[string]struct {
		initialValue oasismath.BigDec
		expected     oasismath.BigDec

		expectedErrTolerance oasismath.BigDec
		expectedPanic        bool
	}{
		"log_1.0001{-1}; invalid; panic": {
			initialValue:  oasismath.OneBigDec().Neg(),
			expectedPanic: true,
		},
		"log_1.0001{0}; invalid; panic": {
			initialValue:  oasismath.ZeroBigDec(),
			expectedPanic: true,
		},
		"log_1.0001{0.001} = -69081.006609899112313305835611219486392199": {
			initialValue: oasismath.MustNewBigDecFromStr("0.001"),
			// From: https://www.wolframalpha.com/input?i=log_1.0001%280.001%29+to+41+digits
			expectedErrTolerance: oasismath.MustNewBigDecFromStr("0.000000000000000000000000000143031879"),
			expected:             oasismath.MustNewBigDecFromStr("-69081.006609899112313305835611219486392199"),
		},
		"log_1.0001{0.999912345} = -0.876632247930741919880461740717176538": {
			initialValue: oasismath.MustNewBigDecFromStr("0.999912345"),
			// From: https://www.wolframalpha.com/input?i=log_1.0001%280.999912345%29+to+36+digits
			expectedErrTolerance: oasismath.MustNewBigDecFromStr("0.000000000000000000000000000000138702"),
			expected:             oasismath.MustNewBigDecFromStr("-0.876632247930741919880461740717176538"),
		},
		"log_1.0001{1} = 0": {
			initialValue: oasismath.NewBigDec(1),

			expectedErrTolerance: oasismath.ZeroBigDec(),
			expected:             oasismath.NewBigDec(0),
		},
		"log_1.0001{1.0001} = 1": {
			initialValue: oasismath.MustNewBigDecFromStr("1.0001"),

			expectedErrTolerance: oasismath.MustNewBigDecFromStr("0.000000000000000000000000000000152500"),
			expected:             oasismath.OneBigDec(),
		},
		"log_1.0001{512} = 62386.365360724158196763710649998441051753": {
			initialValue: oasismath.NewBigDec(512),
			// From: https://www.wolframalpha.com/input?i=log_1.0001%28512%29+to+41+digits
			expectedErrTolerance: oasismath.MustNewBigDecFromStr("0.000000000000000000000000000129292137"),
			expected:             oasismath.MustNewBigDecFromStr("62386.365360724158196763710649998441051753"),
		},
		"log_1.0001{1024.987654321} = 69327.824629506998657531621822514042777198": {
			initialValue: oasismath.NewBigDecWithPrec(1024987654321, 9),
			// From: https://www.wolframalpha.com/input?i=log_1.0001%281024.987654321%29+to+41+digits
			expectedErrTolerance: oasismath.MustNewBigDecFromStr("0.000000000000000000000000000143836264"),
			expected:             oasismath.MustNewBigDecFromStr("69327.824629506998657531621822514042777198"),
		},
		"log_1.0001{912648174127941279170121098210.92821920190204131121} = 689895.972156319183538389792485913311778672": {
			initialValue: oasismath.MustNewBigDecFromStr("912648174127941279170121098210.92821920190204131121"),
			// From: https://www.wolframalpha.com/input?i=log_1.0001%28912648174127941279170121098210.92821920190204131121%29+to+42+digits
			expectedErrTolerance: oasismath.MustNewBigDecFromStr("0.000000000000000000000000001429936067"),
			expected:             oasismath.MustNewBigDecFromStr("689895.972156319183538389792485913311778672"),
		},
	}

	for name, tc := range tests {
		s.Run(name, func() {
			oasismath.ConditionalPanic(s.T(), tc.expectedPanic, func() {
				// Create a copy to test that the original was not modified.
				// That is, that Ln() is non-mutative.
				initialCopy := tc.initialValue.Clone()

				res := tc.initialValue.TickLog()
				fmt.Println(name, res.Sub(tc.expected).Abs())
				require.True(oasismath.DecApproxEq(s.T(), tc.expected, res, tc.expectedErrTolerance))
				require.Equal(s.T(), initialCopy, tc.initialValue)
			})
		})
	}
}

func (s *decimalTestSuite) TestCustomBaseLog() {
	tests := map[string]struct {
		initialValue oasismath.BigDec
		base         oasismath.BigDec

		expected             oasismath.BigDec
		expectedErrTolerance oasismath.BigDec

		expectedPanic bool
	}{
		"log_2{-1}: normal base, invalid argument - panics": {
			initialValue:  oasismath.NewBigDec(-1),
			base:          oasismath.NewBigDec(2),
			expectedPanic: true,
		},
		"log_2{0}: normal base, invalid argument - panics": {
			initialValue:  oasismath.NewBigDec(0),
			base:          oasismath.NewBigDec(2),
			expectedPanic: true,
		},
		"log_(-1)(2): invalid base, normal argument - panics": {
			initialValue:  oasismath.NewBigDec(2),
			base:          oasismath.NewBigDec(-1),
			expectedPanic: true,
		},
		"log_1(2): base cannot equal to 1 - panics": {
			initialValue:  oasismath.NewBigDec(2),
			base:          oasismath.NewBigDec(1),
			expectedPanic: true,
		},
		"log_30(100) = 1.353984985057691049642502891262784015": {
			initialValue: oasismath.NewBigDec(100),
			base:         oasismath.NewBigDec(30),
			// From: https://www.wolframalpha.com/input?i=log_30%28100%29+to+37+digits
			expectedErrTolerance: oasismath.ZeroBigDec(),
			expected:             oasismath.MustNewBigDecFromStr("1.353984985057691049642502891262784015"),
		},
		"log_0.2(0.99) = 0.006244624769837438271878639001855450": {
			initialValue: oasismath.MustNewBigDecFromStr("0.99"),
			base:         oasismath.MustNewBigDecFromStr("0.2"),
			// From: https://www.wolframalpha.com/input?i=log_0.2%280.99%29+to+34+digits
			expectedErrTolerance: oasismath.MustNewBigDecFromStr("0.000000000000000000000000000000000013"),
			expected:             oasismath.MustNewBigDecFromStr("0.006244624769837438271878639001855450"),
		},

		"log_0.0001(500000) = -1.424742501084004701196565276318876743": {
			initialValue: oasismath.NewBigDec(500000),
			base:         oasismath.NewBigDecWithPrec(1, 4),
			// From: https://www.wolframalpha.com/input?i=log_0.0001%28500000%29+to+37+digits
			expectedErrTolerance: oasismath.MustNewBigDecFromStr("0.000000000000000000000000000000000003"),
			expected:             oasismath.MustNewBigDecFromStr("-1.424742501084004701196565276318876743"),
		},

		"log_500000(0.0001) = -0.701881216598197542030218906945601429": {
			initialValue: oasismath.NewBigDecWithPrec(1, 4),
			base:         oasismath.NewBigDec(500000),
			// From: https://www.wolframalpha.com/input?i=log_500000%280.0001%29+to+36+digits
			expectedErrTolerance: oasismath.MustNewBigDecFromStr("0.000000000000000000000000000000000001"),
			expected:             oasismath.MustNewBigDecFromStr("-0.701881216598197542030218906945601429"),
		},

		"log_10000(5000000) = 1.674742501084004701196565276318876743": {
			initialValue: oasismath.NewBigDec(5000000),
			base:         oasismath.NewBigDec(10000),
			// From: https://www.wolframalpha.com/input?i=log_10000%285000000%29+to+37+digits
			expectedErrTolerance: oasismath.MustNewBigDecFromStr("0.000000000000000000000000000000000002"),
			expected:             oasismath.MustNewBigDecFromStr("1.674742501084004701196565276318876743"),
		},
		"log_0.123456789(1) = 0": {
			initialValue: oasismath.OneBigDec(),
			base:         oasismath.MustNewBigDecFromStr("0.123456789"),

			expectedErrTolerance: oasismath.ZeroBigDec(),
			expected:             oasismath.ZeroBigDec(),
		},
		"log_1111(1111) = 1": {
			initialValue: oasismath.NewBigDec(1111),
			base:         oasismath.NewBigDec(1111),

			expectedErrTolerance: oasismath.ZeroBigDec(),
			expected:             oasismath.OneBigDec(),
		},

		"log_1.123{1024.987654321} = 59.760484327223888489694630378785099461": {
			initialValue: oasismath.NewBigDecWithPrec(1024987654321, 9),
			base:         oasismath.NewBigDecWithPrec(1123, 3),
			// From: https://www.wolframalpha.com/input?i=log_1.123%281024.987654321%29+to+38+digits
			expectedErrTolerance: oasismath.MustNewBigDecFromStr("0.000000000000000000000000000000007686"),
			expected:             oasismath.MustNewBigDecFromStr("59.760484327223888489694630378785099461"),
		},

		"log_1.123{912648174127941279170121098210.92821920190204131121} = 594.689327867863079177915648832621538986": {
			initialValue: oasismath.MustNewBigDecFromStr("912648174127941279170121098210.92821920190204131121"),
			base:         oasismath.NewBigDecWithPrec(1123, 3),
			// From: https://www.wolframalpha.com/input?i=log_1.123%28912648174127941279170121098210.92821920190204131121%29+to+39+digits
			expectedErrTolerance: oasismath.MustNewBigDecFromStr("0.000000000000000000000000000000077705"),
			expected:             oasismath.MustNewBigDecFromStr("594.689327867863079177915648832621538986"),
		},
	}
	for name, tc := range tests {
		s.Run(name, func() {
			oasismath.ConditionalPanic(s.T(), tc.expectedPanic, func() {
				// Create a copy to test that the original was not modified.
				// That is, that Ln() is non-mutative.
				initialCopy := tc.initialValue.Clone()
				res := tc.initialValue.CustomBaseLog(tc.base)
				require.True(oasismath.DecApproxEq(s.T(), tc.expected, res, tc.expectedErrTolerance))
				require.Equal(s.T(), initialCopy, tc.initialValue)
			})
		})
	}
}

func (s *decimalTestSuite) TestPowerInteger() {
	var expectedErrTolerance = oasismath.MustNewBigDecFromStr("0.000000000000000000000000000000100000")

	tests := map[string]struct {
		base           oasismath.BigDec
		exponent       uint64
		expectedResult oasismath.BigDec

		expectedToleranceOverwrite oasismath.BigDec
	}{
		"0^2": {
			base:     oasismath.ZeroBigDec(),
			exponent: 2,

			expectedResult: oasismath.ZeroBigDec(),
		},
		"1^2": {
			base:     oasismath.OneBigDec(),
			exponent: 2,

			expectedResult: oasismath.OneBigDec(),
		},
		"4^4": {
			base:     oasismath.MustNewBigDecFromStr("4"),
			exponent: 4,

			expectedResult: oasismath.MustNewBigDecFromStr("256"),
		},
		"5^3": {
			base:     oasismath.MustNewBigDecFromStr("5"),
			exponent: 4,

			expectedResult: oasismath.MustNewBigDecFromStr("625"),
		},
		"e^10": {
			base:     oasismath.EulersNumber,
			exponent: 10,

			// https://www.wolframalpha.com/input?i=e%5E10+41+digits
			expectedResult: oasismath.MustNewBigDecFromStr("22026.465794806716516957900645284244366354"),
		},
		"geom twap overflow: 2^log_2{max spot price + 1}": {
			base: oasismath.TwoBigDec,
			// add 1 for simplicity of calculation to isolate overflow.
			exponent: uint64(oasismath.BigDecFromDec(oasismath.MaxSpotPrice).Add(oasismath.OneBigDec()).LogBase2().TruncateInt().Uint64()),

			// https://www.wolframalpha.com/input?i=2%5E%28floor%28+log+base+2+%282%5E128%29%29%29+++39+digits
			expectedResult: oasismath.MustNewBigDecFromStr("340282366920938463463374607431768211456"),
		},
		"geom twap overflow: 2^log_2{max spot price}": {
			base:     oasismath.TwoBigDec,
			exponent: uint64(oasismath.BigDecFromDec(oasismath.MaxSpotPrice).LogBase2().TruncateInt().Uint64()),

			// https://www.wolframalpha.com/input?i=2%5E%28floor%28+log+base+2+%282%5E128+-+1%29%29%29+++39+digits
			expectedResult: oasismath.MustNewBigDecFromStr("170141183460469231731687303715884105728"),
		},
		"geom twap overflow: 2^log_2{max spot price / 2 - 2017}": { // 2017 is prime.
			base:     oasismath.TwoBigDec,
			exponent: uint64(oasismath.BigDecFromDec(oasismath.MaxSpotPrice.Quo(oasismath.NewDec(2)).Sub(oasismath.NewDec(2017))).LogBase2().TruncateInt().Uint64()),

			// https://www.wolframalpha.com/input?i=e%5E10+41+digits
			expectedResult: oasismath.MustNewBigDecFromStr("85070591730234615865843651857942052864"),
		},

		// oasismath.Dec test vectors copied from osmosis-labs/cosmos-sdk:

		"1.0 ^ (10) => 1.0": {
			base:     oasismath.OneBigDec(),
			exponent: 10,

			expectedResult: oasismath.OneBigDec(),
		},
		"0.5 ^ 2 => 0.25": {
			base:     oasismath.NewBigDecWithPrec(5, 1),
			exponent: 2,

			expectedResult: oasismath.NewBigDecWithPrec(25, 2),
		},
		"0.2 ^ 2 => 0.04": {
			base:     oasismath.NewBigDecWithPrec(2, 1),
			exponent: 2,

			expectedResult: oasismath.NewBigDecWithPrec(4, 2),
		},
		"3 ^ 3 => 27": {
			base:     oasismath.NewBigDec(3),
			exponent: 3,

			expectedResult: oasismath.NewBigDec(27),
		},
		"-3 ^ 4 = 81": {
			base:     oasismath.NewBigDec(-3),
			exponent: 4,

			expectedResult: oasismath.NewBigDec(81),
		},
		"-3 ^ 50 = 717897987691852588770249": {
			base:     oasismath.NewBigDec(-3),
			exponent: 50,

			expectedResult: oasismath.MustNewBigDecFromStr("717897987691852588770249"),
		},
		"-3 ^ 51 = -2153693963075557766310747": {
			base:     oasismath.NewBigDec(-3),
			exponent: 51,

			expectedResult: oasismath.MustNewBigDecFromStr("-2153693963075557766310747"),
		},
		"1.414213562373095049 ^ 2 = 2": {
			base:     oasismath.NewBigDecWithPrec(1414213562373095049, 18),
			exponent: 2,

			expectedResult:             oasismath.NewBigDec(2),
			expectedToleranceOverwrite: oasismath.MustNewBigDecFromStr("0.0000000000000000006"),
		},
	}

	for name, tc := range tests {
		tc := tc
		s.Run(name, func() {

			tolerance := expectedErrTolerance
			if !tc.expectedToleranceOverwrite.IsNil() {
				tolerance = tc.expectedToleranceOverwrite
			}

			// Main system under test
			actualResult := tc.base.PowerInteger(tc.exponent)
			require.True(oasismath.DecApproxEq(s.T(), tc.expectedResult, actualResult, tolerance))

			// Secondary system under test.
			// To reduce boilerplate from the same test cases when exponent is a
			// positive integer, we also test Power().
			// Negative exponent and base are not supported for Power()
			if tc.exponent >= 0 && !tc.base.IsNegative() {
				actualResult2 := tc.base.PowerInteger(tc.exponent)
				require.True(oasismath.DecApproxEq(s.T(), tc.expectedResult, actualResult2, tolerance))
			}
		})
	}
}

func (s *decimalTestSuite) TestClone() {
	tests := map[string]struct {
		startValue oasismath.BigDec
	}{
		"1.1": {
			startValue: oasismath.MustNewBigDecFromStr("1.1"),
		},
		"-3": {
			startValue: oasismath.MustNewBigDecFromStr("-3"),
		},
		"0": {
			startValue: oasismath.MustNewBigDecFromStr("-3"),
		},
	}

	for name, tc := range tests {
		tc := tc
		s.Run(name, func() {

			copy := tc.startValue.Clone()

			s.Require().Equal(tc.startValue, copy)

			copy.MulMut(oasismath.NewBigDec(2))
			// copy and startValue do not share internals.
			s.Require().NotEqual(tc.startValue, copy)
		})
	}
}

// TestMul_Mutation tests that MulMut mutates the receiver
// while Mut is not.
func (s *decimalTestSuite) TestMul_Mutation() {

	mulBy := oasismath.MustNewBigDecFromStr("2")

	tests := map[string]struct {
		startValue        oasismath.BigDec
		expectedMulResult oasismath.BigDec
	}{
		"1.1": {
			startValue:        oasismath.MustNewBigDecFromStr("1.1"),
			expectedMulResult: oasismath.MustNewBigDecFromStr("2.2"),
		},
		"-3": {
			startValue:        oasismath.MustNewBigDecFromStr("-3"),
			expectedMulResult: oasismath.MustNewBigDecFromStr("-6"),
		},
		"0": {
			startValue:        oasismath.ZeroBigDec(),
			expectedMulResult: oasismath.ZeroBigDec(),
		},
	}

	for name, tc := range tests {
		tc := tc
		s.Run(name, func() {
			startMut := tc.startValue.Clone()
			startNonMut := tc.startValue.Clone()

			resultMut := startMut.MulMut(mulBy)
			resultNonMut := startNonMut.Mul(mulBy)

			s.assertMutResult(tc.expectedMulResult, tc.startValue, resultMut, resultNonMut, startMut, startNonMut)
		})
	}
}

// TestPowerInteger_Mutation tests that PowerIntegerMut mutates the receiver
// while PowerInteger is not.
func (s *decimalTestSuite) TestPowerInteger_Mutation() {

	exponent := uint64(2)

	tests := map[string]struct {
		startValue     oasismath.BigDec
		expectedResult oasismath.BigDec
	}{
		"1": {
			startValue:     oasismath.OneBigDec(),
			expectedResult: oasismath.OneBigDec(),
		},
		"-3": {
			startValue:     oasismath.MustNewBigDecFromStr("-3"),
			expectedResult: oasismath.MustNewBigDecFromStr("9"),
		},
		"0": {
			startValue:     oasismath.ZeroBigDec(),
			expectedResult: oasismath.ZeroBigDec(),
		},
		"4": {
			startValue:     oasismath.MustNewBigDecFromStr("4.5"),
			expectedResult: oasismath.MustNewBigDecFromStr("20.25"),
		},
	}

	for name, tc := range tests {
		s.Run(name, func() {
			startMut := tc.startValue.Clone()
			startNonMut := tc.startValue.Clone()

			resultMut := startMut.PowerIntegerMut(exponent)
			resultNonMut := startNonMut.PowerInteger(exponent)

			s.assertMutResult(tc.expectedResult, tc.startValue, resultMut, resultNonMut, startMut, startNonMut)
		})
	}
}

func (s *decimalTestSuite) TestDec_WithPrecision() {
	tests := []struct {
		d         oasismath.BigDec
		want      oasismath.Dec
		precision uint64
		expPanic  bool
	}{
		// test cases for basic SDKDec() conversion
		{oasismath.NewBigDec(0), oasismath.MustNewDecFromStr("0.000000000000000000"), oasismath.DecPrecision, false},
		{oasismath.NewBigDec(1), oasismath.MustNewDecFromStr("1.000000000000000000"), oasismath.DecPrecision, false},
		{oasismath.NewBigDec(10), oasismath.MustNewDecFromStr("10.000000000000000000"), oasismath.DecPrecision, false},
		{oasismath.NewBigDec(12340), oasismath.MustNewDecFromStr("12340.000000000000000000"), oasismath.DecPrecision, false},
		{oasismath.NewBigDecWithPrec(12340, 4), oasismath.MustNewDecFromStr("1.234000000000000000"), oasismath.DecPrecision, false},
		{oasismath.NewBigDecWithPrec(12340, 5), oasismath.MustNewDecFromStr("0.123400000000000000"), oasismath.DecPrecision, false},
		{oasismath.NewBigDecWithPrec(12340, 8), oasismath.MustNewDecFromStr("0.000123400000000000"), oasismath.DecPrecision, false},
		{oasismath.NewBigDecWithPrec(1009009009009009009, 17), oasismath.MustNewDecFromStr("10.090090090090090090"), oasismath.DecPrecision, false},
		// test cases with custom precision:
		{oasismath.NewBigDec(0), oasismath.MustNewDecFromStr("0.000000000000"), 12, false},
		{oasismath.NewBigDec(1), oasismath.MustNewDecFromStr("1.000000000000"), 12, false},
		// specified precision is the same as the initial precision: 12.3453123123 -> 12.3453123123
		{oasismath.NewBigDecWithPrec(123453123123, 10), oasismath.MustNewDecFromStr("12.3453123123"), 10, false},
		// cut precision to 5 decimals: 3212.4623423462346 - 3212.46234
		{oasismath.NewBigDecWithPrec(32124623423462346, 13), oasismath.MustNewDecFromStr("3212.46234"), 5, false},
		// no decimal point: 18012004 -> 18012004
		{oasismath.NewBigDecWithPrec(18012004, 0), oasismath.MustNewDecFromStr("18012004"), 13, false},
		// if we try to convert to oasismath.Dec while specifying bigger precision than sdk.Dec has, panics
		{oasismath.NewBigDecWithPrec(1009009009009009009, 17), oasismath.MustNewDecFromStr("10.090090090090090090"), oasismath.DecPrecision + 2, true},
	}

	for tcIndex, tc := range tests {
		name := "testcase_" + fmt.Sprint(tcIndex)
		s.Run(name, func() {
			oasismath.ConditionalPanic(s.T(), tc.expPanic, func() {
				var got oasismath.Dec
				if tc.precision == oasismath.DecPrecision {
					got = tc.d.Dec()
				} else {
					got = tc.d.DecWithPrecision(tc.precision)
				}
				s.Require().Equal(tc.want, got, "bad Dec conversion, index: %v", tcIndex)
			})
		})
	}
}

func (s *decimalTestSuite) TestChopPrecision_Mutative() {
	tests := []struct {
		startValue        oasismath.BigDec
		expectedMutResult oasismath.BigDec
		precision         uint64
		expPanic          bool
	}{
		{oasismath.NewBigDec(0), oasismath.MustNewBigDecFromStr("0"), 0, false},
		{oasismath.NewBigDec(1), oasismath.MustNewBigDecFromStr("1"), 0, false},
		{oasismath.NewBigDec(10), oasismath.MustNewBigDecFromStr("10"), 2, false},
		// how to read these comments: ab.cde(fgh) -> ab.cdefgh = initial BigDec; (fgh) = decimal places that will be truncated
		// 5.1()
		{oasismath.NewBigDecWithPrec(51, 1), oasismath.MustNewBigDecFromStr("5.1"), 1, false},
		// 1.(0010)
		{oasismath.NewBigDecWithPrec(10010, 4), oasismath.MustNewBigDecFromStr("1"), 0, false},
		// 1009.31254(83952)
		{oasismath.NewBigDecWithPrec(10093125483952, 10), oasismath.MustNewBigDecFromStr("1009.31254"), 5, false},
		// 0.1009312548(3952)
		{oasismath.NewBigDecWithPrec(10093125483952, 14), oasismath.MustNewBigDecFromStr("0.1009312548"), 10, false},
		// Edge case: max precision. Should remain unchanged
		{oasismath.MustNewBigDecFromStr("1.000000000000000000000000000000000001"), oasismath.MustNewBigDecFromStr("1.000000000000000000000000000000000001"), oasismath.BigDecPrecision, false},
		// Precision exceeds max precision - panic
		{oasismath.MustNewBigDecFromStr("1.000000000000000000000000000000000001"), oasismath.MustNewBigDecFromStr("1.000000000000000000000000000000000001"), oasismath.BigDecPrecision + 1, true},
	}
	for id, tc := range tests {
		name := "testcase_" + fmt.Sprint(id)
		s.Run(name, func() {
			oasismath.ConditionalPanic(s.T(), tc.expPanic, func() {
				startMut := tc.startValue.Clone()
				startNonMut := tc.startValue.Clone()

				resultMut := startMut.ChopPrecisionMut(tc.precision)
				resultNonMut := startNonMut.ChopPrecision(tc.precision)

				s.assertMutResult(tc.expectedMutResult, tc.startValue, resultMut, resultNonMut, startMut, startNonMut)
			})
		})
	}
}
func (s *decimalTestSuite) TestQuoRoundUp_MutativeAndNonMutative() {
	tests := []struct {
		d1, d2, expQuoRoundUpMut oasismath.BigDec
	}{
		{oasismath.NewBigDec(0), oasismath.NewBigDec(0), oasismath.NewBigDec(0)},
		{oasismath.NewBigDec(1), oasismath.NewBigDec(0), oasismath.NewBigDec(0)},
		{oasismath.NewBigDec(0), oasismath.NewBigDec(1), oasismath.NewBigDec(0)},
		{oasismath.NewBigDec(0), oasismath.NewBigDec(-1), oasismath.NewBigDec(0)},
		{oasismath.NewBigDec(-1), oasismath.NewBigDec(0), oasismath.NewBigDec(0)},

		{oasismath.NewBigDec(1), oasismath.NewBigDec(1), oasismath.NewBigDec(1)},
		{oasismath.NewBigDec(-1), oasismath.NewBigDec(-1), oasismath.NewBigDec(1)},
		{oasismath.NewBigDec(1), oasismath.NewBigDec(-1), oasismath.NewBigDec(-1)},
		{oasismath.NewBigDec(-1), oasismath.NewBigDec(1), oasismath.NewBigDec(-1)},

		{
			oasismath.NewBigDec(3), oasismath.NewBigDec(7), oasismath.MustNewBigDecFromStr("0.428571428571428571428571428571428572"),
		},
		{
			oasismath.NewBigDec(2), oasismath.NewBigDec(4), oasismath.NewBigDecWithPrec(5, 1),
		},

		{oasismath.NewBigDec(100), oasismath.NewBigDec(100), oasismath.NewBigDec(1)},

		{
			oasismath.NewBigDecWithPrec(15, 1), oasismath.NewBigDecWithPrec(15, 1), oasismath.NewBigDec(1),
		},
		{
			oasismath.NewBigDecWithPrec(3333, 4), oasismath.NewBigDecWithPrec(333, 4), oasismath.MustNewBigDecFromStr("10.009009009009009009009009009009009010"),
		},
	}

	for tcIndex, tc := range tests {
		tc := tc
		name := "testcase_" + fmt.Sprint(tcIndex)
		s.Run(name, func() {
			oasismath.ConditionalPanic(s.T(), tc.d2.IsZero(), func() {
				copy := tc.d1.Clone()

				nonMutResult := copy.QuoRoundUp(tc.d2)

				// Return is as expected
				s.Require().Equal(tc.expQuoRoundUpMut, nonMutResult, "exp %v, res %v, tc %d", tc.expQuoRoundUpMut.String(), tc.d1.String(), tcIndex)

				// Receiver is not mutated
				s.Require().Equal(tc.d1, copy, "exp %v, res %v, tc %d", tc.expQuoRoundUpMut.String(), tc.d1.String(), tcIndex)

				// Receiver is mutated.
				tc.d1.QuoRoundUpMut(tc.d2)

				// Make sure d1 equals to expected
				s.Require().True(tc.expQuoRoundUpMut.Equal(tc.d1), "exp %v, res %v, tc %d", tc.expQuoRoundUpMut.String(), tc.d1.String(), tcIndex)
			})
		})
	}
}

func (s *decimalTestSuite) TestQuoTruncate_MutativeAndNonMutative() {
	tests := []struct {
		d1, d2, expQuoTruncateMut oasismath.BigDec
	}{
		{oasismath.NewBigDec(0), oasismath.NewBigDec(0), oasismath.NewBigDec(0)},
		{oasismath.NewBigDec(1), oasismath.NewBigDec(0), oasismath.NewBigDec(0)},
		{oasismath.NewBigDec(0), oasismath.NewBigDec(1), oasismath.NewBigDec(0)},
		{oasismath.NewBigDec(0), oasismath.NewBigDec(-1), oasismath.NewBigDec(0)},
		{oasismath.NewBigDec(-1), oasismath.NewBigDec(0), oasismath.NewBigDec(0)},

		{oasismath.NewBigDec(1), oasismath.NewBigDec(1), oasismath.NewBigDec(1)},
		{oasismath.NewBigDec(-1), oasismath.NewBigDec(-1), oasismath.NewBigDec(1)},
		{oasismath.NewBigDec(1), oasismath.NewBigDec(-1), oasismath.NewBigDec(-1)},
		{oasismath.NewBigDec(-1), oasismath.NewBigDec(1), oasismath.NewBigDec(-1)},

		{
			oasismath.NewBigDec(3), oasismath.NewBigDec(7), oasismath.MustNewBigDecFromStr("0.428571428571428571428571428571428571"),
		},
		{
			oasismath.NewBigDec(2), oasismath.NewBigDec(4), oasismath.NewBigDecWithPrec(5, 1),
		},

		{oasismath.NewBigDec(100), oasismath.NewBigDec(100), oasismath.NewBigDec(1)},

		{
			oasismath.NewBigDecWithPrec(15, 1), oasismath.NewBigDecWithPrec(15, 1), oasismath.NewBigDec(1),
		},
		{
			oasismath.NewBigDecWithPrec(3333, 4), oasismath.NewBigDecWithPrec(333, 4), oasismath.MustNewBigDecFromStr("10.009009009009009009009009009009009009"),
		},
	}

	for tcIndex, tc := range tests {
		tc := tc

		name := "testcase_" + fmt.Sprint(tcIndex)
		s.Run(name, func() {
			oasismath.ConditionalPanic(s.T(), tc.d2.IsZero(), func() {
				copy := tc.d1.Clone()

				nonMutResult := copy.QuoTruncate(tc.d2)

				// Return is as expected
				s.Require().Equal(tc.expQuoTruncateMut, nonMutResult, "exp %v, res %v, tc %d", tc.expQuoTruncateMut.String(), tc.d1.String(), tcIndex)

				// Receiver is not mutated
				s.Require().Equal(tc.d1, copy, "exp %v, res %v, tc %d", tc.expQuoTruncateMut.String(), tc.d1.String(), tcIndex)

				// Receiver is mutated.
				tc.d1.QuoTruncateMut(tc.d2)

				// Make sure d1 equals to expected
				s.Require().True(tc.expQuoTruncateMut.Equal(tc.d1), "exp %v, res %v, tc %d", tc.expQuoTruncateMut.String(), tc.d1.String(), tcIndex)
			})
		})
	}
}

func (s *decimalTestSuite) TestBigIntMut() {
	r := big.NewInt(30)
	d := oasismath.NewBigDecFromBigInt(r)

	// Compare value of BigInt & BigIntMut
	s.Require().Equal(d.BigInt(), d.BigIntMut())

	// Modify BigIntMut() pointer and ensure i.BigIntMut() & i.BigInt() change
	p1 := d.BigIntMut()
	p1.SetInt64(40)
	s.Require().Equal(big.NewInt(40), d.BigIntMut())
	s.Require().Equal(big.NewInt(40), d.BigInt())

	// Modify big.Int() pointer and ensure i.BigIntMut() & i.BigInt() don't change
	p2 := d.BigInt()
	p2.SetInt64(50)
	s.Require().NotEqual(big.NewInt(50), d.BigIntMut())
	s.Require().NotEqual(big.NewInt(50), d.BigInt())
}
