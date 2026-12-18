/** Destinations linked from the home page; site-wide routes live in components/site/links. */
export {
  configuratorRoute,
  githubUrl,
  installationRoute,
  releasesUrl,
} from '@/components/site/links';

/** The quick-start command shown in the hero; npx runs it without an install. */
export const QUICK_START =
  'npx gobento@latest new shop --module example.com/shop --arch mvc --framework chi --db postgres --data sqlc';
