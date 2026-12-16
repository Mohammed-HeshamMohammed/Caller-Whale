import { useEffect, useState } from "react";
import { dialer, dialerBase } from "./remote/dialer.ts";
import { api } from "./remote/api.ts";
import { TryCaptions } from "./TryCaptions.jsx";
import { Badge, Card, Checkbox, Field, Select } from "./ui.jsx";

const NAMES = { en: "English", es: "Spanish" };

// The speech engine's levels (engines/speech-engine/README.md), "" for automatic.
const LEVELS = [
  ["", "Automatic (recommended)", "Starts with the fastest and becomes more accurate while the server has room."],
  ["light", "Fastest", "Words and finished lines come soonest, with a few more mistakes."],
  ["fast", "Balanced", "Fast words while people talk, and accurate finished lines."],
  ["best", "Most accurate", "The fewest mistakes while people talk. It is the most work for the server, so captions can come late when it is busy."],
];

// The language calls are captioned in, and the language the lead's words are also shown in (AI-11, AI-19).
// Both are heard and translated on Caller Whale's own speech engine: no call audio or text goes to an outside company.
export function CaptionsChoice({ notify, owner = false }) {
  const [settings, setSettings] = useState(null);
  const [ai, setAi] = useState(null);
  const [busy, setBusy] = useState(false);
  useEffect(() => {
    if (!dialerBase()) return undefined;
    let live = true;
    dialer
      .captionsSettings()
      .then(value => live && setSettings(value))
      .catch(() => live && setSettings(null));
    api
      .aiSettings()
      .then(value => live && setAi(value))
      .catch(() => {}); // the switch is left out; the languages still work
    return () => {
      live = false;
    };
  }, []);
  if (!settings) return null;
  const save = async (change, next, said, done = () => setSettings(next)) => {
    setBusy(true);
    try {
      await change();
      done();
      notify(said);
    } catch (error) {
      notify("That could not be changed: " + (error?.message || "try again"));
    }
    setBusy(false);
  };
  const others = settings.languages.filter(code => code !== settings.language);
  return (
    <Card title="Live captions" subtitle="Heard and translated on Caller Whale's own servers. Nothing is sent to another company.">
      {ai &&
        (owner ? (
          <Checkbox
            checked={ai.captions_required}
            label="Caption every call"
            onChange={event => {
              const on = event.target.checked;
              if (!busy) save(() => api.setCaptionsRequired(on), null, on ? "Every call is captioned from the next one on" : "Calls are no longer captioned", () => setAi({ ...ai, captions_required: on }));
            }}
          />
        ) : (
          <p className="body-copy">{ai.captions_required ? "Every call is captioned." : ai.ai_suggestions ? "Calls with the AI's suggestions are captioned. The owner can turn captions on for every call." : "Calls are not captioned. The owner can turn this on."}</p>
        ))}
      <Field label="Calls are captioned in">
        <Select
          value={settings.language}
          disabled={busy || !settings.can_change}
          onChange={event => {
            const language = event.target.value;
            const translateTo = settings.translate_to === language ? "" : settings.translate_to;
            save(
              async () => {
                await dialer.setCaptionsLanguage(language);
                if (translateTo !== settings.translate_to) await dialer.setCaptionsTranslation(translateTo);
              },
              { ...settings, language, translate_to: translateTo },
              "Calls are now captioned in " + NAMES[language],
            );
          }}
        >
          {settings.languages.map(code => (
            <option key={code} value={code}>
              {NAMES[code] || code}
            </option>
          ))}
        </Select>
      </Field>
      <Field label="Also show the lead's words in">
        <Select
          value={settings.translate_to}
          disabled={busy || !settings.can_change}
          onChange={event => {
            const to = event.target.value;
            save(() => dialer.setCaptionsTranslation(to), { ...settings, translate_to: to }, to ? "The lead's words are also shown in " + NAMES[to] : "Translation turned off");
          }}
        >
          <option value="">No translation</option>
          {others.map(code => (
            <option key={code} value={code}>
              {NAMES[code] || code}
            </option>
          ))}
        </Select>
      </Field>
      {settings.level !== undefined && (
        <Field label="Speed or accuracy" help={LEVELS.find(([id]) => id === settings.level)?.[2]}>
          <Select
            value={settings.level}
            disabled={busy || !settings.can_change}
            onChange={event => {
              const level = event.target.value;
              save(() => dialer.setCaptionsLevel(level), { ...settings, level }, "Captions are set to " + LEVELS.find(([id]) => id === level)[1].replace(" (recommended)", "").toLowerCase() + " from the next call on");
            }}
          >
            {LEVELS.map(([id, name]) => (
              <option key={id} value={id}>
                {name}
              </option>
            ))}
          </Select>
        </Field>
      )}
      {!settings.can_change && (
        <div className="row">
          <Badge>Set by the owner or an admin</Badge>
        </div>
      )}
      <TryCaptions language={settings.language} translateTo={settings.translate_to} />
    </Card>
  );
}
