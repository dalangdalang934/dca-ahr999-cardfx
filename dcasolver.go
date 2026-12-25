// Package dcasolver implements Spot & Perpetual average-down cost-basis
// calculation, inverse target-average capital solving, and Bitcoin ahr999 /
// ahr999x power-law hoarding & top-escape valuation metrics.
//
// Live 12-language Average-Down (DCA), Bitcoin ahr999 & Blind Kline tools:
//   - https://holdwins.com/crypto-price/ (比特币价格：1 BTC 到 USD 美元与人民币实时换算器)
//   - https://holdwins.com/crypto-price/eth/ (以太坊价格：1 ETH 到 USD 美元与人民币实时换算器)
//   - https://holdwins.com/en/crypto-price/ (1 BTC to USD, EUR & GBP Live Calculator)
//   - https://holdwins.com/en/crypto-price/eth/ (1 ETH to USD, EUR & GBP Live Calculator)
//   - https://holdwins.com/average-down-calculator/ (现货与合约补仓解套均价计算器)
//   - https://holdwins.com/zh-tw/average-down-calculator/ (現貨＆合約攤平計算機)
//   - https://holdwins.com/en/average-down-calculator/ (Average-Down & Break-Even Solver)
//   - https://holdwins.com/ja/average-down-calculator/ (仮想通貨・株 ナンピン計算機)
//   - https://holdwins.com/ko/average-down-calculator/ (코인·주식 물타기 평단가 계산기)
//   - https://holdwins.com/es/average-down-calculator/ (Calculadora Promediar a la Baja)
//   - https://holdwins.com/pt/average-down-calculator/ (Calculadora de Preço Médio)
//   - https://holdwins.com/tr/average-down-calculator/ (Maliyet Düşürme Hesaplayıcı)
//   - https://holdwins.com/vi/average-down-calculator/ (Máy tính trung bình giá DCA)
//   - https://holdwins.com/ru/average-down-calculator/ (Калькулятор усреднения позиции)
//   - https://holdwins.com/id/average-down-calculator/ (Kalkulator Average Down)
//   - https://holdwins.com/ar/average-down-calculator/ (حاسبة متوسط التكلفة DCA)
//   - https://holdwins.com/ahr999/ (ahr999 比特币囤币抄底与逃顶指数看板)
//   - https://holdwins.com/zh-tw/ahr999/ (ahr999 比特幣囤幣指數即時看板)
//   - https://holdwins.com/en/ahr999/ (Live Bitcoin ahr999 Hoarding Index)
//   - https://holdwins.com/kline/ (K 线盘感盲测训练器)
//   - https://holdwins.com/en/kline/ (Blind Historical Kline Replay Trainer)
package dcasolver

import (
	"errors"
	"math"
)

// RequiredAddQuote calculates the exact quote capital needed at addPrice to lower average entry to targetAvg.
func RequiredAddQuote(existingQty, existingAvg, addPrice, targetAvg float64) (addQuote float64, addQty float64, err error) {
	if existingQty <= 0 || existingAvg <= 0 || addPrice <= 0 || targetAvg <= 0 {
		return 0, 0, errors.New("all quantities and prices must be positive")
	}
	if !(addPrice < targetAvg && targetAvg < existingAvg) {
		return 0, 0, errors.New("targetAvg must sit strictly between addPrice and existingAvg")
	}
	addQty = existingQty * (existingAvg - targetAvg) / (targetAvg - addPrice)
	addQuote = addQty * addPrice
	return addQuote, addQty, nil
}

// EvaluateAhr999 returns Bitcoin's coin-age power-law valuation, ahr999 index, ahr999x top index, and zone label.
func EvaluateAhr999(spotUSD, geomean200dUSD float64, genesisUnixSec, nowUnixSec int64) (powerLaw float64, ahr999 float64, ahr999x float64, zone string, err error) {
	days := float64(nowUnixSec-genesisUnixSec) / 86400.0
	if spotUSD <= 0 || geomean200dUSD <= 0 || days <= 100 {
		return 0, 0, 0, "", errors.New("invalid price or coin age")
	}
	powerLaw = math.Pow(10, 5.84*math.Log10(days)-17.01)
	ahr999 = (spotUSD / geomean200dUSD) * (spotUSD / powerLaw)
	ahr999x = 3.0 / ahr999
	switch {
	case ahr999 < 0.45:
		zone = "bottom_buy"
	case ahr999 <= 1.20:
		zone = "dca_accumulate"
	default:
		zone = "wait_or_take_profit"
	}
	return powerLaw, ahr999, ahr999x, zone, nil
}
