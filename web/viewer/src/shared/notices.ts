// The licence data of the third-party software in diskbench, and the
// names of the files of the build that hold it. The build plugin writes
// the files, and the About page loads one.

/** One piece of third-party software with its licence notice. */
export interface Notice {
  readonly name: string;
  /** Empty for the Go standard library, whose notice is the same for every version. */
  readonly version: string;
  /** The licence as the package declares it, such as MIT; empty when it declares none. */
  readonly licence: string;
  /** The full text of the licence, and of any further notice of the package. */
  readonly text: string;
}

/** Everything third-party in a diskbench with the viewer page. */
export interface Licences {
  /** The npm packages in the build of the viewer page. */
  readonly viewerPackages: readonly Notice[];
  /** The Go modules in the diskbench binary, and the Go standard library and runtime. */
  readonly goModules: readonly Notice[];
}

/** The licence notices of the viewer packages as plain text, for "diskbench licences". */
export const licencesTextFile = 'third-party-licences.txt';

/**
 * A script module whose default export is a Licences value. The page
 * loads it as a script, because its security policy forbids it to fetch
 * a file.
 */
export const licencesModuleFile = 'third-party-licences.js';
