/** @type {import('@eventcatalog/core/bin/eventcatalog.config').Config} */
export default {
  cId: '45f9f610-ba29-4248-99b9-58f2f6803e63',
  // required by eventcatalog
  tsd: 1796823450581,
  title: 'gombrella events',
  tagline: 'Every module is a domain. Content lives in services/<module>/doc.',
  organizationName: 'gombrella',
  // The app serves dist/ at /doc/ec/ (cmd/app/server/eventcatalog.go).
  base: '/doc/ec',
  output: 'static',
  outDir: 'dist',
  trailingSlash: false,
  // Every module is a domain; land on the list of all of them.
  landingPage: '/discover/domains',
};
