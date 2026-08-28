'use strict';

// pnpm auto-installs unmet optional peers, including zone.js, despite the
// workspace override. Strip the optional peer before peer resolution.
function stripOptionalZoneJsPeer(pkg) {
  if (pkg.peerDependencies && 'zone.js' in pkg.peerDependencies) {
    delete pkg.peerDependencies['zone.js'];
  }
  if (pkg.peerDependenciesMeta && 'zone.js' in pkg.peerDependenciesMeta) {
    delete pkg.peerDependenciesMeta['zone.js'];
  }
  return pkg;
}

module.exports = {
  hooks: {
    readPackage: stripOptionalZoneJsPeer,
  },
};
