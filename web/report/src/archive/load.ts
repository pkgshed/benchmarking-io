// Opens diskbench run archives: zip files with a manifest and a run
// document, written by `diskbench run` and `diskbench archive`.
import { checkRunReport, DocumentError } from '../model/data';
import type { RunReport } from '../model/generated';
import { ArchiveError, readEntries, readEntry } from './zip';

// These names and the format mirror internal/archive/archive.go.
const manifestName = 'diskbench-archive.json';
const reportName = 'run-report.json';
const archiveFormat = 'diskbench-run-archive';

const manifestLimit = 64 * 1024;
const reportLimit = 512 * 1024 * 1024;

const utf8 = new TextDecoder();

async function readJson(file: Blob, entries: Awaited<ReturnType<typeof readEntries>>, name: string, limit: number) {
  const entry = entries.get(name);
  if (!entry) {
    throw new ArchiveError(`not a diskbench run archive: ${name} is missing`);
  }
  const content = await readEntry(file, entry, limit);
  try {
    return JSON.parse(utf8.decode(content)) as unknown;
  } catch {
    throw new ArchiveError(`${name} is not valid JSON`);
  }
}

/** Reads the run document of a run archive. */
export async function readRunArchive(file: Blob): Promise<RunReport> {
  const entries = await readEntries(file);
  const manifest = await readJson(file, entries, manifestName, manifestLimit);
  if (
    typeof manifest !== 'object' ||
    manifest === null ||
    !('format' in manifest) ||
    manifest.format !== archiveFormat
  ) {
    throw new ArchiveError('not a diskbench run archive');
  }
  return checkRunReport(await readJson(file, entries, reportName, reportLimit));
}

/** Turns a failure into words for the reader. */
export const failureReason = (error: unknown): string =>
  error instanceof ArchiveError || error instanceof DocumentError
    ? error.message
    : `unexpected error: ${error instanceof Error ? error.message : String(error)}`;
