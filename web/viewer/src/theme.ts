// Colours live in the style sheet as custom properties, so light and dark
// mode each use their own validated steps. Charts read them here.

/** The colours and font a chart needs. */
export interface Chrome {
  readonly surface: string;
  readonly ink1: string;
  readonly ink2: string;
  readonly grid: string;
  readonly axis: string;
  readonly font: string;
  /** The eight run colours, in their fixed order. */
  readonly series: readonly string[];
}

export type ThemeChoice = 'auto' | 'light' | 'dark';

export const runColourCount = 8;

export function readChrome(root: HTMLElement = document.documentElement): Chrome {
  const style = getComputedStyle(root);
  const read = (name: string) => style.getPropertyValue(name).trim();
  return {
    surface: read('--surface'),
    ink1: read('--ink-1'),
    ink2: read('--ink-2'),
    grid: read('--grid'),
    axis: read('--axis'),
    font: read('--font'),
    series: Array.from({ length: runColourCount }, (_, index) => read(`--series-${index + 1}`)),
  };
}

/** Sets the theme on the root element; "auto" follows the system. */
export function applyTheme(choice: ThemeChoice, root: HTMLElement = document.documentElement): void {
  if (choice === 'auto') {
    delete root.dataset.theme;
  } else {
    root.dataset.theme = choice;
  }
}

/** The CSS custom property of a colour slot, for swatches. */
export const runColourVariable = (slot: number): string => `var(--series-${(slot % runColourCount) + 1})`;
