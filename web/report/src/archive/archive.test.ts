import { readFileSync } from 'node:fs';
import { describe, expect, it } from 'vitest';
import { loadRunReport } from '../test/fixture';
import { storedZip } from '../test/zip';
import { readRunArchive } from './load';
import { ArchiveError, readEntries, readEntry } from './zip';

// Go writes this archive of the fixture run in its own tests, so both
// sides of the format are checked against the same bytes.
const goldenArchive = (): Blob =>
  new Blob([
    readFileSync(new URL('../../../../internal/archive/testdata/fixture.diskbench.zip.golden', import.meta.url)),
  ]);

// diskbench 0.1.0 wrote this archive of the same run. Its run document
// has schema 1, which kept the name of a run in its label field.
const archiveOfVersion010 = (): Blob =>
  new Blob([
    readFileSync(new URL('../../../../internal/archive/testdata/archive-0.1.0.diskbench.zip', import.meta.url)),
  ]);

const manifest = JSON.stringify({ format: 'diskbench-run-archive', schemaVersion: 2, name: 'x', tool: 'test' });

describe('readRunArchive', () => {
  it('reads the run document of an archive diskbench wrote', async () => {
    // Arrange
    const file = goldenArchive();

    // Act
    const report = await readRunArchive(file);

    // Assert
    expect(report).toEqual(loadRunReport());
  });

  it('reads an archive of diskbench 0.1.0, whose label becomes the name', async () => {
    // Arrange
    const file = archiveOfVersion010();

    // Act
    const report = await readRunArchive(file);

    // Assert
    expect(report.schemaVersion).toBe(2);
    expect(report.run.name).toBe('Fixture disk');
    expect(report.run.labels).toEqual({});
    expect(report.run).not.toHaveProperty('label');
    expect(report.tests.map((test) => test.id)).toEqual(loadRunReport().tests.map((test) => test.id));
  });

  it.each([
    ['plain text', new Blob(['not a zip at all, just words']), 'not a zip archive'],
    ['a zip without a manifest', storedZip({ 'other.txt': 'hello' }), 'diskbench-archive.json is missing'],
    [
      'another kind of zip',
      storedZip({ 'diskbench-archive.json': '{"format":"something-else"}' }),
      'not a diskbench run archive',
    ],
    [
      'an archive without a run document',
      storedZip({ 'diskbench-archive.json': manifest }),
      'run-report.json is missing',
    ],
    [
      'a run document of a newer schema',
      storedZip({ 'diskbench-archive.json': manifest, 'run-report.json': '{"schemaVersion": 3}' }),
      'open it with a newer diskbench viewer',
    ],
    [
      'a run document without the name of its run',
      storedZip({
        'diskbench-archive.json': manifest,
        'run-report.json': '{"schemaVersion": 2, "run": {}, "tests": [], "headlines": []}',
      }),
      'lacks the name or the labels of its run',
    ],
    [
      'a run document that is not JSON',
      storedZip({ 'diskbench-archive.json': manifest, 'run-report.json': '{' }),
      'run-report.json is not valid JSON',
    ],
  ])('refuses %s', async (_name, file, reason) => {
    // Act
    const reading = readRunArchive(file);

    // Assert
    await expect(reading).rejects.toThrow(reason);
  });
});

describe('zip reader', () => {
  it('lists every entry of the golden archive', async () => {
    // Act
    const entries = await readEntries(goldenArchive());

    // Assert
    expect([...entries.keys()].slice(0, 2)).toEqual(['diskbench-archive.json', 'run-report.json']);
    expect(entries.has('csv/summary.csv')).toBe(true);
    expect(entries.has('raw/run.json')).toBe(true);
  });

  it('refuses a truncated archive', async () => {
    // Arrange
    const whole = goldenArchive();
    const truncated = whole.slice(0, whole.size - 10);

    // Act
    const reading = readEntries(truncated);

    // Assert
    await expect(reading).rejects.toBeInstanceOf(ArchiveError);
  });

  it('detects a corrupted entry by its checksum', async () => {
    // Arrange
    const bytes = new Uint8Array(await storedZip({ 'a.txt': 'hello world' }).arrayBuffer());
    // The data of the only entry starts after its 30-byte header and name.
    bytes[30 + 'a.txt'.length] = 'H'.charCodeAt(0);
    const corrupted = new Blob([bytes]);
    const entry = (await readEntries(corrupted)).get('a.txt');
    if (!entry) {
      throw new Error('entry missing');
    }

    // Act
    const reading = readEntry(corrupted, entry, 1024);

    // Assert
    await expect(reading).rejects.toThrow('is corrupt');
  });

  it('refuses entries above the size limit', async () => {
    // Arrange
    const file = goldenArchive();
    const entry = (await readEntries(file)).get('run-report.json');
    if (!entry) {
      throw new Error('entry missing');
    }

    // Act
    const reading = readEntry(file, entry, 100);

    // Assert
    await expect(reading).rejects.toThrow('more than 100');
  });
});
