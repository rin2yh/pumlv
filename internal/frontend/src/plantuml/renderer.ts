import { selectionQuery } from "../api/files";

export async function renderPlantUML(path: string, signal?: AbortSignal): Promise<string> {
  const res = await fetch(`/api/render?${selectionQuery(path)}`, { signal });
  const body = await res.text();
  if (!res.ok) {
    throw new Error(body.trim() || `failed to render: ${res.status}`);
  }
  return `data:image/svg+xml;charset=utf-8,${encodeURIComponent(body)}`;
}
