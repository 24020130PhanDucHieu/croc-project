import { readFileSync } from "node:fs";
import { describe, expect, it } from "vitest";

// styles.css and mission.css used to define the same rules twice, the second
// quietly overriding the first. One rule, one place.
function topLevelSelectors(file: string): string[] {
  const css = readFileSync(new URL(file, import.meta.url), "utf8").replace(/\/\*[\s\S]*?\*\//g, "");
  const out: string[] = [];
  const re = /^([^\s@}{][^{}]*?)\s*\{/gm;
  for (let m = re.exec(css); m; m = re.exec(css)) out.push(m[1].replace(/\s+/g, " "));
  return out;
}

describe("stylesheets", () => {
  it("define no top-level rule in both styles.css and mission.css", () => {
    const base = new Set(topLevelSelectors("./styles.css"));
    const shared = topLevelSelectors("./mission.css").filter((s) => base.has(s));
    expect(shared).toEqual([]);
  });
});
