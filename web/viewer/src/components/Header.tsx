// The frame of every page: the app bar with the name and version of
// diskbench, the links between the pages and the theme switch, and the
// title at the top of each page.
import { ToggleGroup } from '@kobalte/core/toggle-group';
import Monitor from '@lucide/solid/icons/monitor';
import Moon from '@lucide/solid/icons/moon';
import Sun from '@lucide/solid/icons/sun';
import type { JSX } from '@solidjs/web';
import { For } from 'solid-js';
import { type BuildVersion, versionLabel } from '../model/version';
import { aboutPath, viewerPath } from '../routes';
import { useReport, useWorkspace } from '../state';
import type { ThemeChoice } from '../theme';
import { Hint, iconSize } from './ui';

// The theme choices, each with the icon of its button and the name of it.
const themes = [
  { choice: 'auto', label: 'Theme of the system', icon: () => <Monitor size={iconSize} aria-hidden="true" /> },
  { choice: 'light', label: 'Light theme', icon: () => <Sun size={iconSize} aria-hidden="true" /> },
  { choice: 'dark', label: 'Dark theme', icon: () => <Moon size={iconSize} aria-hidden="true" /> },
] as const satisfies readonly { choice: ThemeChoice; label: string; icon: () => JSX.Element }[];

const isThemeChoice = (value: string | null): value is ThemeChoice => themes.some((theme) => theme.choice === value);

/** Three buttons, one pressed: the theme of the system, light or dark. */
function ThemeSwitch() {
  const workspace = useWorkspace();
  return (
    <ToggleGroup
      class="flex flex-none gap-0.5 rounded-lg border border-solid border-edge p-0.5 print:hidden"
      aria-label="Colour theme"
      value={workspace.themeChoice()}
      // Pressing the pressed button again would leave none pressed; the choice stays.
      onChange={(choice) => isThemeChoice(choice) && workspace.chooseTheme(choice)}
    >
      <For each={themes}>
        {(theme) => (
          <Hint label={theme.label}>
            {(trigger) => (
              <ToggleGroup.Item
                {...trigger}
                value={theme.choice}
                aria-label={theme.label}
                class="grid size-7 cursor-pointer place-items-center rounded-md border-0 bg-transparent p-0 text-ink-2 hover:text-ink-1 data-[pressed]:bg-wash data-[pressed]:text-ink-1"
              >
                {theme.icon()}
              </ToggleGroup.Item>
            )}
          </Hint>
        )}
      </For>
    </ToggleGroup>
  );
}

// The router marks the link of the open page with aria-current.
const pageLink =
  'border-b-2 border-b-solid border-b-transparent px-0.5 py-1 text-ink-2 no-underline hover:text-ink-1 aria-[current=page]:border-b-focus aria-[current=page]:text-ink-1';

/** The links between the pages. */
function PageNav() {
  return (
    <nav class="flex gap-3 print:hidden" aria-label="Pages">
      <a href={viewerPath} class={pageLink}>
        Viewer
      </a>
      <a href={aboutPath} class={pageLink}>
        About
      </a>
    </nav>
  );
}

/** The name of the program and its version. A development build names its version on hover. */
function ProgramName(props: { readonly version: BuildVersion }) {
  const label = () => versionLabel(props.version);
  return (
    <p class="flex items-baseline gap-2">
      <span class="text-[1.05rem] font-semibold">diskbench</span>
      <span class="whitespace-nowrap text-[0.88em] text-ink-2 max-[640px]:hidden" title={label().detail}>
        {label().text}
      </span>
    </p>
  );
}

/** The bar at the top of every page. It stays in view while the page scrolls. */
export function AppBar(props: { readonly version: BuildVersion }) {
  return (
    <header class="sticky top-0 z-20 h-[var(--bar-height)] border-b border-b-solid border-b-edge bg-chrome print:static">
      <div class="mx-auto flex h-full max-w-[var(--page-width)] items-center justify-between gap-4 px-6 max-[640px]:px-3.5">
        <ProgramName version={props.version} />
        <div class="flex items-center gap-4">
          <PageNav />
          <ThemeSwitch />
        </div>
      </div>
    </header>
  );
}

/** The title of a page and a line about it, at the top of its main content. */
export function PageTitle(props: { readonly title: string; readonly subtitle: string }) {
  return (
    <header>
      <h1>{props.title}</h1>
      <p class="mt-1 text-ink-2">{props.subtitle}</p>
    </header>
  );
}

/** The title of the viewer: what the open runs are, and what they are compared with. */
export function ReportTitle() {
  const report = useReport();
  const subtitle = () => {
    const { model } = report;
    if (model.runs.length === 0) {
      return 'Open diskbench run archives to view and compare them.';
    }
    return report.isComparison
      ? `${model.runs.length} runs, compared with ${model.runs[report.baseline]?.label ?? ''}`
      : `${model.runs[0]?.profile.name ?? ''} profile on ${model.runs[0]?.target.path ?? ''}`;
  };
  return <PageTitle title={report.model.title} subtitle={subtitle()} />;
}
