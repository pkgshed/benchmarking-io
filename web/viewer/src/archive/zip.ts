// A small zip reader on the browser's native DecompressionStream. It
// reads only the central directory and the entries asked for, slicing
// the file, so a large archive with raw run data loads fast.
//
// It handles what diskbench writes: stored and deflated entries, without
// zip64 or encryption. Formats follow the PKWARE APPNOTE.

/** An archive the reader cannot use, with a reason a reader can act on. */
export class ArchiveError extends Error {
  override name = 'ArchiveError';
}

export interface ZipEntry {
  readonly name: string;
  readonly method: number;
  readonly crc32: number;
  readonly compressedSize: number;
  readonly size: number;
  readonly localHeaderOffset: number;
}

const signatures = {
  endOfCentralDirectory: 0x06054b50,
  centralDirectoryHeader: 0x02014b50,
  localFileHeader: 0x04034b50,
} as const;

const methods = { stored: 0, deflated: 8 } as const;

const endOfCentralDirectorySize = 22;
const maximumCommentSize = 0xffff;
const centralDirectoryHeaderSize = 46;
const localFileHeaderSize = 30;
// Fields of this value point to zip64 records.
const zip64Marker = 0xffffffff;

async function bufferOf(blob: Blob, start: number, end: number): Promise<ArrayBuffer> {
  if (start < 0 || end > blob.size || start > end) {
    throw new ArchiveError('truncated zip archive');
  }
  return blob.slice(start, end).arrayBuffer();
}

const bytesOf = async (blob: Blob, start: number, end: number): Promise<DataView> =>
  new DataView(await bufferOf(blob, start, end));

/** Finds the end-of-central-directory record, which may trail a comment. */
async function findEndRecord(blob: Blob): Promise<{ count: number; size: number; offset: number }> {
  const tailStart = Math.max(0, blob.size - endOfCentralDirectorySize - maximumCommentSize);
  const tail = await bytesOf(blob, tailStart, blob.size);
  for (let position = tail.byteLength - endOfCentralDirectorySize; position >= 0; position--) {
    if (tail.getUint32(position, true) !== signatures.endOfCentralDirectory) {
      continue;
    }
    const count = tail.getUint16(position + 10, true);
    const size = tail.getUint32(position + 12, true);
    const offset = tail.getUint32(position + 16, true);
    if (size === zip64Marker || offset === zip64Marker || count === 0xffff) {
      throw new ArchiveError('zip64 archives are not supported');
    }
    return { count, size, offset };
  }
  throw new ArchiveError('not a zip archive');
}

const utf8 = new TextDecoder();

/** Lists the entries of an archive by name. */
export async function readEntries(blob: Blob): Promise<Map<string, ZipEntry>> {
  const end = await findEndRecord(blob);
  const directory = await bytesOf(blob, end.offset, end.offset + end.size);
  const entries = new Map<string, ZipEntry>();

  let position = 0;
  for (let index = 0; index < end.count; index++) {
    if (
      position + centralDirectoryHeaderSize > directory.byteLength ||
      directory.getUint32(position, true) !== signatures.centralDirectoryHeader
    ) {
      throw new ArchiveError('corrupt zip central directory');
    }
    const flags = directory.getUint16(position + 8, true);
    if (flags & 0x1) {
      throw new ArchiveError('encrypted zip entries are not supported');
    }
    const nameLength = directory.getUint16(position + 28, true);
    const extraLength = directory.getUint16(position + 30, true);
    const commentLength = directory.getUint16(position + 32, true);
    const nameStart = directory.byteOffset + position + centralDirectoryHeaderSize;
    const name = utf8.decode(new Uint8Array(directory.buffer, nameStart, nameLength));
    entries.set(name, {
      name,
      method: directory.getUint16(position + 10, true),
      crc32: directory.getUint32(position + 16, true),
      compressedSize: directory.getUint32(position + 20, true),
      size: directory.getUint32(position + 24, true),
      localHeaderOffset: directory.getUint32(position + 42, true),
    });
    position += centralDirectoryHeaderSize + nameLength + extraLength + commentLength;
  }
  return entries;
}

const crcTable = Uint32Array.from({ length: 256 }, (_, index) => {
  let value = index;
  for (let bit = 0; bit < 8; bit++) {
    value = value & 1 ? 0xedb88320 ^ (value >>> 1) : value >>> 1;
  }
  return value >>> 0;
});

export function crc32(data: Uint8Array): number {
  let crc = 0xffffffff;
  for (const byte of data) {
    crc = (crcTable[(crc ^ byte) & 0xff] ?? 0) ^ (crc >>> 8);
  }
  return (crc ^ 0xffffffff) >>> 0;
}

/** Inflates raw deflate data, stopping once the output passes limit. */
async function inflate(data: Uint8Array<ArrayBuffer>, limit: number): Promise<Uint8Array> {
  const stream = new Blob([data]).stream().pipeThrough(new DecompressionStream('deflate-raw'));
  const reader = stream.getReader();
  const chunks: Uint8Array[] = [];
  let total = 0;
  for (;;) {
    const { done, value } = await reader.read();
    if (done) {
      break;
    }
    total += value.byteLength;
    if (total > limit) {
      await reader.cancel();
      throw new ArchiveError(`zip entry expands beyond ${limit} bytes`);
    }
    chunks.push(value);
  }
  const output = new Uint8Array(total);
  let offset = 0;
  for (const chunk of chunks) {
    output.set(chunk, offset);
    offset += chunk.byteLength;
  }
  return output;
}

/**
 * Reads one entry and checks its checksum. Entries larger than limit
 * bytes are refused, so a hostile archive cannot exhaust memory.
 */
export async function readEntry(blob: Blob, entry: ZipEntry, limit: number): Promise<Uint8Array> {
  if (entry.size > limit) {
    throw new ArchiveError(`zip entry ${entry.name} holds ${entry.size} bytes, more than ${limit}`);
  }
  const header = await bytesOf(blob, entry.localHeaderOffset, entry.localHeaderOffset + localFileHeaderSize);
  if (header.getUint32(0, true) !== signatures.localFileHeader) {
    throw new ArchiveError(`corrupt zip entry ${entry.name}`);
  }
  const dataStart =
    entry.localHeaderOffset + localFileHeaderSize + header.getUint16(26, true) + header.getUint16(28, true);
  const stored = new Uint8Array(await bufferOf(blob, dataStart, dataStart + entry.compressedSize));

  let content: Uint8Array;
  switch (entry.method) {
    case methods.stored:
      content = stored;
      break;
    case methods.deflated:
      content = await inflate(stored, limit);
      break;
    default:
      throw new ArchiveError(`zip entry ${entry.name} uses unsupported compression method ${entry.method}`);
  }
  if (content.byteLength !== entry.size || crc32(content) !== entry.crc32) {
    throw new ArchiveError(`zip entry ${entry.name} is corrupt`);
  }
  return content;
}
