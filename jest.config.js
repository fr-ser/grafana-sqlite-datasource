// force timezone to UTC to allow tests to work regardless of local timezone
// generally used by snapshots, but can affect specific tests
process.env.TZ = 'UTC';

module.exports = {
  // Jest configuration provided by @grafana/create-plugin
  ...require('./.config/jest.config'),
  // Prevent Jest from picking up Playwright e2e test files
  testPathIgnorePatterns: ['/node_modules/', '<rootDir>/e2e/'],
};
