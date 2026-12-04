import { renderToStaticMarkup } from "react-dom/server";
import { describe, expect, it } from "vitest";
import ActionBar from "./ActionBar";

describe("ActionBar", () => {
  it("puts the secondary action before the primary one", () => {
    const html = renderToStaticMarkup(
      <ActionBar primary={<button>go</button>} secondary={<button>cancel</button>} />
    );
    expect(html.indexOf("cancel")).toBeGreaterThan(-1);
    expect(html.indexOf("cancel")).toBeLessThan(html.indexOf("go"));
  });

  it("shows the hint, announced politely, only when given", () => {
    const withHint = renderToStaticMarkup(
      <ActionBar primary={<button>go</button>} hint="Chọn file trước" />
    );
    expect(withHint).toContain("Chọn file trước");
    expect(withHint).toContain('aria-live="polite"');
    expect(renderToStaticMarkup(<ActionBar primary={<button>go</button>} />)).not.toContain(
      "action-hint"
    );
  });
});
