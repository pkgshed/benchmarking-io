import type { Model } from './generated';

const dataElementId = 'report-data';

/**
 * Reads the report data that diskbench embedded in the page. The dev
 * server serves the bare template, so it falls back to the report of
 * the Go test fixture.
 */
export async function loadModel(): Promise<Model> {
  const text = document.getElementById(dataElementId)?.textContent ?? '';
  if (import.meta.env.DEV && !text.trimStart().startsWith('{')) {
    const fixture = await import('../../../../internal/report/testdata/report.json.golden?raw');
    return JSON.parse(fixture.default) as Model;
  }
  return JSON.parse(text) as Model;
}
