'use strict';

const fs = require('node:fs');
const os = require('node:os');
const path = require('node:path');

/** Returns a temporary directory that is removed after the test. */
function tempDir(t) {
  const dir = fs.realpathSync.native(fs.mkdtempSync(path.join(os.tmpdir(), 'gobento-npm-')));
  t.after(() => fs.rmSync(dir, { recursive: true, force: true, maxRetries: 10, retryDelay: 200 }));
  return dir;
}

/** Waits until check() returns a truthy value, and returns it. */
async function waitFor(what, check, timeout = 60_000) {
  const end = Date.now() + timeout;
  for (;;) {
    const value = check();
    if (value) return value;
    if (Date.now() > end) throw new Error(`timed out waiting for ${typeof what === 'function' ? what() : what}`);
    await new Promise((done) => setTimeout(done, 20));
  }
}

module.exports = { tempDir, waitFor };
