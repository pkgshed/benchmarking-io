import { render } from '@solidjs/web';
import './styles.css';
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
