// A Vite plugin that collects the licence texts of every npm package in
// the bundle and inlines them into the page. The report redistributes
// Apache ECharts and Solid, whose licences ask for their notices to
// travel with the code.
import { existsSync, readdirSync, readFileSync } from 'node:fs';
import { join, sep } from 'node:path';
import type { Plugin } from 'vite';
import { thirdPartyNoticesId } from '../src/shared/notices.ts';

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

// The text sits in a text/plain script element, which ends only at a
// closing script tag; breaking up "</" keeps such a tag out.
const scriptSafe = (text: string): string => text.replaceAll('</', '<\\/');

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

      const page = bundle['index.html'];
      if (page?.type !== 'asset' || typeof page.source !== 'string') {
        this.error('index.html is missing from the bundle');
      }
      const element = `<script type="text/plain" id="${thirdPartyNoticesId}">${scriptSafe(noticeText(notices))}</script>`;
      page.source = page.source.replace('</body>', `${element}\n</body>`);
    },
  };
}
