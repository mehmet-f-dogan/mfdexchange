package ledger

import (
	"context"
	"encoding/json"
	"fmt"
	"math/big"
	"net/http"
	"time"
)

const coingeckoSimplePriceURL = "https://api.coingecko.com/api/v3/simple/price?ids=ethereum,bitcoin&vs_currencies=usd"

type RatesRequest struct {
	Ethereum struct {
		Usd float64 `json:"usd"`
	} `json:"ethereum"`
	Bitcoin struct {
		Usd float64 `json:"usd"`
	} `json:"bitcoin"`
}

var lastChecked time.Time = time.Now()
var lastValues map[string]*big.Float = nil

func init() {
	lastChecked = time.Now()
	lastValues = nil
}

func FetchRates(ctx context.Context) (map[string]*big.Float, error) {
	if lastValues != nil && lastChecked.Add(5*time.Minute).After(time.Now()) {
		return lastValues, nil
	}

	req, err := http.NewRequestWithContext(ctx, http.MethodGet, coingeckoSimplePriceURL, nil)
	if err != nil {
		return nil, err
	}

	client := http.Client{Timeout: 5 * time.Second}
	resp, err := client.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("unexpected status: %s", resp.Status)
	}

	var rates RatesRequest
	if err := json.NewDecoder(resp.Body).Decode(&rates); err != nil {
		return nil, err
	}

	rateTable := map[string]*big.Float{
		"SAT": new(big.Float).Quo(big.NewFloat(rates.Bitcoin.Usd), big.NewFloat(1e8)),
		"WEI": new(big.Float).Quo(big.NewFloat(rates.Ethereum.Usd), big.NewFloat(1e18)),
		"MFD": new(big.Float).Quo(big.NewFloat(rates.Bitcoin.Usd), big.NewFloat(1e8)),
	}

	lastValues = rateTable
	lastChecked = time.Now()

	return rateTable, nil
}

func SwapCurrency(
	ctx context.Context,
	fromAsset, toAsset string,
	amount *big.Int,
	feeRate float64,
) (*big.Int, *big.Int, *big.Float, error) {

	if amount.Sign() <= 0 {
		return nil, nil, nil, fmt.Errorf("amount must be positive")
	}

	rates, err := FetchRates(ctx)
	if err != nil {
		return nil, nil, nil, err
	}

	fromRate, ok := rates[fromAsset]
	if !ok {
		return nil, nil, nil, fmt.Errorf("unknown asset: %s", fromAsset)
	}
	toRate, ok := rates[toAsset]
	if !ok {
		return nil, nil, nil, fmt.Errorf("unknown asset: %s", toAsset)
	}

	amountRat := new(big.Rat).SetInt(amount)
	ff64, _ := fromRate.Float64()
	tf64, _ := toRate.Float64()
	fromRateRat := new(big.Rat).SetFloat64(ff64)
	toRateRat := new(big.Rat).SetFloat64(tf64)

	convertedRat := new(big.Rat).
		Mul(amountRat, fromRateRat)
	convertedRat.Quo(convertedRat, toRateRat)

	convertedInt := new(big.Int)
	convertedRat.Num().Quo(
		convertedRat.Num(),
		convertedRat.Denom(),
	)
	convertedInt.Set(convertedRat.Num())

	if convertedInt.Sign() == 0 {
		return nil, nil, nil, fmt.Errorf("conversion resulted in zero")
	}

	feeRateRat := new(big.Rat).SetFloat64(feeRate)
	feeRat := new(big.Rat).
		Mul(new(big.Rat).SetInt(convertedInt), feeRateRat)

	feeInt := new(big.Int)
	feeRat.Num().Quo(feeRat.Num(), feeRat.Denom())
	feeInt.Set(feeRat.Num())

	transferInt := new(big.Int).
		Sub(convertedInt, feeInt)

	if transferInt.Sign() <= 0 {
		return nil, nil, nil, fmt.Errorf("transfer amount is zero after fee")
	}

	conversionRate := new(big.Float).
		Quo(fromRate, toRate)

	return transferInt, feeInt, conversionRate, nil
}
