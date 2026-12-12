import { readFileSync } from 'node:fs';
import { describe, expect, it } from 'vitest';
import { checkRunReport, DocumentError } from './data';
import { SchemaVersion } from './generated';

const fixtureUrl = new URL('../../../../internal/report/testdata/run-report.json.golden', import.meta.url);

/** The raw run document of the Go test fixture, before the page checks it. */
const rawFixture = (): Record<string, unknown> & { tests: Record<string, unknown>[] } =>
  JSON.parse(readFileSync(fixtureUrl, 'utf8'));

describe('checkRunReport', () => {
  it('keeps the references of tests', () => {
    // Act
    const report = checkRunReport(rawFixture());

    // Assert
    const mixed = report.tests.find((test) => test.id === 'mixed/read-under-seq-write');
    expect(mixed?.reference).toBe('latency/randread-4k-qd1');
  });

  it('fills in an empty reference for documents written before tests had one', () => {
    // Arrange
    const document = rawFixture();
    document.tests = document.tests.map(({ reference: _reference, ...test }) => test);

    // Act
    const report = checkRunReport(document);

    // Assert
    expect(report.tests.map((test) => test.reference)).toEqual(report.tests.map(() => ''));
  });

  it('rejects a document of a newer schema', () => {
    // Arrange
    const document = { ...rawFixture(), schemaVersion: SchemaVersion + 1 };

    // Act
    const check = () => checkRunReport(document);

    // Assert
    expect(check).toThrow(DocumentError);
    expect(check).toThrow('open it with a newer diskbench viewer');
  });
});
