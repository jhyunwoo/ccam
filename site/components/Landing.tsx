import { Fragment } from "react";
import { getLocale, locales } from "../i18n/locales";
import { getPages } from "../lib/content";
import { format, formatDate, getMessages, hasMessages } from "../lib/i18n";
import { homePath, pagePath } from "../lib/paths";
import { softwareLd, VERSION } from "../lib/jsonld";
import releases from "../data/changelog.json";
import { ArrowIcon } from "./Icons";
import { InstallCommand, systems } from "./InstallCommand";
import { JsonLd } from "./JsonLd";
import { Shell } from "./Shell";
import { UsageBoard } from "./UsageBoard";

// The feature page behind each "How it works" step, in the order of landing.flow, and of landing.flowMore.
const flowFeatures = ["accounts", "launch", "next"];
const flowMoreFeatures = ["share", "doctor"];

// What stands above each strength and the page behind it, in the order of landing.strengths.
const strengths: { show: string[]; section: string; slug: string }[] = [
  { show: ["ccwork", "ccpersonal"], section: "features", slug: "accounts" },
  { show: ["settings.json", "CLAUDE.md", "skills/"], section: "features", slug: "share" },
  { show: ["ccam next --auto --continue"], section: "features", slug: "next" },
  { show: ["ccam work", "claude"], section: "features", slug: "launch" },
  { show: ["ccam \"$(ccam pick)\" -p"], section: "features", slug: "pick" },
  { show: ["MIT"], section: "compare", slug: "account-switchers" },
];
const LIMIT = 2; // the strength about usage limits: it says what the terms may not allow
const FREE = 5; // the strength about price: its page is the comparison, so the text links there, not the title
const TERMS = "#am-i-allowed-to-use-several-claude-code-accounts";

/** A message with its {placeholders} replaced by code. */
function withCode(message: string, code: Record<string, string>): React.ReactNode {
  return message.split(/(\{\w+\})/).map((part, i) => (part in code ? <code dir="ltr" key={i}>{code[part]}</code> : <Fragment key={i}>{part}</Fragment>));
}

export function landingAlternates(): Record<string, string> {
  return Object.fromEntries(locales.filter((l) => hasMessages(l.code)).map((l) => [l.code, homePath(l.code)]));
}

export function Landing({ locale }: { locale: string }) {
  const l = getLocale(locale)!;
  const m = getMessages(locale);
  const guides = getPages(locale, "guides");
  const released = releases.find((r) => r.tag === `v${VERSION}`)?.date;
  const start = (
    <p className="then">
      <span>{withCode(m.landing.thenAdd, { "{command}": "ccam add" })}</span>
      <a className="pill pill-outline" href={pagePath(locale, "docs", "quick-start")}>{m.landing.readDocs}</a>
      <span className="signed-in">{withCode(m.landing.signedIn, { "{command}": "ccam import" })}</span>
    </p>
  );
  const flowItem = (f: { command: string; also?: string; body: string }, slug: string, H: "h3" | "h4", n?: number) => (
    <li className="step" key={f.command}>
      {n && <span className="step-n" aria-hidden="true">{new Intl.NumberFormat(l.lang).format(n)}</span>}
      <H className="step-cmd">
        <a href={pagePath(locale, "features", slug)}>
          <code dir="ltr">{f.command}</code>
          {f.also && <> <code dir="ltr">{f.also}</code></>}
        </a>
      </H>
      <p>{f.body}</p>
    </li>
  );
  // Each word rises out of its own clip; languages without spaces rise as one line.
  // "Claude Code" rises as one word so it never breaks across lines.
  const words = m.landing.headline.replace("Claude Code", "Claude\u00a0Code").split(" ");
  return (
    <Shell locale={locale} alternates={landingAlternates()}>
      <section className="hero">
        <div className="wrap">
          <h1 className="display">
            {words.map((w, i) => (
              <Fragment key={i}>
                {i > 0 && " "}
                <span className="w">
                  <span>{w}</span>
                </span>
              </Fragment>
            ))}
          </h1>
          <p className="lede focus-in d1">
            {withCode(m.landing.lede, { "{command}": "ccam work", "{shortcut}": "ccwork" })}
          </p>
          <div className="focus-in d2">
            <InstallCommand id="top" m={m}>
              <p className="trust">{withCode(m.landing.trust, { "{path}": "~/.claude", "{uninstall}": "ccam uninstall" })}</p>
              <ul className="provenance">
                <li>{m.landing.unofficial}</li>
                {released && (
                  <li>
                    <a href={`/${locale}/changelog`}>{format(l, m.landing.version, { version: VERSION, date: formatDate(l, released) })}</a>
                  </li>
                )}
                {systems.map((s) => (
                  <li key={s.os} data-os={s.os}>
                    <a href={s.script} target="_blank" rel="noopener">{m.landing.readScript}</a>
                  </li>
                ))}
                <li>
                  <a href={pagePath(locale, "docs", "install")}>{m.landing.otherWays}</a>
                </li>
              </ul>
            </InstallCommand>
          </div>
          <div className="focus-in d3">{start}</div>
        </div>
      </section>

      <section className="section demo-section" aria-labelledby="demo">
        <div className="wrap">
          <h2 id="demo" className="section-title display">{m.landing.demo.title}</h2>
          <UsageBoard locale={l} m={m} />
        </div>
      </section>

      <section className="section" aria-labelledby="strengths">
        <div className="wrap">
          <h2 id="strengths" className="section-title display">{m.landing.strengthsTitle}</h2>
          <ul className="strengths">
            {m.landing.strengths.map((s, i) => (
              <li key={strengths[i].slug}>
                <p className="strength-show" aria-hidden="true">
                  {strengths[i].show.map((c) => (
                    <code key={c} dir="ltr">{c}</code>
                  ))}
                </p>
                <h3>{i === FREE ? s.title : <a href={pagePath(locale, strengths[i].section, strengths[i].slug)}>{s.title}</a>}</h3>
                <p>{s.body}</p>
                {i === LIMIT && (
                  <p>
                    <a href={pagePath(locale, "docs", "faq") + TERMS}>{m.landing.limitNote}</a>
                  </p>
                )}
                {i === FREE && (
                  <p>
                    <a href={pagePath(locale, strengths[i].section, strengths[i].slug)}>{m.landing.compare}</a>
                  </p>
                )}
              </li>
            ))}
          </ul>
          <div className="with-herdr">
            <div>
              <h3>
                <a href={pagePath(locale, "guides", "herdr")}>{m.landing.herdr.title}</a>
              </h3>
              <p>{m.landing.herdr.body}</p>
            </div>
            <ul>
              {m.landing.herdr.points.map((p) => (
                <li key={p.title}>
                  <h4>{p.title}</h4>
                  <p>{p.body}</p>
                </li>
              ))}
            </ul>
          </div>
        </div>
      </section>

      <section className="section" aria-labelledby="flow">
        <div className="wrap">
          <h2 id="flow" className="section-title display">{m.landing.flowTitle}</h2>
          <ol className="steps">{m.landing.flow.map((f, i) => flowItem(f, flowFeatures[i], "h3", i + 1))}</ol>
          <h3 className="steps-title">{m.landing.flowMoreTitle}</h3>
          <ul className="steps">{m.landing.flowMore.map((f, i) => flowItem(f, flowMoreFeatures[i], "h4"))}</ul>
        </div>
      </section>

      {guides.length > 0 && (
        <section className="section" aria-labelledby="guides">
          <div className="wrap">
            <h2 id="guides" className="section-title display">{m.landing.guidesTitle}</h2>
            <ul className="cards">
              {guides.map((g) => (
                <li key={g.slug}>
                  <a className="card reveal" href={pagePath(locale, "guides", g.slug)}>
                    <strong>{g.title}</strong>
                    <span>{g.description}</span>
                    <span className="go">
                      <ArrowIcon />
                    </span>
                  </a>
                </li>
              ))}
            </ul>
          </div>
        </section>
      )}

      <section className="section" aria-labelledby="facts">
        <div className="wrap">
          <h2 id="facts" className="section-title display">{m.landing.factsTitle}</h2>
          <div className="facts">
            <p className="big">{m.facts.what}</p>
            <div>
              <InstallCommand id="end" m={m} />
              {start}
            </div>
          </div>
        </div>
      </section>
      <JsonLd data={softwareLd(m.site.description, l.lang)} />
    </Shell>
  );
}

export function landingTitle(locale: string): { title: string; description: string } {
  const m = getMessages(locale);
  return { title: m.site.title, description: m.site.description };
}
