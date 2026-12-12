// A Vite plugin that collects the licence texts of every npm package in
// the build and writes them into files of the build. The viewer page
// redistributes Apache ECharts and Solid, whose licences ask for their
// notices to travel with the code. The plugin looks at every chunk, so
// packages in code that loads on demand count as well.
//
// The file for the About page also lists the Go modules of the diskbench
// binary, which the build ships in. Their notices come from the file
// that scripts/generate-licences.sh writes.
import { existsSync, readdirSync, readFileSync } from 'node:fs';
import { join, sep } from 'node:path';
import type { Plugin } from 'vite';
import { type Licences, licencesModuleFile, licencesTextFile, type Notice } from '../src/shared/notices.ts';

const noticeFiles = /^(licen[cs]e|notice)(\.(md|txt))?$/i;

// Copyright lines that a package leaves out of its licence files. The
// SIL Open Font License asks that the copyright notice of a font travel
// with the licence. Fontsource ships the bare text of the licence, so the
// line comes from the name table of the font files of the package.
const missingCopyrights: Readonly<Record<string, string>> = {
  '@fontsource/commit-mono': 'Copyright 2023 Commit Mono authors (https://github.com/eigilnikolajsen/commit-mono)',
};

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
  const files = readdirSync(root)
    .filter((file) => noticeFiles.test(file))
    .sort()
    .map((file) => readFileSync(join(root, file), 'utf8').trim());
  const copyright = missingCopyrights[manifest.name];
  // Without a licence file, the copyright line alone would hide that the licence is missing.
  const texts = copyright && files.length > 0 ? [copyright, ...files] : files;
  return { name: manifest.name, version: manifest.version, licence: manifest.license ?? '', texts };
}

function noticeText(notices: readonly PackageNotice[]): string {
  return notices
    .map((notice) =>
      [`${notice.name} ${notice.version} (${notice.licence || 'no licence declared'})`, ...notice.texts].join('\n\n'),
    )
    .join(`\n\n${'-'.repeat(72)}\n\n`);
}

const goModulesFile = new URL('../../../internal/licences/go-modules.json', import.meta.url);

/** Reads the notices of the Go modules. The Go side declares no licence name, only the text. */
function readGoModules(): Notice[] {
  const modules: unknown = JSON.parse(readFileSync(goModulesFile, 'utf8'));
  if (!Array.isArray(modules) || modules.length === 0) {
    throw new Error(`${goModulesFile.pathname} lists no Go modules; run "just generate-licences"`);
  }
  return modules.map((module: { name: string; version: string; text: string }) => ({
    name: module.name,
    version: module.version,
    licence: '',
    text: module.text,
  }));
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

      const licences: Licences = {
        viewerPackages: notices.map((notice) => ({
          name: notice.name,
          version: notice.version,
          licence: notice.licence,
          text: notice.texts.join('\n\n'),
        })),
        goModules: readGoModules(),
      };
      this.emitFile({ type: 'asset', fileName: licencesTextFile, source: `${noticeText(notices)}\n` });
      this.emitFile({
        type: 'asset',
        fileName: licencesModuleFile,
        source: `export default ${JSON.stringify(licences)};\n`,
      });
    },
  };
}
