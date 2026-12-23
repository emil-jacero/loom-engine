package kernel

import (
	_ "embed"
	"encoding/json"
	"strings"
)

// priceFile is the list of prices that this version of Loom knows, with the
// date on which it was read from its source.
//
//go:embed prices.json
var priceFile []byte

// priceList is the list. It holds what the source says and no sum.
type priceList struct {
	Date      string            `json:"date"`
	Source    string            `json:"source"`
	Currency  string            `json:"currency"`
	PerTokens int64             `json:"per_tokens"`
	Models    map[string]prices `json:"models"`
}

// tokenPrices are what the tokens of a call cost, by their kind.
type tokenPrices struct {
	Input        float64 `json:"input"`
	CacheWrite5m float64 `json:"cache_write_5m"`
	CacheWrite1h float64 `json:"cache_write_1h"`
	CacheRead    float64 `json:"cache_read"`
	Output       float64 `json:"output"`
}

// prices are what a model costs, with the prices that hold in place of them
// for a long prompt and for fast mode, and the factor on all of them for a
// call that stays in the US. The usage of a call says which of them held.
type prices struct {
	tokenPrices
	LongPrompt *struct {
		OverTokens int64 `json:"over_tokens"`
		tokenPrices
	} `json:"long_prompt,omitempty"`
	Fast         *tokenPrices `json:"fast,omitempty"`
	USMultiplier float64      `json:"us_multiplier,omitempty"`
}

// CallPrices are the prices of a model on the day of a call, as its end
// entry holds them. Known is false when the list does not name the model:
// then there is no price, which is not a price of 0.
type CallPrices struct {
	List      string `json:"list"` // the date of the list
	Known     bool   `json:"known"`
	Model     string `json:"model"` // the model that the prices are for
	Currency  string `json:"currency,omitempty"`
	PerTokens int64  `json:"per_tokens,omitempty"`
	*prices
}

var knownPrices = func() priceList {
	var list priceList
	if err := json.Unmarshal(priceFile, &list); err != nil {
		panic("prices.json: " + err.Error()) // the file is part of the program
	}
	return list
}()

// of gives the prices of a model. The list names a model without the date
// that an id may end with, such as claude-haiku-4-5-20251001.
func (l priceList) of(model string) CallPrices {
	for _, name := range []string{model, withoutDate(model)} {
		if p, ok := l.Models[name]; ok {
			return CallPrices{List: l.Date, Known: true, Model: model, Currency: l.Currency, PerTokens: l.PerTokens, prices: &p}
		}
	}
	return CallPrices{List: l.Date, Model: model}
}

// withoutDate takes a last part of eight digits off the id of a model.
func withoutDate(model string) string {
	i := strings.LastIndexByte(model, '-')
	if i < 0 || len(model)-i-1 != len("20251001") || strings.Trim(model[i+1:], "0123456789") != "" {
		return model
	}
	return model[:i]
}
