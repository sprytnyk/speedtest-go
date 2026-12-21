import assert from 'node:assert/strict';
import {spawn, execFileSync} from 'node:child_process';
import {copyFile, mkdtemp, readFile, rm, writeFile} from 'node:fs/promises';
import {tmpdir} from 'node:os';
import {join, resolve} from 'node:path';
import {fileURLToPath} from 'node:url';

const [version, destination = 'docs/screenshots'] = process.argv.slice(2);
assert.match(version ?? '', /^v\d+\.\d+\.\d+$/, 'Usage: node scripts/capture.mjs vX.Y.Z [output-directory]');
const root = fileURLToPath(new URL('../', import.meta.url));
const origin = 'https://speedtest.test';
const pages = new Map();

async function prepare(directory) {
  const overlay = join(directory, 'overlay.json');
  const Replace = {[join(root, 'results/capture_test.go')]: join(root, 'scripts/testdata/capture_test.go')};
  await writeFile(overlay, JSON.stringify({Replace}));
  execFileSync('go', ['test', '-overlay', overlay, '-run', '^TestCapturePages$', './results',
    '-args', '-capture-dir', directory, '-capture-version', version], {cwd: root, stdio: 'inherit'});

  for (const file of ['index.html', 'stability/index.html', 'theme.css', 'images/favicon.svg',
    'speedtest.js', 'javascript/theme.js', 'javascript/i18n.js', 'javascript/version.js', 'javascript/index.js']) {
    const types = {html: 'text/html; charset=utf-8', css: 'text/css', js: 'text/javascript; charset=utf-8', svg: 'image/svg+xml'};
    pages.set('/' + file.replace(/index\.html$/, ''), [types[file.split('.').pop()], await readFile(join(root, 'web/assets', file))]);
  }
  for (const name of ['stats-list', 'stats-detail']) {
    pages.set('/' + name, ['text/html; charset=utf-8', await readFile(join(directory, name + '.html'))]);
  }
  pages.set('/results/', ['image/png', await readFile(join(directory, 'result.png'))]);
  pages.set('/settings.json', ['application/json', '{}']);
  pages.set('/server-list.json', ['application/json', '[]']);
  pages.set('/backend/version', ['application/json', JSON.stringify({label: version, url: 'https://github.com/sprytnyk/speedtest-go/releases/tag/' + version})]);
}

function response({url}) {
  const request = new URL(url);
  assert.equal(request.origin, origin);
  const page = pages.get(request.pathname);
  return page ? [200, ...page] : [404, 'text/plain', ''];
}

function speed() {
  const samples = [];
  for (const [kind, start, speed] of [['dl', 2.4, 842.36], ['ul', 18.6, 386.24]]) {
    for (let i = 0; i <= 150; i++) {
      const ripple = (Math.sin(i * 0.27) + Math.sin(i * 0.63) + Math.sin(i * 0.12)) / (i + 25);
      samples.push({kind, t: start + i / 10, v: speed * (1 - Math.exp(-i / 6) + ripple)});
    }
    samples.at(-1).v = speed;
  }
  Object.assign(testState, {
    state: FINISHED, dirty: true, progressPhase: 'upload', samples,
    loaded: {download: {avg: 17.63, jitter: 2.14}, upload: {avg: 25.18, jitter: 3.26}},
    testData: {
      dlStatus: 842.36, ulStatus: 386.24, dlProgress: 1, ulProgress: 1, pingProgress: 1,
      pingStatus: 7.51, pingAvgStatus: 8.42, pingHigh: 10.61,
      jitterStatus: 0.68, jitterLow: 0.12, jitterHigh: 1.83, clientIp: '192.0.2.10 - Example Fiber, Ukraine',
    },
  });
  $('elapsed').textContent = '00:34';
}

function stability() {
  testPhases = [0, 1, 2];
  loadTest = true;
  testSeconds = 60;
  phaseSeconds = 20;
  loadSpeeds = [-1, 842.36, 386.24];
  const points = Array.from({length: 300}, (_, i) => {
    const phase = Math.floor(i / 100);
    const jitter = Math.sin(i * 1.9) + Math.sin(i * 0.26) + Math.cos(i * 0.7);
    const ping = [8.42, 17.63, 25.18][phase] + (phase + 0.6) * (jitter + (i % 29 === 0 ? 4 : 0));
    return {phase, ping, t: i / 5, warmup: phase > 0 && i % 100 < 5};
  });
  const stats = data => {
    const values = data.map(p => p.ping);
    const changes = values.slice(1).map((v, i) => Math.abs(v - values[i]));
    const avg = a => a.reduce((sum, v) => sum + v, 0) / a.length;
    const pct = (a, p) => a[Math.ceil(a.length * p) - 1];
    for (const a of [values, changes]) a.sort((a, b) => a - b);
    return {
      samples: values.length, failed: 0, loss: 0, avg: avg(values), min: values[0], max: values.at(-1),
      p50: pct(values, 0.5), p95: pct(values, 0.95), worst5Avg: avg(values.slice(-Math.ceil(values.length / 20))),
      jitter: avg(changes), jitterMin: changes[0], jitterMax: changes.at(-1),
      jitterP50: pct(changes, 0.5), jitterP95: pct(changes, 0.95),
    };
  };
  const measured = points.filter(p => !p.warmup);
  const total = stats(measured);
  allPingData = points;
  latestData = {
    ...total, avgPing: total.avg, minPing: total.min, maxPing: total.max, currentPing: points.at(-1).ping,
    phases: testPhases.map(n => stats(measured.filter(p => p.phase === n))),
    packetLoss: 0, totalSamples: measured.length, phase: 2, testState: 4,
  };
  I('downloadCsvBtn').disabled = false;
  updateLoadCard();
  dirty = true;
}

function launchChromium(directory, env) {
  const process = spawn('chromium', [
    '--headless', '--host-resolver-rules=MAP * ~NOTFOUND', '--remote-debugging-pipe', '--disable-background-networking',
    '--disable-component-update', '--no-first-run', '--no-default-browser-check',
    `--user-data-dir=${join(directory, 'profile')}`, 'about:blank',
  ], {cwd: directory, env, stdio: ['ignore', 'ignore', 'pipe', 'pipe', 'pipe']});
  const [input, output] = process.stdio.slice(3);
  const commands = new Map();
  const events = new Map();
  let nextID = 0;
  let sessionId;
  let buffer = '';
  let diagnostics = '';

  const closed = new Promise(resolve => process.once('close', () => {
    clearTimeout(timeout);
    fail(new Error(`Chromium exited. ${diagnostics.trim()}`));
    resolve();
  }));
  const timeout = setTimeout(() => {
    fail(new Error(`Chromium capture timed out. ${diagnostics.trim()}`));
    process.kill();
  }, 60_000);
  function fail(error) {
    for (const {reject} of [...commands.values(), ...events.values()]) reject(error);
    commands.clear();
    events.clear();
  }
  process.on('error', fail);
  for (const stream of [input, output]) stream.on('error', () => {});
  process.stderr.setEncoding('utf8').on('data', chunk => {
    diagnostics = (diagnostics + chunk).slice(-3000);
  });

  function send(method, params = {}) {
    const id = ++nextID;
    return new Promise((resolve, reject) => {
      commands.set(id, {resolve, reject});
      input.write(JSON.stringify({id, method, params, sessionId}) + '\0');
    });
  }

  output.setEncoding('utf8').on('data', chunk => {
    const messages = (buffer + chunk).split('\0');
    buffer = messages.pop();
    for (const message of messages) {
      const {id, method, params, result, error} = JSON.parse(message);
      if (id) {
        const {resolve, reject} = commands.get(id) ?? {};
        commands.delete(id);
        if (error) reject?.(new Error(error.message));
        else resolve?.(result);
      } else if (method === 'Fetch.requestPaused') {
        Promise.resolve().then(() => {
          const [responseCode, type, body] = response(params.request);
          return send('Fetch.fulfillRequest', {
            requestId: params.requestId, responseCode, body: Buffer.from(body).toString('base64'),
            responseHeaders: [{name: 'Content-Type', value: type}, {name: 'Cache-Control', value: 'no-store'}],
          });
        }).catch(error => {
          fail(error);
          process.kill();
        });
      } else if (events.has(method)) {
        const {resolve} = events.get(method);
        events.delete(method);
        resolve(params);
      }
    }
  });

  return {
    send,
    event: method => new Promise((resolve, reject) => events.set(method, {resolve, reject})),
    async attach() {
      const {targetInfos} = await send('Target.getTargets');
      const {targetId} = targetInfos.find(target => target.type === 'page');
      ({sessionId} = await send('Target.attachToTarget', {targetId, flatten: true}));
    },
    async close() {
      process.kill();
      await closed;
    },
  };
}

async function capture(directory, env) {
  const browser = launchChromium(directory, env);
  const {send} = browser;
  const files = [];

  async function evaluate(expression) {
    const {result, exceptionDetails} = await send('Runtime.evaluate', {
      expression, awaitPromise: true, returnByValue: true,
    });
    if (exceptionDetails) throw new Error(result.description || exceptionDetails.text);
    return result.value;
  }

  async function preview(name, path, ready, populate) {
    const desktop = {width: 1354, height: 768, deviceScaleFactor: 1.5, mobile: false};
    await send('Emulation.setDeviceMetricsOverride', desktop);
    const loaded = browser.event('Page.loadEventFired');
    await Promise.all([loaded, send('Page.navigate', {url: origin + path})]);
    await evaluate(`(async () => {
      for (let i = 0; i < 120; i++) {
        if (${ready}) return;
        await new Promise(requestAnimationFrame);
      }
      throw new Error('Page initialization failed: ${name}');
    })()`);
    if (populate) await evaluate('(' + populate + ')()');
    await evaluate(`Promise.all(Array.from(document.images).filter(img => img.getAttribute('src')).map(img => {
      img.loading = 'eager';
      return img.decode();
    })).then(() => document.fonts.ready).then(() => new Promise(r => requestAnimationFrame(() => requestAnimationFrame(() => r()))))`);
    const height = await evaluate('document.documentElement.scrollHeight');
    await send('Emulation.setDeviceMetricsOverride', {...desktop, height});
    await evaluate('new Promise(r => requestAnimationFrame(() => requestAnimationFrame(() => r())))');
    assert.ok(await evaluate('document.documentElement.scrollWidth <= innerWidth && document.documentElement.scrollHeight <= innerHeight'), name + ' is clipped');
    const {data} = await send('Page.captureScreenshot', {format: 'png'});
    await writeFile(join(directory, name + '.png'), Buffer.from(data, 'base64'));
    files.push(name + '.png');
  }

  try {
    await browser.attach();
    await send('Page.enable');
    await send('Fetch.enable', {patterns: [{urlPattern: '*'}]});
    await send('Emulation.setTimezoneOverride', {timezoneId: 'UTC'});
    await send('Emulation.setEmulatedMedia', {features: [
      {name: 'prefers-reduced-motion', value: 'reduce'}, {name: 'prefers-color-scheme', value: 'dark'},
    ]});
    await preview('speedtest', '/', 'testState.state === READY', speed);
    await preview('stability', '/stability/?load=all', 'Array.isArray(SPEEDTEST_SERVERS)', stability);
    await preview('stats-list', '/stats-list', 'document.querySelectorAll("tbody tr").length === 8');
    await preview('stats-detail', '/stats-detail', 'document.querySelector(".result-image img")');
    return files;
  } finally {
    await browser.close();
  }
}

const directory = await mkdtemp(join(tmpdir(), 'speedtest-capture-'));
const env = {
  PATH: '/usr/bin:/bin', LANG: 'C.UTF-8', HOME: directory,
  XDG_CONFIG_HOME: directory, XDG_CACHE_HOME: directory, XDG_DATA_HOME: directory,
};
try {
  await prepare(directory);
  for (const file of await capture(directory, env)) {
    const output = resolve(destination, file);
    await copyFile(join(directory, file), output);
    console.log(output);
  }
} finally {
  await rm(directory, {recursive: true, force: true});
}
