import type { Messages } from "../lib/i18n";
import { CheckIcon } from "./Icons";

// One command per system. The parts stay whole when a phone wraps the command.
const systems = [
  { os: "unix", name: "Linux, macOS", command: ["curl -fsSL", "https://ccam.dev/install.sh", "| sh"] },
  { os: "windows", name: "Windows", command: ["irm", "https://ccam.dev/install.ps1", "| iex"] },
];

/** The install command of the chosen system. The radio buttons work without
 *  JavaScript (CSS shows the box that matches); site.js picks Windows for
 *  Windows visitors. */
export function InstallCommand({ id, m }: { id: string; m: Messages }) {
  return (
    <fieldset className="install" data-install>
      <legend className="sr-only">{m.landing.system}</legend>
      <div className="os" dir="ltr">
        {systems.map((s, i) => (
          <label key={s.os}>
            <input type="radio" name={`os-${id}`} value={s.os} defaultChecked={i === 0} />
            <span>{s.name}</span>
          </label>
        ))}
      </div>
      {systems.map((s) => (
        <div className="cmd" dir="ltr" data-os={s.os} key={s.os}>
          <code id={`cmd-${id}-${s.os}`}>
            {s.command[0]} <span>{s.command[1]}</span> <span>{s.command[2]}</span>
          </code>
          <button
            type="button"
            className="copy pill pill-primary"
            aria-describedby={`cmd-${id}-${s.os}`}
            data-copy
            data-copied={m.copy.copied}
            data-manual={m.copy.manual}
            hidden
          >
            {m.copy.copy}
            <span className="done" aria-hidden="true" data-text={m.copy.copied}>
              <CheckIcon />
            </span>
          </button>
        </div>
      ))}
    </fieldset>
  );
}
