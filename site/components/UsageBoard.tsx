import type { Messages } from "../lib/i18n";
import { format } from "../lib/i18n";
import { pagePath } from "../lib/paths";
import type { Locale } from "../i18n/locales";

// Sample accounts, with the numbers `ccam usage` would print for them, in the order of the windows above.
const rows = [
  { slot: 1, name: "work", five: 8, week: 19, resets: 252 },
  { slot: 2, name: "personal", five: 72, week: 41, resets: 100 },
];

// What each account is asked to do, in the order of landing.demo.steps.
const sessions = [
  { account: "work", ask: "refactor the parser and add tests" },
  { account: "personal", ask: "add a dark theme to my blog" },
];

function duration(locale: Locale, minutes: number): string {
  const h = Math.floor(minutes / 60);
  const m = minutes % 60;
  const unit = (value: number, u: "hour" | "minute") =>
    new Intl.NumberFormat(locale.lang, { style: "unit", unit: u, unitDisplay: "short" }).format(value);
  return h ? `${unit(h, "hour")} ${unit(m, "minute")}` : unit(m, "minute");
}

// SVG rather than a style attribute: the CSP allows no inline styles.
function Bar({ value, label }: { value: number; label: string }) {
  return (
    <svg className={`bar${value >= 100 ? " full" : ""}`} viewBox="0 0 100 10" preserveAspectRatio="none" role="img" aria-label={label}>
      <rect className="fill" width={Math.min(value, 100)} height="10" />
    </svg>
  );
}

/** Two windows, one per account and each in its own tone, and below them the
 *  usage of both in the same two columns. Always complete: the windows part as
 *  they scroll in (globals.css) and the bars fill once (site.js). */
export function UsageBoard({ locale, m }: { locale: Locale; m: Messages }) {
  const pct = (v: number) => new Intl.NumberFormat(locale.lang, { style: "percent" }).format(v / 100);
  const steps = m.landing.demo.steps;
  const meter = (label: string, value: number) => (
    <div className="meter">
      <span>{label}</span>
      <Bar value={value} label={`${label} ${pct(value)}`} />
      <span className="pct">{pct(value)}</span>
    </div>
  );
  return (
    <figure className="demo" data-demo>
      <div className="panes">
        {sessions.map((s, i) => (
          <div className={`pane ${s.account}`} key={s.account}>
            <p className="say">{steps[i].body}</p>
            <div className="term" dir="ltr" lang="en">
              <p className="line">
                <span className="ps">$</span> <span>{steps[i].command}</span>
              </p>
              <p className="cc-head">
                <span className="cc-mark" aria-hidden="true">✻</span> Claude Code <span className="acct">{s.account}</span>
              </p>
              <p className="line">
                <span className="ps">&gt;</span> <span>{s.ask}</span>
              </p>
            </div>
          </div>
        ))}
      </div>
      <p className="say">
        <a href={pagePath(locale.code, "features", "usage")}>{steps[2].body}</a>
      </p>
      <div className="term">
        <p className="line" dir="ltr">
          <span className="ps">$</span> <span>{steps[2].command}</span>
        </p>
        <div className="rows" data-bars>
          {rows.map((r) => (
            <div className={`row ${r.name}`} key={r.name}>
              <p className="row-head" dir="ltr">
                <span className="slot">{r.slot}</span> <span className="acct">{r.name}</span>
              </p>
              {meter(m.landing.board.fiveHour, r.five)}
              {meter(m.landing.board.weekly, r.week)}
              <p className="resets">{format(locale, m.landing.board.resets, { time: duration(locale, r.resets) })}</p>
            </div>
          ))}
        </div>
        <p className="note">{format(locale, m.landing.board.mostRoom, { name: "work" })}</p>
      </div>
      <figcaption>{m.landing.boardLabel}</figcaption>
    </figure>
  );
}
