import { defineConfig } from 'eslint/config';
import baseConfig from './.config/eslint.config.mjs';

export default defineConfig([
  {
    ignores: [
      '**/logs',
      '**/*.log',
      '**/npm-debug.log*',
      '**/node_modules/',
      '**/.eslintcache',
      '**/pids',
      '**/*.pid',
      '**/*.seed',
      '**/*.pid.lock',
      '**/lib-cov',
      '**/coverage',
      '**/dist/',
      '**/artifacts/',
      '**/work/',
      '**/ci/',
      '**/e2e-results/',
      '**/cypress/videos',
      '**/cypress/report.json',
      '**/.idea',
      '**/.vscode',
      '**/.claude',
      '**/.codex',
      '**/.serena',
      '**/test-results/',
      '**/playwright-report/',
      '**/.validate-plugin.*/',
    ],
  },
  ...baseConfig,
]);
