import { render } from '@solidjs/web';
// The base first, so the utilities that follow override its defaults.
import './base.css';
import 'virtual:uno.css';
import { App } from './App';
import { initialRuns } from './model/data';
import { Router } from './router';

const root = document.getElementById('app');
if (!root) {
  throw new Error('viewer page lacks its #app element');
}

const runs = await initialRuns();
root.replaceChildren();
render(() => <Router>{(route) => <App runs={runs}>{route.children}</App>}</Router>, root);
