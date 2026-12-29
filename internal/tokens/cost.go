package tokens

import (
	"fmt"
	"strings"
)

// PricesAsOf is the day priceOf was last compared with
// https://platform.claude.com/docs/en/about-claude/pricing. Change it with
// every change to priceOf: UpdateHours then works the costs of the saved
// hours out again.
const PricesAsOf = "2026-12-29"

// price is what a model's tokens cost at the Claude API's list prices, in
// US dollars per million. A cache write costs 1.25 times the input for the
// 5-minute cache and twice for the 1-hour one.
type price struct {
	input, cacheRead, output float64
	fast                     bool // it has a fast mode, at twice every price
}

// priceOf is the price of model; ok is false when ccam does not know it.
func priceOf(model string) (p price, ok bool) {
	// Models before Claude 4.6 have the day of their release at the end.
	if i := len(model) - len("-20251001"); i > 0 && model[i] == '-' && strings.Trim(model[i+1:], "0123456789") == "" {
		model = model[:i]
	}
	switch model {
	case "claude-fable-5-2", "claude-mythos-5-2":
		return price{8, 0.20, 40, true}, true
	case "claude-fable-5-1", "claude-mythos-5-1":
		return price{10, 0.25, 50, false}, true
	case "claude-fable-5", "claude-mythos-5":
		return price{10, 1, 50, false}, true
	case "claude-opus-5-6", "claude-opus-5-5":
		return price{4, 0.20, 20, true}, true
	case "claude-opus-5":
		return price{5, 0.50, 25, true}, true
	case "claude-opus-4-8", "claude-opus-4-7", "claude-opus-4-6", "claude-opus-4-5":
		return price{5, 0.50, 25, false}, true
	case "claude-opus-4-1", "claude-opus-4":
		return price{15, 1.50, 75, false}, true
	case "claude-sonnet-5-6", "claude-sonnet-5-5":
		return price{2, 0.10, 10, false}, true
	case "claude-sonnet-5":
		return price{2, 0.20, 10, false}, true
	case "claude-sonnet-4-6", "claude-sonnet-4-5", "claude-sonnet-4":
		return price{3, 0.30, 15, false}, true
	case "claude-haiku-5-5":
		return price{0.10, 0.01, 0.50, false}, true
	case "claude-haiku-4-5":
		return price{1, 0.10, 5, false}, true
	}
	return price{}, false
}

// cost is what r costs in US dollars; ok is false when ccam does not know
// its price.
func (r *request) cost() (usd float64, ok bool) {
	p, ok := priceOf(r.model)
	if !ok || r.fast && !p.fast {
		return 0, false
	}
	usd = (float64(r.input)*p.input + float64(r.cacheRead)*p.cacheRead + float64(r.output)*p.output +
		float64(r.cacheWrite-r.cacheWrite1h)*p.input*1.25 + float64(r.cacheWrite1h)*p.input*2) / 1e6
	if r.fast {
		usd *= 2
	}
	if r.us {
		usd *= 1.1
	}
	// Of the models with a price here, only this one costs more for a long
	// prompt.
	if r.model == "claude-haiku-5-5" && r.input+r.cacheRead+r.cacheWrite > 100_000 {
		usd *= 5
	}
	return usd, true
}

// CostText is c's cost: "$12.34", with a + when it leaves out requests whose
// price is not known, and "-" when that is all of them.
func (c Count) CostText() string {
	if c.Unpriced > 0 && c.Unpriced >= c.Calls {
		return "-"
	}
	s := fmt.Sprintf("$%.2f", c.Cost)
	switch {
	case c.Cost > 0 && c.Cost < 0.005:
		s = "<$0.01"
	case c.Cost >= 999.995:
		s = fmt.Sprintf("%.0f", c.Cost)
		for i := len(s) - 3; i > 0; i -= 3 {
			s = s[:i] + "," + s[i:]
		}
		s = "$" + s
	}
	if c.Unpriced > 0 {
		s += "+"
	}
	return s
}
