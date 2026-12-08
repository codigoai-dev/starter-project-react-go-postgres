// Site-wide settings live in site.json, read by both the frontend and the server. It reaches the browser: no secrets.
// mode "private": every page gets noindex, robots blocks all crawlers, and the sitemap is empty.
import settings from './site.json';

export const site = settings;
