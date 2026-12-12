import { render } from '@solidjs/web';
import './styles.css';
import { App } from './App';
import { initialRuns } from './model/data';

const root = document.getElementById('app');
if (!root) {
  throw new Error('report page lacks its #app element');
}

const runs = await initialRuns();
root.replaceChildren();
render(() => <App runs={runs} />, root);
