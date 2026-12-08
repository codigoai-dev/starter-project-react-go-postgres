import { createRoot, hydrateRoot } from 'react-dom/client';
import '../../core/frontend/styles/base.css';
import '../../core/frontend/styles/theme.css';
import type { State } from './App';
import Router from './Router';

const state: State = JSON.parse(document.getElementById('state')!.textContent!);
const root = document.getElementById('root')!;
// Pages built ahead of time already have their HTML; the rest are drawn here.
if (root.firstElementChild && !state.user) hydrateRoot(root, <Router initial={state} />);
else createRoot(root).render(<Router initial={state} />);
