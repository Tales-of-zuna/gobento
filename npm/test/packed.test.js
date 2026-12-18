'use strict';

// Runs gobento with npx from the packed tarballs, as a user would after a
// release, including in a real terminal (a pseudo-terminal, or ConPTY on
// Windows). Pack them first; see CONTRIBUTING.md.

const assert = require('node:assert/strict');
const { spawnSync } = require('node:child_process');
const fs = require('node:fs');
const net = require('node:net');
const path = require('node:path');
const test = require('node:test');

const pty = require('@lydell/node-pty');
const { tempDir, waitFor } = require('./helpers.js');

const windows = process.platform === 'win32';
const INTERRUPTED = 'interrupted; nothing was left behind';
const STACK = ['--arch', 'mvc', '--framework', 'nethttp', '--db', 'sqlite', '--data', 'sqlc', '--frontend', 'none'];
const NEW_SHOP = ['new', 'shop', '--module', 'example.com/shop', ...STACK];

const tarballs = path.resolve(process.env.GOBENTO_TARBALLS ?? path.join(__dirname, '..', '..', 'dist', 'npm'));

function tarball(prefix) {
  const names = fs.readdirSync(tarballs).filter((name) => new RegExp(`^${prefix}-\\d.*\\.tgz$`).test(name));
  assert.equal(names.length, 1, `want one ${prefix} tarball in ${tarballs}, found ${names}`);
  return path.join(tarballs, names[0]);
}
const launcherTarball = tarball('gobento');
const platformTarball = tarball(`zunadev-gobento-${process.platform}-${process.arch}`);
const version = path.basename(launcherTarball).slice('gobento-'.length, -'.tgz'.length);

// npm's own scripts, run with node: on Windows, npx.cmd would add a batch
// file between the test and npx.
const npmBin = [
  path.join(path.dirname(process.execPath), 'node_modules', 'npm', 'bin'),
  path.join(path.dirname(fs.realpathSync(process.execPath)), '..', 'lib', 'node_modules', 'npm', 'bin'),
].find((dir) => fs.existsSync(dir));
assert.ok(npmBin, 'npm was not found next to node');

/** The command that runs gobento with npx from the tarballs. */
function npx(...args) {
  const packages = ['--package', platformTarball, '--package', launcherTarball];
  return [path.join(npmBin, 'npx-cli.js'), '--yes', ...packages, '--', 'gobento', ...args];
}

/** Installs the tarballs into a new project and returns the launcher's path. */
function install(t, ...args) {
  const dir = tempDir(t);
  fs.writeFileSync(path.join(dir, 'package.json'), '{"private":true}');
  const npm = [path.join(npmBin, 'npm-cli.js'), 'install', '--ignore-scripts', '--no-audit', '--no-fund'];
  const result = run([...npm, ...args], { cwd: dir });
  assert.equal(result.status, 0, result.output);
  return path.join(dir, 'node_modules', 'gobento', 'bin', 'gobento.js');
}

function run(args, options = {}) {
  const defaults = { encoding: 'utf8', timeout: 200_000, env: environment({}) };
  const result = spawnSync(process.execPath, args, { ...defaults, ...options });
  assert.ifError(result.error);
  return { ...result, output: result.stdout + result.stderr };
}

/**
 * The environment with changes. Names ignore case on Windows. The variables of
 * the `npm test` that runs this file would configure the npm under test.
 */
function environment(changes) {
  const names = Object.keys(changes).map((name) => name.toUpperCase());
  const kept = Object.entries(process.env).filter(
    ([name]) => !names.includes(name.toUpperCase()) && !/^npm_/i.test(name),
  );
  return { ...Object.fromEntries(kept), ...changes };
}

/** Starts node in a terminal. */
function terminal(t, args, options) {
  const term = pty.spawn(process.execPath, args, {
    name: 'xterm-256color',
    cols: 120, // without a size, the questions are not drawn
    rows: 40,
    env: environment({ TERM: 'xterm-256color', ACCESSIBLE: '', CI: '' }),
    ...options,
  });
  const state = { output: '', status: undefined };
  term.onData((data) => {
    state.output += data;
    // The form asks the terminal where its cursor is.
    if (data.includes('\x1b[6n')) term.write('\x1b[1;1R');
  });
  term.onExit(({ exitCode, signal }) => {
    state.status = signal ? `signal ${signal}` : exitCode;
  });
  t.after(() => {
    if (state.status === undefined) term.kill();
  });
  return {
    state,
    write: (data) => term.write(data),
    /** Waits for text, ignoring how the terminal lays it out. */
    text: (want) => waitFor(() => `${want} in ${JSON.stringify(state.output)}`, () => plain(state.output).includes(want)),
    exit: async () => {
      await waitFor(() => `the exit, after ${JSON.stringify(state.output)}`, () => state.status !== undefined);
      return state.status;
    },
  };
}

/** Removes escape sequences, and turns cursor movement into a space. */
function plain(output) {
  return output
    .replace(/\x1b\][^\x07\x1b]*(\x07|\x1b\\)/g, '')
    .replace(/\x1b\[\d*C/g, ' ')
    .replace(/\x1b\[[0-?]*[ -/]*[@-~]/g, '');
}

test('npx prints the version', () => {
  const result = run(npx('--version'));
  assert.equal(result.stdout.trim().split('\n').pop(), `gobento version ${version}`);
  assert.equal(result.status, 0, result.output);
});

test('npx generates a project', (t) => {
  const cwd = tempDir(t);
  const result = run(npx(...NEW_SHOP), { cwd });
  assert.equal(result.status, 0, result.output);
  assert.ok(fs.existsSync(path.join(cwd, 'shop', 'go.sum')));
});

test('npx passes a failure status on', () => {
  const result = run(npx('new', 'shop', '--arch', 'nope'));
  assert.match(result.stderr, /unknown architecture "nope"/);
  assert.equal(result.status, 1);
});

test('without go on PATH, it says how to install Go', (t) => {
  const launcher = install(t, platformTarball, launcherTarball);
  const cwd = tempDir(t);
  const env = environment({ PATH: tempDir(t) });

  const result = run([launcher, ...NEW_SHOP], { cwd, env });
  assert.match(result.stderr, /go command not found.*https:\/\/go\.dev\/dl\//);
  assert.equal(result.status, 1);
  assert.deepEqual(fs.readdirSync(cwd), []);

  assert.equal(run([launcher, 'list'], { cwd, env }).status, 0);
});

test('without the platform package, it says how to get it', (t) => {
  const launcher = install(t, '--omit=optional', launcherTarball);
  const result = run([launcher, '--version']);
  assert.match(result.stderr, /^gobento: the package @zunadev\/gobento-\S+ is not installed/);
  assert.match(result.stderr, /--include=optional/);
  assert.doesNotMatch(result.stderr, /\n\s+at /);
  assert.equal(result.status, 1);
});

test('npx asks questions, and Ctrl-C cancels them', async (t) => {
  const cwd = tempDir(t);
  const term = terminal(t, npx('new'), { cwd });
  await term.text('Project name');
  term.write('shop\r');
  await term.text('Go module path'); // the answer arrived, and the next question follows
  term.write('\x03');
  assert.equal(await term.exit(), 130);
  assert.ok(plain(term.state.output).includes(INTERRUPTED), term.state.output);
  assert.deepEqual(fs.readdirSync(cwd), []);
});

/** A module proxy that accepts connections and never answers. */
async function silentProxy(t) {
  const sockets = new Set();
  const server = net.createServer((socket) => {
    sockets.add(socket);
    socket.on('error', () => {});
  });
  await new Promise((done) => server.listen(0, '127.0.0.1', done));
  t.after(() => {
    for (const socket of sockets) socket.destroy();
    server.close();
  });
  return { url: `http://127.0.0.1:${server.address().port}`, used: () => sockets.size > 0 };
}

/** Starts a generation that hangs in go get, presses Ctrl-C, and waits. */
async function interruptGeneration(t, command) {
  const cwd = tempDir(t);
  const proxy = await silentProxy(t);
  const env = environment({ GOPROXY: proxy.url, GOMODCACHE: tempDir(t), GOFLAGS: '-modcacherw', CI: '' });
  const term = terminal(t, [...command, ...NEW_SHOP], { cwd, env });
  await waitFor(() => `go get, after ${JSON.stringify(term.state.output)}`, proxy.used);
  assert.notDeepEqual(fs.readdirSync(cwd), [], 'want a temporary directory while generating');
  term.write('\x03');
  return { cwd, term };
}

test('Ctrl-C during generation leaves nothing behind', async (t) => {
  const launcher = install(t, platformTarball, launcherTarball);
  const { cwd, term } = await interruptGeneration(t, [launcher]);
  assert.equal(await term.exit(), 130);
  assert.ok(plain(term.state.output).includes(INTERRUPTED), term.state.output);
  assert.deepEqual(fs.readdirSync(cwd), []);
});

test('Ctrl-C during generation with npx leaves nothing behind', async (t) => {
  const { cwd, term } = await interruptGeneration(t, npx());
  await term.text(INTERRUPTED);
  assert.deepEqual(fs.readdirSync(cwd), []);
  // On Windows, npx runs the launcher from a batch file, and cmd.exe asks
  // "Terminate batch job (Y/N)?" and chooses the status.
  // Elsewhere npm may end itself with SIGINT, which shells report as 130 too.
  if (!windows) assert.ok([130, 'signal 2'].includes(await term.exit()), `status ${term.state.status}`);
});
