// A Vite plugin that collects the licence texts of every npm package in
// the build and writes them into files of the build. The viewer page
// redistributes Apache ECharts and Solid, whose licences ask for their
// notices to travel with the code. The plugin looks at every chunk, so
// packages in code that loads on demand count as well.
import { existsSync, readdirSync, readFileSync } from 'node:fs';
import { join, sep } from 'node:path';
import type { Plugin } from 'vite';
import { licencesModuleFile, licencesTextFile } from '../src/shared/notices.ts';

const noticeFiles = /^(licen[cs]e|notice)(\.(md|txt))?$/i;

interface PackageNotice {
  readonly name: string;
  readonly version: string;
  readonly licence: string;
  readonly texts: readonly string[];
}

// packageRoot finds the package directory of a module below node_modules.
const packageRoot = (moduleId: string): string | undefined => {
  const marker = `${sep}node_modules${sep}`;
  const start = moduleId.lastIndexOf(marker);
  if (start === -1) {
    return undefined;
  }
  const rest = moduleId.slice(start + marker.length).split(sep);
  const depth = rest[0]?.startsWith('@') ? 2 : 1;
  return join(moduleId.slice(0, start + marker.length), ...rest.slice(0, depth));
};

function readNotice(root: string): PackageNotice {
  const manifest = JSON.parse(readFileSync(join(root, 'package.json'), 'utf8')) as {
    name: string;
    version: string;
    license?: string;
  };
  const texts = readdirSync(root)
    .filter((file) => noticeFiles.test(file))
    .sort()
    .map((file) => readFileSync(join(root, file), 'utf8').trim());
  return { name: manifest.name, version: manifest.version, licence: manifest.license ?? 'unknown', texts };
}

function noticeText(notices: readonly PackageNotice[]): string {
  return notices
    .map((notice) => [`${notice.name} ${notice.version} (${notice.licence})`, ...notice.texts].join('\n\n'))
    .join(`\n\n${'-'.repeat(72)}\n\n`);
}

export function thirdPartyNotices(): Plugin {
  return {
    name: 'diskbench-third-party-notices',
    apply: 'build',
    enforce: 'post',
    generateBundle(_options, bundle) {
      const roots = new Set<string>();
      for (const output of Object.values(bundle)) {
        if (output.type !== 'chunk') {
          continue;
        }
        for (const moduleId of Object.keys(output.modules)) {
          const root = packageRoot(moduleId);
          if (root && existsSync(join(root, 'package.json'))) {
            roots.add(root);
          }
        }
      }

      const notices = [...roots]
        .map(readNotice)
        .sort((a, b) => a.name.localeCompare(b.name) || a.version.localeCompare(b.version))
        // The same package version may be installed in several places.
        .filter(
          (notice, index, all) =>
            all.findIndex((other) => other.name === notice.name && other.version === notice.version) === index,
        );

      // A package without a licence text must not slip into a release
      // unnoticed, so the build stops and names it.
      const unlicensed = notices.filter((notice) => notice.texts.length === 0);
      if (unlicensed.length > 0) {
        this.error(`no licence text found for: ${unlicensed.map((notice) => notice.name).join(', ')}`);
      }

      const text = `${noticeText(notices)}\n`;
      this.emitFile({ type: 'asset', fileName: licencesTextFile, source: text });
      this.emitFile({
        type: 'asset',
        fileName: licencesModuleFile,
        source: `export default ${JSON.stringify(text)};\n`,
      });
    },
  };
}
