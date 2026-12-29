package tokens

import (
	"encoding/json"
	"fmt"
	"math"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func TestCost(t *testing.T) {
	const m = 1_000_000
	for name, tc := range map[string]struct {
		r    request
		want float64 // -1: not known
	}{
		"input and output":          {request{model: "claude-opus-5-6", input: m, output: m}, 4 + 20},
		"cache read":                {request{model: "claude-opus-5-6", cacheRead: m}, 0.20},
		"cache write, 5m and 1h":    {request{model: "claude-opus-5-6", cacheWrite: 3 * m, cacheWrite1h: m}, 2*5 + 8},
		"fast mode":                 {request{model: "claude-opus-5-5", input: m, cacheRead: m, output: m, fast: true}, 8 + 0.40 + 40},
		"in the US only":            {request{model: "claude-sonnet-5-6", input: m, output: m, us: true}, 13.2},
		"a short prompt of Haiku":   {request{model: "claude-haiku-5-5", input: 50_000, cacheRead: 50_000, output: 1000}, 0.005 + 0.0005 + 0.0005},
		"a long prompt of Haiku":    {request{model: "claude-haiku-5-5", input: 50_001, cacheRead: 50_000, output: 1000}, 0.0250005 + 0.0025 + 0.0025},
		"with its day of release":   {request{model: "claude-haiku-4-5-20251001", input: m}, 1},
		"a model not known":         {request{model: "claude-opus-9", input: m}, -1},
		"fast mode without a price": {request{model: "claude-opus-4-6", input: m, fast: true}, -1},
	} {
		got, ok := tc.r.cost()
		if ok != (tc.want >= 0) || ok && math.Abs(got-tc.want) > 1e-9 {
			t.Errorf("%s: %v, %v; want %v", name, got, ok, tc.want)
		}
	}
}

func TestCostText(t *testing.T) {
	for want, c := range map[string]Count{
		"$0.00":       {Calls: 1},
		"<$0.01":      {Calls: 1, Cost: 0.0049},
		"$0.01":       {Calls: 1, Cost: 0.005001},
		"$12.35":      {Calls: 1, Cost: 12.346},
		"$999.99":     {Calls: 1, Cost: 999.994},
		"$1,000":      {Calls: 1, Cost: 999.996},
		"$12,345,678": {Calls: 1, Cost: 12345678.4},
		"$1.50+":      {Calls: 3, Cost: 1.5, Unpriced: 2},
		"-":           {Calls: 2, Unpriced: 2},
	} {
		if got := c.CostText(); got != want {
			t.Errorf("%+v: %q, want %q", c, got, want)
		}
	}
}

// Hours saved without costs, by ccam 0.31.0, or with those of other prices
// get them from the conversations that are still there: the same requests
// only. The other hours stay as they are.
func TestUpdateHoursPricesSavedHours(t *testing.T) {
	const model = "claude-opus-5-6"
	for _, known := range []string{"", `,"cost_usd":1,"unpriced_calls":0`} {
		tmp := t.TempDir()
		saved, work := filepath.Join(tmp, "token-hours.json"), filepath.Join(tmp, "work")
		write(t, filepath.Join(work, "-p", "a.jsonl"), 0,
			reply(-3*day, "m0", model, 1e6, 0, 0, 0), reply(-2*day, "m1", model, 2e6, 0, 0, 0), reply(-1*day, "m2", model, 3e6, 0, 0, 0))
		// Longer ago than 30 days, and not deleted yet.
		write(t, filepath.Join(work, "-p", "b.jsonl"), -40*day, reply(-40*day, "m3", model, 4e6, 0, 0, 0))
		old := func(sec int, account string, sent, calls int) string {
			return fmt.Sprintf(`{"at":%q,"account":%q,"sent":%d,"received":0,"cache_read":0,"calls":%d%s}`, ts(sec), account, sent, calls, known)
		}
		prices := ""
		if known != "" {
			prices = fmt.Sprintf(`"prices":{%q:"2026-01-01"},`, place(work))
		}
		data := fmt.Sprintf(`{"read_to":{%q:%q},%s"hours":[%s]}`, place(work), ts(-1000), prices, strings.Join([]string{
			old(-50*day, "work", 9, 1), // its conversation is gone
			old(-40*day, "work", 4e6, 1),
			old(-3*day, "work", 1e6, 1),
			old(-2*day, "work", 2e6+1, 2), // part of it is gone
			old(-1*day, "side", 3e6, 1),   // m2, counted before the accounts' logins changed
		}, ","))
		if err := os.WriteFile(saved, []byte(data), 0o600); err != nil {
			t.Fatal(err)
		}
		want := []string{"-", "$16.00", "$4.00", "-", "-"}
		if known != "" { // all have a cost: only the last 30 days are read again
			want = []string{"$1.00", "$1.00", "$4.00", "$1.00", "$1.00"}
		}
		for range 2 { // the second time from the saved file
			got, err := UpdateHours(saved, these(folder(work, "work")), "", at(0), true)
			if err != nil || len(got) != 5 || sent(got, "work")+sent(got, "side") != 9+4e6+1e6+2e6+1+3e6 {
				t.Fatalf("%v %+v", err, got)
			}
			for i := range want {
				if got[i].CostText() != want[i] {
					t.Errorf("%q, hour %d: %+v, want %s", known, i, got[i], want[i])
				}
			}
		}
	}
}

// A folder that is away when the prices change gets its costs once it is
// back, and so does one whose costs a ccam that keeps none dropped during a
// count.
func TestUpdateHoursPricesLater(t *testing.T) {
	const model = "claude-opus-5-6"
	tmp := t.TempDir()
	saved, work, side := filepath.Join(tmp, "token-hours.json"), filepath.Join(tmp, "work"), filepath.Join(tmp, "side", "projects")
	write(t, filepath.Join(work, "-p", "a.jsonl"), 0, reply(-3*day, "m0", model, 1e6, 0, 0, 0))
	write(t, filepath.Join(side, "-p", "b.jsonl"), 0, reply(-2*day, "m1", model, 2e6, 0, 0, 0))
	folders := these(folder(work, "work"), folder(side, "side"))
	// dropCosts makes the saved file one of ccam 0.31.0.
	dropCosts := func() {
		t.Helper()
		f, err := loadHours(saved)
		if err != nil {
			t.Fatal(err)
		}
		type hour struct {
			At        time.Time `json:"at"`
			Account   string    `json:"account"`
			Sent      int64     `json:"sent"`
			Received  int64     `json:"received"`
			CacheRead int64     `json:"cache_read"`
			Calls     int       `json:"calls"`
		}
		var hours []hour
		for _, h := range f.Hours {
			hours = append(hours, hour{h.At, h.Account, h.Sent, h.Received, h.CacheRead, h.Calls})
		}
		data, _ := json.Marshal(map[string]any{"read_to": f.ReadTo, "hours": hours})
		if err := os.WriteFile(saved, data, 0o600); err != nil {
			t.Fatal(err)
		}
	}
	update := func(sec int, folders func() ([]Folder, error), work, side string) {
		t.Helper()
		got, err := UpdateHours(saved, folders, "", at(sec), true)
		if err != nil || len(got) != 2 || got[0].CostText() != work || got[1].CostText() != side {
			t.Fatalf("%v %+v, want %s and %s", err, got, work, side)
		}
	}
	update(0, folders, "$4.00", "$8.00")

	dropCosts()
	away := filepath.Join(tmp, "away")
	if err := os.Rename(filepath.Dir(side), away); err != nil {
		t.Fatal(err)
	}
	update(60, folders, "$4.00", "-")
	if err := os.Rename(away, filepath.Dir(side)); err != nil {
		t.Fatal(err)
	}
	update(120, folders, "$4.00", "$8.00")

	asked := 0
	update(180, func() ([]Folder, error) {
		if asked++; asked == 2 { // after the count
			dropCosts()
		}
		return folders()
	}, "-", "-")
	update(240, folders, "$4.00", "$8.00")
}
