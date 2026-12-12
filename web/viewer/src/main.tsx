// Commit Mono in the weights that the page uses: regular, semibold and bold.
import '@fontsource/commit-mono/latin-400.css';
import '@fontsource/commit-mono/latin-600.css';
import '@fontsource/commit-mono/latin-700.css';
import { render } from '@solidjs/web';
// The base first, so the utilities that follow override its defaults.
import './base.css';
import 'virtual:uno.css';
import { App } from './App';
import { initialRuns } from './model/data';
import { parseVersion } from './model/version';
import { Router } from './router';

const root = document.getElementById('app');
if (!root) {
  throw new Error('viewer page lacks its #app element');
}

// The charts draw their text on a canvas and never measure it again, so
// the page waits for its fonts before it renders anything.
await Promise.all([400, 600, 700].map((weight) => document.fonts.load(`${weight} 1em "Commit Mono"`)));

// diskbench serve writes its version into the page.
const version = parseVersion(document.querySelector('meta[name="diskbench-version"]')?.getAttribute('content') ?? '');

const runs = await initialRuns();
root.replaceChildren();
render(
  () => (
    <Router>
      {(route) => (
        <App runs={runs} version={version}>
          {route.children}
        </App>
      )}
    </Router>
  ),
  root,
);
