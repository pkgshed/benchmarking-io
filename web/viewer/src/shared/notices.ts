// The names of the files that hold the licence texts of the packages in
// the build. The build plugin writes them, and the page loads one.

/** The licence texts as plain text, for people and for diskbench itself. */
export const licencesTextFile = 'third-party-licences.txt';

/**
 * The same texts as a script module with the text as its default export.
 * The page loads it as a script, because its security policy forbids it
 * to fetch a file.
 */
export const licencesModuleFile = 'third-party-licences.js';
