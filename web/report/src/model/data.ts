// Checks the run documents the page shows. They come from archives,
// outside the page's code, so they are checked before use.
import { type RunReport, SchemaVersion } from './generated';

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

/**
 * The runs the page starts with. A built page starts without runs, and
 * its reader opens archives. The dev server starts with the run document
 * of the Go test fixture, twice and once relabelled, to exercise
 * comparisons without opening an archive after every reload.
 */
export async function initialRuns(): Promise<RunReport[]> {
  if (!import.meta.env.DEV) {
    return [];
  }
  const fixture = await import('../../../../internal/report/testdata/run-report.json.golden?raw');
  const report = checkRunReport(JSON.parse(fixture.default));
  const copy = { ...report, run: { ...report.run, label: `${report.run.label} copy` } };
  return [report, copy];
}
