'use strict';

// Finds the gobento binary in the platform package npm installed, and runs it
// as if the user had started it: same arguments, terminal, and exit status.

const { spawn } = require('node:child_process');
const os = require('node:os');

const pkg = require('../package.json');

const PREFIX = '@zunadev/gobento-';

/** The platforms that have a package, as "<process.platform>-<process.arch>". */
function supportedPlatforms() {
  return Object.keys(pkg.optionalDependencies).map((name) => name.slice(PREFIX.length));
}

/**
 * Returns the path of the binary for a platform. Throws an error whose message
 * is meant for the user when there is none.
 */
function findBinary(platform, arch, resolve = require.resolve) {
  const id = `${platform}-${arch}`;
  const supported = supportedPlatforms();
  if (!supported.includes(id)) {
    throw new Error(
      `there is no npm package for ${id}; supported: ${supported.join(', ')}.\n` +
        'With Go installed, you can build gobento instead:\n' +
        '  go install github.com/Tales-of-zuna/gobento/cmd/gobento@latest',
    );
  }
  const name = PREFIX + id;
  try {
    return resolve(`${name}/bin/gobento${platform === 'win32' ? '.exe' : ''}`);
  } catch {
    throw new Error(
      `the package ${name} is not installed.\n` +
        'It holds the gobento binary for this machine, and npm skips it when optional\n' +
        'dependencies are turned off (--omit=optional) or when node_modules was copied\n' +
        'from another platform. Install gobento again with:\n' +
        `  npm install --include=optional gobento@${pkg.version}`,
    );
  }
}

/** Reports a problem of the launcher itself. */
function fail(message) {
  console.error(`gobento: ${message}`);
  process.exitCode = 1;
}

function main(args) {
  let binary;
  try {
    binary = findBinary(process.platform, process.arch);
  } catch (err) {
    fail(err.message);
    return;
  }

  // Handle signals before the binary starts: one that arrived in between would
  // end the launcher and leave the binary running.
  //
  // The terminal sends Ctrl-C (and on Windows Ctrl-Break and closing the
  // window) to the binary too, which then cleans up. Stay alive until it ends.
  const ignored = process.platform === 'win32' ? ['SIGINT', 'SIGBREAK', 'SIGHUP'] : ['SIGINT'];
  for (const signal of ignored) process.on(signal, () => {});
  // These reach only the launcher, so pass them on. Windows has no such
  // signals: kill() would end the binary before it could clean up.
  if (process.platform !== 'win32') {
    for (const signal of ['SIGTERM', 'SIGHUP']) process.on(signal, () => child.kill(signal));
  }

  const child = spawn(binary, args, { stdio: 'inherit' });
  child.on('error', (err) => fail(`cannot start ${binary}: ${err.message}`));
  child.on('exit', (code, signal) => {
    process.exitCode = signal ? 128 + os.constants.signals[signal] : code;
  });
}

module.exports = { findBinary, main, supportedPlatforms };
