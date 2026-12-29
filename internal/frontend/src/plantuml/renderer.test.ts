import { afterEach, describe, expect, it, vi } from "vitest";

import { diagramKey } from "../api/files";
import { renderPlantUML } from "./renderer";

const stubFetch = (body: string, init?: ResponseInit) => {
  const fetch = vi.fn().mockResolvedValue(new Response(body, init));
  vi.stubGlobal("fetch", fetch);
  return fetch;
};

afterEach(() => {
  vi.unstubAllGlobals();
});

describe("renderPlantUML", () => {
  it("returns the rendered SVG as a data URL", async () => {
    stubFetch("<svg>図</svg>");
    const url = await renderPlantUML("/a.puml");
    expect(url).toBe(`data:image/svg+xml;charset=utf-8,${encodeURIComponent("<svg>図</svg>")}`);
  });

  it.each([
    { key: "/dir/a b.puml", query: "path=%2Fdir%2Fa%20b.puml" },
    { key: diagramKey("/notes.md", 8), query: "path=%2Fnotes.md&line=8" },
  ])("requests the selected diagram ($key)", async ({ key, query }) => {
    const fetch = stubFetch("<svg/>");
    const { signal } = new AbortController();
    await renderPlantUML(key, signal);
    expect(fetch).toHaveBeenCalledWith(`/api/render?${query}`, { signal });
  });

  it("rejects with the server's message", async () => {
    stubFetch("engine crashed\n", { status: 500 });
    await expect(renderPlantUML("/a.puml")).rejects.toThrow("engine crashed");
  });
});
