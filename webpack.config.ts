import type { Configuration } from 'webpack';
import { merge } from 'webpack-merge';

import grafanaConfig, { type Env } from './.config/webpack/webpack.config';

// Extends the webpack config of the plugin scaffold (`.config/`), see
// https://grafana.com/developers/plugin-tools/get-started/set-up-development-environment#extend-the-webpack-config
const config = async (env: Env): Promise<Configuration> => {
  const baseConfig = await grafanaConfig(env);

  return merge(baseConfig, {
    // ES2015 like the target of the swc-loader, also for the webpack runtime and the minifier (terser-webpack-plugin
    // derives its `ecma` version from the target): keeps the bundle free of newer syntax for old Grafana versions
    target: ['web', 'es2015'],
  });
};

export default config;
