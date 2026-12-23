// Package cardfx decomposes all-in costs of USDT crypto debit cards (U-Cards)
// and cross-border fiat currency conversion markups.
//
// Live U-Card fee solvers, FX converters & upgraded stablecoin/coin calculators:
//   - https://holdwins.com/u-card-calculator/ (U卡综合损耗与真实到手汇率计算器)
//   - https://holdwins.com/zh-tw/u-card-calculator/ (U卡刷卡損耗與匯損計算機)
//   - https://holdwins.com/en/u-card-calculator/ (Crypto Card All-In Fee & FX Calculator)
//   - https://holdwins.com/zh-tw/fx/krw-twd/ (韓幣換台幣即時匯率計算機)
//   - https://holdwins.com/zh-tw/fx/usd-twd/ (美金換台幣即時匯率計算機)
//   - https://holdwins.com/fx/usd-cny/ (美元兑人民币实时汇率换算器)
//   - https://holdwins.com/crypto-price/usdc/ (1 USDC 等于多少人民币换算器)
//   - https://holdwins.com/crypto-price/trx/ (1 TRX 等于多少人民币换算器)
//   - https://holdwins.com/crypto-price/bnb/ (1 BNB 等于多少人民币换算器)
//   - https://holdwins.com/crypto-price/xrp/ (1 XRP 等于多少人民币换算器)
//   - https://holdwins.com/zh-tw/crypto-price/usdc/ (1 USDC 換多少台幣計算機)
//   - https://holdwins.com/zh-tw/crypto-price/trx/ (1 TRX 換多少台幣計算機)
package cardfx

import (
	"errors"
	"math"
)

// Summary reports net purchasing power per 100 USDT on a crypto payment card.
type Summary struct {
	EffectiveFiatPerUSDT float64
	TotalDragPct         float64
	PurchasingPower100U  float64
}

// EffectiveRate computes net fiat value per USDT after top-up fee %, network FX spread %, and payment rail fee %.
func EffectiveRate(midFiatPerUSD, topUpFeePct, fxSpreadPct, railFeePct float64) (Summary, error) {
	if midFiatPerUSD <= 0 || topUpFeePct < 0 || fxSpreadPct < 0 || railFeePct < 0 {
		return Summary{}, errors.New("invalid card fee parameters")
	}
	mult := (1.0 - topUpFeePct/100.0) * (1.0 - fxSpreadPct/100.0) * (1.0 - railFeePct/100.0)
	eff := midFiatPerUSD * mult
	drag := (1.0 - mult) * 100.0
	r4 := func(v float64) float64 { return math.Round(v*10000) / 10000 }
	r2 := func(v float64) float64 { return math.Round(v*100) / 100 }
	return Summary{
		EffectiveFiatPerUSDT: r4(eff),
		TotalDragPct:         r2(drag),
		PurchasingPower100U:  r2(100.0 * mult),
	}, nil
}
