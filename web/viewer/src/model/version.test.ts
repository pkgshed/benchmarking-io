import { describe, expect, it } from 'vitest';
import { type BuildVersion, parseVersion, versionLabel } from './version';

describe('parseVersion', () => {
  it.each<[string, string, BuildVersion]>([
    ['a release', 'v0.2.0', { kind: 'release', version: 'v0.2.0' }],
    ['a pre-release', 'v0.3.0-rc.1', { kind: 'release', version: 'v0.3.0-rc.1' }],
    [
      'a pseudo-version without a tag before it',
      'v0.0.0-20261212093000-0123456789ab',
      { kind: 'development', build: 'v0.0.0-20261212093000-0123456789ab' },
    ],
    [
      'a pseudo-version after a release',
      'v0.2.1-0.20261212093000-0123456789ab',
      { kind: 'development', build: 'v0.2.1-0.20261212093000-0123456789ab' },
    ],
    ['a changed checkout', 'v0.2.0+dirty', { kind: 'development', build: 'v0.2.0+dirty' }],
    ['a build in the source tree', '(devel) 0123456789ab', { kind: 'development', build: '(devel) 0123456789ab' }],
    ['the placeholder of the page source', 'dev', { kind: 'development', build: 'dev' }],
    ['no build information', '', { kind: 'development', build: '' }],
  ])('reads %s', (_, text, want) => {
    // Act
    const version = parseVersion(text);

    // Assert
    expect(version).toEqual(want);
  });
});

describe('versionLabel', () => {
  it('shows a release by its number', () => {
    // Act
    const label = versionLabel({ kind: 'release', version: 'v0.2.0' });

    // Assert
    expect(label).toEqual({ text: 'v0.2.0', detail: undefined });
  });

  it('shows any other build as a development build, with its version on hover', () => {
    // Act
    const label = versionLabel({ kind: 'development', build: '(devel) 0123456789ab' });

    // Assert
    expect(label).toEqual({ text: 'development build', detail: 'A build between releases: (devel) 0123456789ab' });
  });

  it('gives no detail for a build without a version', () => {
    // Act
    const label = versionLabel({ kind: 'development', build: '' });

    // Assert
    expect(label).toEqual({ text: 'development build', detail: undefined });
  });
});
