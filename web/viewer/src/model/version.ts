// The version of the diskbench that serves the page. diskbench serve
// writes it into a meta element of the page; the development server
// keeps the placeholder "dev" of the page source.

/** A release of diskbench, or a build between releases. */
export type BuildVersion =
  | { readonly kind: 'release'; readonly version: string }
  | { readonly kind: 'development'; readonly build: string };

/** What the page shows of a version, and what it tells on hover. */
export interface VersionLabel {
  readonly text: string;
  readonly detail: string | undefined;
}

// A release version, with an optional pre-release, such as v0.2.0 or
// v0.3.0-rc.1. Build metadata, such as +dirty, marks a changed checkout.
const releaseVersion = /^v\d+\.\d+\.\d+(-[0-9A-Za-z.-]+)?$/;

// A pseudo-version names a commit by its time and hash, such as
// v0.2.1-0.20261212093000-0123456789ab. It looks like a pre-release.
// See https://go.dev/ref/mod#pseudo-versions.
const pseudoVersion = /\d{14}-[0-9a-f]{12}$/;

/**
 * Reads the version that diskbench serve wrote into the page. A release
 * version names a release. Anything else, such as a pseudo-version, a
 * version marked +dirty, "(devel)" or the placeholder, is a build
 * between releases.
 */
export const parseVersion = (text: string): BuildVersion => {
  const version = text.trim();
  const isRelease = releaseVersion.test(version) && !pseudoVersion.test(version);
  return isRelease ? { kind: 'release', version } : { kind: 'development', build: version };
};

/** Labels a version: a release by its number, any other build as such. */
export const versionLabel = (version: BuildVersion): VersionLabel =>
  version.kind === 'release'
    ? { text: version.version, detail: undefined }
    : { text: 'development build', detail: version.build ? `A build between releases: ${version.build}` : undefined };
