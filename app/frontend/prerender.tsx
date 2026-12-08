// Runs at the end of `npm run build`: saves the HTML of fixed public pages (no loader, no [params]),
// so search engines get their content. The server puts it into the response.
import { mkdirSync, rmSync, writeFileSync } from 'node:fs';
import { renderToStaticMarkup, renderToString } from 'react-dom/server';
import { pages } from '../../generated/features';
import { Slot } from '../../generated/slots';
import App from './App';

// Start clean, so a page that is no longer fixed doesn't keep its old HTML.
rmSync('dist/pages', { recursive: true, force: true });
mkdirSync('dist/pages', { recursive: true });
// Tags features add to every page's <head>. Built once, so they can't depend on the request.
writeFileSync('dist/head.html', renderToStaticMarkup(<Slot name="site.head" />));
for (const page of pages) {
  if (page.area !== 'public' || page.dynamic) continue;
  const html = renderToString(<App status={200} route={page.path} data={null} params={{}} user={null} url={page.path} />);
  writeFileSync(`dist/pages/${encodeURIComponent(page.path)}.html`, html);
}
