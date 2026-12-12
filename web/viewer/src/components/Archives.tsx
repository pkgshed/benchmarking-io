// Opening run archives from the reader's disk: a file picker, dropping
// files on the page, and the notices of files that could not be opened.
// The files never leave the browser.
import FolderOpen from '@lucide/solid/icons/folder-open';
import type { JSX } from '@solidjs/web';
import { createSignal, For, onSettled, Show } from 'solid-js';
import { failureReason, readRunArchive } from '../archive/load';
import { LazyRunView } from '../runViewLoader';
import { type LoadError, type RunSource, useReport, type Workspace } from '../state';
import { Notice } from './common';
import { iconSize } from './ui';

/** Reads archives in parallel and adds the runs that open. */
export async function openArchives(workspace: Workspace, files: readonly File[]): Promise<void> {
  // The view of the runs loads while the archives are read. A failure to
  // load it shows where the view is rendered.
  LazyRunView.preload().catch(() => undefined);
  const outcomes = await Promise.all(
    files.map(async (file): Promise<RunSource | LoadError> => {
      try {
        return { report: await readRunArchive(file), source: file.name };
      } catch (error) {
        return { source: file.name, reason: failureReason(error) };
      }
    }),
  );
  const sources = outcomes.filter((outcome): outcome is RunSource => 'report' in outcome);
  const errors = outcomes.filter((outcome): outcome is LoadError => 'reason' in outcome);
  workspace.addRuns(sources, errors);
}

const archiveTypes = '.zip,application/zip';

/**
 * A hidden file input that lets its reader choose archives to open, and
 * the function that opens its dialog. The input must be on the page.
 */
export function createArchivePicker(): { readonly input: JSX.Element; readonly choose: () => void } {
  const report = useReport();
  let input: HTMLInputElement | undefined;
  return {
    choose: () => input?.click(),
    input: (
      <input
        ref={(element) => {
          input = element;
        }}
        type="file"
        accept={archiveTypes}
        multiple
        hidden
        onChange={(event) => {
          const files = [...(event.currentTarget.files ?? [])];
          // Clearing the input lets the same file be chosen again.
          event.currentTarget.value = '';
          void openArchives(report.workspace, files);
        }}
      />
    ),
  };
}

/** A button that lets its reader choose archives to open. */
export function OpenArchivesButton(props: {
  /** The class of the button; a toolbar button when unset. */
  readonly class?: string;
  readonly children: JSX.Element;
}) {
  const picker = createArchivePicker();
  return (
    <>
      <button type="button" class={props.class ?? 'toolbar-button'} onClick={picker.choose}>
        {props.children}
      </button>
      {picker.input}
    </>
  );
}

export function LoadErrors() {
  const report = useReport();
  return (
    <Show when={report.workspace.loadErrors().length > 0}>
      <div class="mt-3 grid justify-items-start gap-2">
        <For each={report.workspace.loadErrors()}>
          {(error) => (
            <Notice kind="critical" title={`Skipped ${error.source}:`}>
              {error.reason}
            </Notice>
          )}
        </For>
        <button type="button" class="toolbar-button" onClick={() => report.workspace.dismissErrors()}>
          Dismiss
        </button>
      </div>
    </Show>
  );
}

const carriesFiles = (event: DragEvent): boolean => event.dataTransfer?.types.includes('Files') ?? false;

/**
 * Accepts archives dropped anywhere on the page, and shows an overlay
 * while files are dragged over it.
 */
export function DropTarget(props: { readonly workspace: Workspace }) {
  const [dragging, setDragging] = createSignal(false);
  onSettled(() => {
    let depth = 0;
    const enter = (event: DragEvent) => {
      if (carriesFiles(event)) {
        depth += 1;
        setDragging(true);
      }
    };
    const leave = (event: DragEvent) => {
      if (carriesFiles(event)) {
        depth = Math.max(0, depth - 1);
        setDragging(depth > 0);
      }
    };
    const over = (event: DragEvent) => {
      if (carriesFiles(event)) {
        // Without this the browser would open the file in place of the page.
        event.preventDefault();
      }
    };
    const drop = (event: DragEvent) => {
      if (!carriesFiles(event)) {
        return;
      }
      event.preventDefault();
      depth = 0;
      setDragging(false);
      void openArchives(props.workspace, [...(event.dataTransfer?.files ?? [])]);
    };
    window.addEventListener('dragenter', enter);
    window.addEventListener('dragleave', leave);
    window.addEventListener('dragover', over);
    window.addEventListener('drop', drop);
    return () => {
      window.removeEventListener('dragenter', enter);
      window.removeEventListener('dragleave', leave);
      window.removeEventListener('dragover', over);
      window.removeEventListener('drop', drop);
    };
  });
  return (
    <Show when={dragging()}>
      <div
        class="pointer-events-none fixed inset-3 z-100 grid place-items-center rounded-2xl border-2 border-dashed border-focus bg-page/85 text-[1.2rem] font-semibold"
        aria-hidden="true"
      >
        <p>Drop diskbench run archives to add them</p>
      </div>
    </Show>
  );
}

export function EmptyState() {
  return (
    <section class="page-section">
      <div class="card max-w-[72ch]">
        <h2>Open run archives</h2>
        <p class="card-description">
          Every <code>diskbench run</code> writes a <code>.diskbench.zip</code> archive next to its run directory, and
          <code> diskbench archive</code> builds one for an existing run. Open one archive to view a run, or up to eight
          to compare them. The files stay on this computer: the page reads them in the browser.
        </p>
        <p class="mt-3.5 flex flex-wrap items-center gap-3">
          <OpenArchivesButton>
            <FolderOpen size={iconSize} aria-hidden="true" />
            Choose archives…
          </OpenArchivesButton>
          <span class="text-ink-2">or drop them anywhere on this page</span>
        </p>
      </div>
    </section>
  );
}
