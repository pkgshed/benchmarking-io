// The root layout of the page. It stays mounted while its reader moves
// between pages, and it holds the app bar and the workspace, so open
// runs stay open.
import type { JSX } from '@solidjs/web';
import { AppBar } from './components/Header';
import type { RunReport } from './model/generated';
import type { BuildVersion } from './model/version';
import { createWorkspace, WorkspaceContext } from './state';

export function App(props: {
  readonly runs: readonly RunReport[];
  readonly version: BuildVersion;
  readonly children: JSX.Element;
}) {
  const workspace = createWorkspace(props.runs.map((report) => ({ report, source: 'the test fixture' })));
  return (
    <WorkspaceContext value={workspace}>
      <AppBar version={props.version} />
      {props.children}
    </WorkspaceContext>
  );
}
