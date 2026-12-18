'use strict';

// Unit tests of the launcher against small fake binaries. They need neither
// the network nor the packed tarballs.

const assert = require('node:assert/strict');
const { spawn, spawnSync } = require('node:child_process');
const fs = require('node:fs');
const path = require('node:path');
const test = require('node:test');

const { findBinary, supportedPlatforms } = require('../gobento/lib/launcher.js');
const { tempDir } = require('./helpers.js');

const windows = process.platform === 'win32';

/** Copies the launcher next to a platform package with the given binary. */
function install(t, script, mode = 0o755) {
  const modules = path.join(tempDir(t), 'node_modules');
  const source = path.join(__dirname, '..', 'gobento');
  fs.cpSync(source, path.join(modules, 'gobento'), { recursive: true });
  const name = `@zunadev/gobento-${process.platform}-${process.arch}`;
  const bin = path.join(modules, name, 'bin');
  fs.mkdirSync(bin, { recursive: true });
  fs.writeFileSync(path.join(bin, 'gobento'), script, { mode });
  return path.join(modules, 'gobento', 'bin', 'gobento.js');
}

test('supports the six released platforms', () => {
  assert.deepEqual(supportedPlatforms(), [
    'darwin-arm64',
    'darwin-x64',
    'linux-arm64',
    'linux-x64',
    'win32-arm64',
    'win32-x64',
  ]);
});

test('resolves the binary of each platform', () => {
  const resolve = (request) => request;
  assert.equal(findBinary('linux', 'x64', resolve), '@zunadev/gobento-linux-x64/bin/gobento');
  assert.equal(findBinary('win32', 'arm64', resolve), '@zunadev/gobento-win32-arm64/bin/gobento.exe');
});

test('explains an unsupported platform', () => {
  assert.throws(
    () => findBinary('freebsd', 'x64'),
    (err) => /freebsd-x64/.test(err.message) && /linux-arm64/.test(err.message) && /go install/.test(err.message),
  );
});

test('explains a missing platform package', () => {
  const resolve = () => {
    throw new Error('Cannot find module');
  };
  assert.throws(
    () => findBinary('linux', 'x64', resolve),
    (err) =>
      /@zunadev\/gobento-linux-x64/.test(err.message) &&
      /--omit=optional/.test(err.message) &&
      /--include=optional/.test(err.message),
  );
});

test('passes arguments, output, and the exit status', { skip: windows }, (t) => {
  const launcher = install(t, '#!/bin/sh\nprintf "[%s]" "$@"\necho problem >&2\nexit 7\n');
  const result = spawnSync(process.execPath, [launcher, 'a b', '', '$HOME'], { encoding: 'utf8' });
  assert.equal(result.stdout, '[a b][][$HOME]');
  assert.equal(result.stderr, 'problem\n');
  assert.equal(result.status, 7);
});

test('reports a binary killed by a signal as 128 plus its number', { skip: windows }, (t) => {
  const launcher = install(t, '#!/bin/sh\nkill -KILL $$\n');
  assert.equal(spawnSync(process.execPath, [launcher]).status, 128 + 9);
});

test('reports a binary that does not start', { skip: windows }, (t) => {
  const launcher = install(t, '#!/bin/sh\n', 0o644);
  const result = spawnSync(process.execPath, [launcher], { encoding: 'utf8' });
  assert.match(result.stderr, /^gobento: cannot start .*EACCES/);
  assert.equal(result.status, 1);
});

for (const signal of ['SIGTERM', 'SIGHUP']) {
  test(`forwards ${signal} and waits for the binary`, { skip: windows }, async (t) => {
    const name = signal.slice(3);
    const launcher = install(
      t,
      `#!/bin/sh\ntrap 'echo cleaned; exit 130' ${name}\necho ready\nwhile :; do sleep 0.05; done\n`,
    );
    const child = spawn(process.execPath, [launcher]);
    let output = '';
    child.stdout.setEncoding('utf8').on('data', (data) => {
      output += data;
      if (data.includes('ready')) child.kill(signal);
    });
    const status = await new Promise((done) => child.on('close', done));
    assert.equal(output, 'ready\ncleaned\n');
    assert.equal(status, 130);
  });
}
