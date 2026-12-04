import { describe, expect, it } from "vitest";
import missionCss from "./mission.css?raw";
import stylesCss from "./styles.css?raw";

// styles.css and mission.css used to define the same rules twice, the second
// quietly overriding the first. One rule, one place.
function topLevelSelectors(source: string): string[] {
  const css = source.replace(/\/\*[\s\S]*?\*\//g, "");
  const out: string[] = [];
  const re = /^([^\s@}{][^{}]*?)\s*\{/gm;
  for (let m = re.exec(css); m; m = re.exec(css)) out.push(m[1].replace(/\s+/g, " "));
  return out;
}

describe("stylesheets", () => {
  it("define no top-level rule in both styles.css and mission.css", () => {
    const base = new Set(topLevelSelectors(stylesCss));
    const shared = topLevelSelectors(missionCss).filter((s) => base.has(s));
    expect(shared).toEqual([]);
  });
});
