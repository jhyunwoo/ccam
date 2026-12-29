package cli

import (
	"encoding/json"
	"fmt"
	"path/filepath"
	"strings"
	"text/tabwriter"
	"time"

	"github.com/spf13/cobra"

	"github.com/jhyunwoo/ccam/internal/clean"
	"github.com/jhyunwoo/ccam/internal/config"
	"github.com/jhyunwoo/ccam/internal/profile"
	tokencount "github.com/jhyunwoo/ccam/internal/tokens" // cli has a func named tokens
)

func tokensCmd(e *env) *cobra.Command {
	var hours float64
	var limit int
	var account string
	var asJSON bool
	cmd := &cobra.Command{
		Use:   "tokens",
		Short: "Tokens sent and received per account and prompt, from this computer's conversations",
		Long: "Reads the conversations Claude Code saved in the accounts' folders and counts, for each\n" +
			"account and each prompt, the tokens sent (input, cache read and cache write) and received\n" +
			"(output), the requests and the models. It shows numbers, times, models and the name of the\n" +
			"session's folder, never the text of a prompt or a reply, and saves nothing.\n\n" +
			"The cost is what the tokens cost at the Claude API's list prices (as of " + tokencount.PricesAsOf + "),\n" +
			"in US dollars: an estimate to compare by, not what a subscription is billed. A `+` after\n" +
			"it says that it leaves out requests to a model whose price ccam does not know; it is `-`\n" +
			"when that is all of them.\n\n" +
			"A response that several files repeat (a resumed or forked conversation) counts once.\n" +
			"In a history that a group shares, Claude Code writes into a conversation which account\n" +
			"started it, and keeps writing that account after another one resumes the conversation.\n" +
			"So ccam notes each conversation it moves to another account (ccam next --continue,\n" +
			"auto_switch) and counts the requests after the move for that account. A request counts\n" +
			"for `?` when neither tells its account, as after a move ccam made before it kept notes.\n" +
			"A conversation resumed by hand as another account (ccam <account> --resume <id>) leaves\n" +
			"no trace: its requests still count for the account it started as. So do the requests\n" +
			"after /login inside a session.\n" +
			"Only this computer counts: not claude.ai, and not the same accounts elsewhere.",
		Example: "  ccam tokens\n  ccam tokens --hours 72 --limit 0\n  ccam tokens -a work --json",
		Args:    cobra.NoArgs,
		RunE: func(cmd *cobra.Command, args []string) error {
			if hours <= 0 {
				return fmt.Errorf("--hours takes a number above 0, not %v", hours)
			}
			if limit < 0 {
				return fmt.Errorf("--limit takes 0 or more, not %d", limit)
			}
			cfg, err := e.load()
			if err != nil {
				return err
			}
			o := tokencount.Options{Since: clock().Add(-time.Duration(hours * float64(time.Hour))), Home: e.paths.Home, Moves: movesDir(e)}
			switch {
			case account == tokencount.Unknown:
				o.Only = account
			case account != "":
				p, err := cfg.MustFind(account)
				if err != nil {
					return err
				}
				o.Only = p.Name
			}
			rep := tokencount.Read(tokenFolders(e, cfg), o)
			if n := len(rep.Prompts); n > limit {
				rep.Prompts = rep.Prompts[n-limit:]
			}
			if asJSON {
				enc := json.NewEncoder(e.stdout)
				enc.SetIndent("", "  ")
				return enc.Encode(struct {
					Hours float64 `json:"hours"`
					tokencount.Report
				}{hours, rep})
			}
			printTokens(e, rep, hours)
			return nil
		},
	}
	cmd.Flags().Float64Var(&hours, "hours", 24, "look back this many hours")
	cmd.Flags().IntVar(&limit, "limit", 25, "list this many of the latest prompts (0: totals only)")
	cmd.Flags().StringVarP(&account, "account", "a", "", "only this account (name or number; ? for the unknown ones)")
	cmd.Flags().BoolVar(&asJSON, "json", false, "print JSON")
	return cmd
}

// movesDir is where ccam notes the conversations it continued as another
// account (tokens.RecordMove), which Claude Code's rows do not show.
func movesDir(e *env) string { return filepath.Join(e.paths.State, "moves") }

// hoursPath is where the dashboard keeps the tokens per hour
// (tokens.UpdateHours).
func hoursPath(e *env) string { return filepath.Join(e.paths.State, "token-hours.json") }

// renameTokens makes the conversations noted as taken over by the account
// from, and its tokens per hour, those of the account to, its new name; or,
// with "", nobody's: the account is removed, and a later one of its name did
// not run them.
func renameTokens(e *env, from, to string) {
	if to == "" {
		to = tokencount.Unknown
	}
	tokencount.RenameAccount(movesDir(e), from, to)
	tokencount.RenameHours(hoursPath(e), from, to)
}

// tokenFolders are the projects folders of the accounts: one for each
// account, or one for all the accounts of a group that shares the history,
// with their logins, which tell their conversations apart.
func tokenFolders(e *env, cfg *config.Config) []tokencount.Folder {
	var out []tokencount.Folder
	shared := map[string]int{} // history group → its folder in out
	for i := range cfg.Profiles {
		p := &cfg.Profiles[i]
		a := tokencount.Account{Name: p.Name}
		g := p.Share.Get("history")
		at, ok := shared[g]
		if g == config.Local || !ok {
			out = append(out, tokencount.Folder{Path: filepath.Join(profile.Dir(e.paths, p), "projects")})
			at = len(out) - 1
			if g != config.Local {
				shared[g] = at
			}
		}
		out[at].Accounts = append(out[at].Accounts, a)
	}
	for i := range out {
		if len(out[i].Accounts) < 2 {
			continue // its folder says whose it is
		}
		for j := range out[i].Accounts {
			a := &out[i].Accounts[j]
			p, _ := cfg.Find(a.Name)
			if id, _ := profile.LoggedInAs(e.paths, p); id != nil {
				a.ID, a.Org = id.AccountUUID, id.OrgUUID
			}
		}
	}
	return out
}

// printTokens prints the totals per account, then the prompts.
func printTokens(e *env, rep tokencount.Report, hours float64) {
	if len(rep.Totals) == 0 {
		e.printf("No requests in the last %s.\n", hoursText(hours))
		return
	}
	e.printf("Tokens in the last %s (sent = input + cache read + cache write, received = output)\n", hoursText(hours))
	e.printf("Cost at the Claude API's list prices (%s), not what a subscription is billed\n\n", tokencount.PricesAsOf)
	tw := tabwriter.NewWriter(e.stdout, 0, 0, 2, ' ', 0)
	fmt.Fprintln(tw, "ACCOUNT\tSENT\tRECEIVED\tCOST\tPROMPTS\tCALLS\tFROM CACHE")
	unknown, unpriced := false, false
	for _, t := range rep.Totals {
		cached := "-"
		if t.Sent > 0 {
			cached = fmt.Sprintf("%.0f%%", float64(t.CacheRead)/float64(t.Sent)*100)
		}
		fmt.Fprintf(tw, "%s\t%s\t%s\t%s\t%d\t%d\t%s\n", t.Account, tokenCount(t.Sent), tokenCount(t.Received), t.CostText(), t.Prompts, t.Calls, cached)
		unknown = unknown || t.Account == tokencount.Unknown
		unpriced = unpriced || t.Unpriced > 0
	}
	_ = tw.Flush()
	if len(rep.Prompts) > 0 {
		e.printf("\n")
		fmt.Fprintln(tw, "TIME\tACCOUNT\tPROJECT\tMODEL\tCALLS\tSENT\tRECEIVED\tCOST")
		for _, p := range rep.Prompts {
			models := make([]string, len(p.Models))
			for i, m := range p.Models {
				models[i] = strings.TrimPrefix(clean.Text(m), "claude-")
			}
			fmt.Fprintf(tw, "%s\t%s\t%s\t%s\t%d\t%s\t%s\t%s\n", p.At.Local().Format("01-02 15:04"), strings.Join(p.Accounts, ">"),
				clean.Text(p.Project), strings.Join(models, ","), p.Calls, tokenCount(p.Sent), tokenCount(p.Received), p.CostText())
		}
		_ = tw.Flush()
	}
	if unpriced {
		e.printf("\nCost with + or -: ccam does not know the price of a model some or all of these requests went to.\n")
	}
	if unknown {
		e.printf("\n?: in a history several accounts share, nothing tells which of them made the request (see ccam tokens --help).\n")
	}
}

// hoursText is hours as "24 hours" or "1 hour".
func hoursText(hours float64) string {
	if hours == 1 {
		return "1 hour"
	}
	return fmt.Sprintf("%g hours", hours)
}

// tokenCount is n in at most four digits: 950, 12.3k, 4.5M.
func tokenCount(n int64) string {
	switch {
	case n < 1000:
		return fmt.Sprintf("%d", n)
	case n < 999_950:
		return fmt.Sprintf("%.1fk", float64(n)/1e3)
	}
	return fmt.Sprintf("%.1fM", float64(n)/1e6)
}
