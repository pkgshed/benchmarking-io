// Checks the run documents the page shows. They come from archives,
// outside the page's code, so they are checked before use.
import { LabelSchemaVersion, type RunReport, SchemaVersion } from './generated';

/** A document the page cannot show, with a reason a reader can act on. */
export class DocumentError extends Error {
  override name = 'DocumentError';
}

const isObject = (value: unknown): value is Record<string, unknown> => typeof value === 'object' && value !== null;

/**
 * Brings a run document of diskbench 0.1.0 to the current schema. That
 * version kept the name of a run in its label field and had no labels.
 */
function upgradeLabel(document: Record<string, unknown>): Record<string, unknown> {
  if (!isObject(document.run)) {
    return document;
  }
  const { label, ...run } = document.run;
  return { ...document, schemaVersion: SchemaVersion, run: { ...run, name: label, labels: {} } };
}

/** Fills in the reference of tests from documents written before tests had one: they name none. */
const withReferences = (tests: readonly unknown[]): unknown[] =>
  tests.map((test) => (isObject(test) && typeof test.reference !== 'string' ? { ...test, reference: '' } : test));

/** Checks the schema version and the shape the page relies on. */
export function checkRunReport(document: unknown): RunReport {
  if (!isObject(document) || typeof document.schemaVersion !== 'number') {
    throw new DocumentError('not a diskbench run document');
  }
  const value = document.schemaVersion === LabelSchemaVersion ? upgradeLabel(document) : document;
  if (value.schemaVersion !== SchemaVersion) {
    const newer = Number(value.schemaVersion) > SchemaVersion;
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
  if (typeof value.run.name !== 'string' || !isObject(value.run.labels)) {
    throw new DocumentError('run document lacks the name or the labels of its run');
  }
  if (!Object.values(value.run.labels).every((label) => typeof label === 'string')) {
    throw new DocumentError('run document has a label that is not text');
  }
  return { ...value, tests: withReferences(value.tests) } as unknown as RunReport;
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
  const copy = { ...report, run: { ...report.run, name: `${report.run.name} copy` } };
  return [report, copy];
}
