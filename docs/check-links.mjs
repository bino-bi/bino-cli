// Fails when a link in the built docs goes to a page, a file or a heading that does
// not exist. Links to other sites are not checked.
import { existsSync, globSync, readFileSync } from 'node:fs';
import { dirname } from 'node:path';

const root = 'dist/';
const site = 'http://docs/';
const attributes = (html, name) => [...html.matchAll(new RegExp(`<[^>]*?\\s${name}="([^"]*)"`, 'g'))].map(match => match[1].replaceAll('&amp;', '&'));
const pages = new Map(globSync(root + '**/*.html').map(file => {
	const html = readFileSync(file, 'utf8');
	return [file, { ids: new Set(attributes(html, 'id')), links: [...attributes(html, 'href'), ...attributes(html, 'src')] }];
}));

const broken = new Set();
for (const [file, { links }] of pages) {
	const page = file.slice(root.length);
	const base = new URL(page.endsWith('index.html') ? dirname(page) + '/' : page, site);
	for (const link of links) {
		const url = new URL(link, base);
		if (url.origin !== base.origin) continue;
		const path = root + decodeURIComponent(url.pathname).replace(/^\/+|\/+$/g, '');
		const target = [path + '/index.html', path + '.html', path].map(name => name.replace('//', '/')).find(name => existsSync(name));
		const heading = decodeURIComponent(url.hash.slice(1));
		if (!target || (heading && heading !== '_top' && !pages.get(target)?.ids.has(heading))) broken.add(`${page}: ${link}`);
	}
}
if (!pages.size) broken.add('no pages in dist, run astro build first');
if (broken.size) {
	console.error(['Broken links:', ...broken].join('\n'));
	process.exit(1);
}
console.log(`All links work in ${pages.size} pages.`);
