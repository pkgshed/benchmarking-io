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
