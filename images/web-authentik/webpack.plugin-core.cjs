const configure = require('/src/libs/webpack.config.core.js');
module.exports = () => {
  const config = configure({}, { mode: 'production' });
  config.plugins = config.plugins.filter(plugin => plugin.constructor.name !== 'BundleAnalyzerPlugin');
  return config;
};
