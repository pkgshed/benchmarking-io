// Builds small zip files with stored entries for tests of the archive
// reader's failure cases.
import { crc32 } from '../archive/zip';

const encoder = new TextEncoder();

function header(size: number, fill: (view: DataView) => void): Uint8Array {
  const bytes = new Uint8Array(size);
  fill(new DataView(bytes.buffer));
  return bytes;
}

/** A zip of uncompressed entries in the given order. */
export function storedZip(files: Readonly<Record<string, string>>): Blob {
  const parts: Uint8Array[] = [];
  const directory: Uint8Array[] = [];
  let offset = 0;

  for (const [name, text] of Object.entries(files)) {
    const nameBytes = encoder.encode(name);
    const data = encoder.encode(text);
    const crc = crc32(data);
    const local = header(30, (view) => {
      view.setUint32(0, 0x04034b50, true);
      view.setUint16(4, 20, true);
      view.setUint32(14, crc, true);
      view.setUint32(18, data.byteLength, true);
      view.setUint32(22, data.byteLength, true);
      view.setUint16(26, nameBytes.byteLength, true);
    });
    directory.push(
      header(46, (view) => {
        view.setUint32(0, 0x02014b50, true);
        view.setUint16(4, 20, true);
        view.setUint16(6, 20, true);
        view.setUint32(16, crc, true);
        view.setUint32(20, data.byteLength, true);
        view.setUint32(24, data.byteLength, true);
        view.setUint16(28, nameBytes.byteLength, true);
        view.setUint32(42, offset, true);
      }),
      nameBytes,
    );
    parts.push(local, nameBytes, data);
    offset += local.byteLength + nameBytes.byteLength + data.byteLength;
  }

  const directorySize = directory.reduce((sum, part) => sum + part.byteLength, 0);
  const end = header(22, (view) => {
    view.setUint32(0, 0x06054b50, true);
    view.setUint16(8, Object.keys(files).length, true);
    view.setUint16(10, Object.keys(files).length, true);
    view.setUint32(12, directorySize, true);
    view.setUint32(16, offset, true);
  });
  return new Blob([...parts, ...directory, end] as BlobPart[]);
}
