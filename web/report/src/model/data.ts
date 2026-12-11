// Reads the documents the page shows: the data diskbench embedded in the
// page, and run documents from archives. Both come from outside the
// page's code, so they are checked before use.
import { type PageData, type RunReport, SchemaVersion } from './generated';

const dataElementId = 'report-data';

/** A document the page cannot show, with a reason a reader can act on. */
export class DocumentError extends Error {
  override name = 'DocumentError';
}

const isObject = (value: unknown): value is Record<string, unknown> => typeof value === 'object' && value !== null;

/** Checks the schema version and the shape the page relies on. */
export function checkRunReport(value: unknown): RunReport {
  if (!isObject(value) || typeof value.schemaVersion !== 'number') {
    throw new DocumentError('not a diskbench run document');
  }
  if (value.schemaVersion !== SchemaVersion) {
    const newer = value.schemaVersion > SchemaVersion;
    throw new DocumentError(
      `run document schema ${value.schemaVersion}, this page reads schema ${SchemaVersion}; ${
        newer
          ? 'open it with a newer diskbench viewer'
          : 'unpack the raw directory of its archive and archive that again'
      }`,
    );
  }
  if (!isObject(value.run) || !Array.isArray(value.tests) || !Array.isArray(value.headlines)) {
    throw new DocumentError('run document lacks its run, tests or headlines');
  }
  return value as unknown as RunReport;
}

export function parsePageData(text: string): PageData {
  const value: unknown = JSON.parse(text);
  if (!isObject(value) || value.schemaVersion !== SchemaVersion || !Array.isArray(value.runs)) {
    throw new DocumentError(`page data of another schema; this page reads schema ${SchemaVersion}`);
  }
  value.runs.forEach(checkRunReport);
  return value as unknown as PageData;
}

/**
 * Reads the data diskbench embedded in the page. The dev server serves
 * the bare template, so it shows the run document of the Go test
 * fixture twice instead, once relabelled, to exercise comparisons.
 */
export async function loadPageData(): Promise<PageData> {
  const text = document.getElementById(dataElementId)?.textContent ?? '';
  if (import.meta.env.DEV && !text.trimStart().startsWith('{')) {
    const fixture = await import('../../../../internal/report/testdata/run-report.json.golden?raw');
    const report = checkRunReport(JSON.parse(fixture.default));
    const copy = { ...report, run: { ...report.run, label: `${report.run.label} copy` } };
    return { schemaVersion: SchemaVersion, generatedAt: '', baseline: 0, runs: [report, copy] };
  }
  return parsePageData(text);
}
