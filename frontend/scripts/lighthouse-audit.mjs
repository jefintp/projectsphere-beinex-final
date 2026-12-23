import { execFileSync, spawn } from 'node:child_process';
import { once } from 'node:events';
import { createServer } from 'node:http';
import { mkdir, readFile, rm, writeFile } from 'node:fs/promises';
import { extname, resolve, sep } from 'node:path';
import { fileURLToPath } from 'node:url';
import lighthouse, { desktopConfig, generateReport } from 'lighthouse';
import puppeteer from 'puppeteer';

const frontendDirectory = resolve(fileURLToPath(new URL('..', import.meta.url)));
const buildDirectory = resolve(frontendDirectory, 'dist/projectsphere-frontend/browser');
const reportDirectory = resolve(frontendDirectory, 'lighthouse-reports');
const passesPerPage = 3;
const routes = [
  { path: '/', name: 'home' },
  { path: '/login', name: 'login' },
];
const devices = ['mobile', 'desktop'];
const categoryIds = ['performance', 'accessibility', 'best-practices', 'seo'];
const contentTypes = new Map([
  ['.css', 'text/css; charset=utf-8'],
  ['.html', 'text/html; charset=utf-8'],
  ['.ico', 'image/x-icon'],
  ['.jpeg', 'image/jpeg'],
  ['.jpg', 'image/jpeg'],
  ['.js', 'text/javascript; charset=utf-8'],
  ['.json', 'application/json; charset=utf-8'],
  ['.png', 'image/png'],
  ['.svg', 'image/svg+xml'],
  ['.webmanifest', 'application/manifest+json'],
  ['.webp', 'image/webp'],
  ['.woff', 'font/woff'],
  ['.woff2', 'font/woff2'],
]);

function generatedReportPaths() {
  return routes.flatMap((route) =>
    devices.flatMap((device) =>
      Array.from({ length: passesPerPage }, (_, index) => {
        const name = `${route.name}-${device}-pass-${index + 1}`;
        return [resolve(reportDirectory, `${name}.html`), resolve(reportDirectory, `${name}.json`)];
      }).flat(),
    ),
  );
}

function runBuild() {
  return new Promise((resolvePromise, rejectPromise) => {
    const npmExecPath = process.env.npm_execpath;
    const command = npmExecPath ? process.execPath : process.platform === 'win32' ? 'npm.cmd' : 'npm';
    const args = npmExecPath
      ? [npmExecPath, 'run', 'build', '--', '--configuration', 'production']
      : ['run', 'build', '--', '--configuration', 'production'];
    const child = spawn(command, args, {
      cwd: frontendDirectory,
      shell: !npmExecPath && process.platform === 'win32',
      stdio: 'inherit',
    });

    child.once('error', rejectPromise);
    child.once('exit', (code) => {
      if (code === 0) {
        resolvePromise();
      } else {
        rejectPromise(new Error(`Production build failed with exit code ${code ?? 'unknown'}.`));
      }
    });
  });
}

function startStaticServer() {
  const server = createServer(async (request, response) => {
    let pathname;
    try {
      pathname = decodeURIComponent(new URL(request.url ?? '/', 'http://127.0.0.1').pathname);
    } catch {
      response.writeHead(400).end('Invalid URL');
      return;
    }

    const relativePath = pathname === '/' ? 'index.html' : pathname.slice(1);
    const filePath = resolve(buildDirectory, relativePath);
    const buildPrefix = buildDirectory.endsWith(sep) ? buildDirectory : `${buildDirectory}${sep}`;
    if (!filePath.startsWith(buildPrefix) && filePath !== resolve(buildDirectory, 'index.html')) {
      response.writeHead(403).end('Forbidden');
      return;
    }

    let contents;
    let servedPath = filePath;
    try {
      contents = await readFile(servedPath);
    } catch (error) {
      if (error.code !== 'ENOENT' || extname(pathname)) {
        response.writeHead(error.code === 'ENOENT' ? 404 : 500).end('Not found');
        return;
      }

      servedPath = resolve(buildDirectory, 'index.html');
      try {
        contents = await readFile(servedPath);
      } catch {
        response.writeHead(500).end('Production index.html is unavailable');
        return;
      }
    }

    response.writeHead(200, {
      'Cache-Control': 'no-cache',
      'Content-Type': contentTypes.get(extname(servedPath).toLowerCase()) ?? 'application/octet-stream',
    });
    response.end(contents);
  });

  server.listen(0, '127.0.0.1');
  return once(server, 'listening').then(() => {
    const address = server.address();
    if (!address || typeof address === 'string') {
      throw new Error('Could not determine the local production server port.');
    }
    return { server, url: `http://127.0.0.1:${address.port}` };
  });
}

async function closeServer(server) {
  if (!server.listening) {
    return;
  }
  await new Promise((resolvePromise, rejectPromise) => {
    server.close((error) => (error ? rejectPromise(error) : resolvePromise()));
  });
}

function median(values) {
  const available = values.filter((value) => typeof value === 'number' && Number.isFinite(value));
  if (available.length === 0) {
    return null;
  }
  const sorted = available.sort((left, right) => left - right);
  return sorted[Math.floor(sorted.length / 2)];
}

function numericValue(audit) {
  return typeof audit?.numericValue === 'number' && Number.isFinite(audit.numericValue) ? audit.numericValue : null;
}

function summarizePasses(passes) {
  const categoryScores = Object.fromEntries(
    categoryIds.map((id) => [id, median(passes.map((pass) => pass.categories[id]))]),
  );
  return {
    categories: categoryScores,
    lcp: median(passes.map((pass) => pass.lcp)),
    cls: median(passes.map((pass) => pass.cls)),
    tbt: median(passes.map((pass) => pass.tbt)),
  };
}

function scoreText(score) {
  return score === null ? 'n/a' : `${Math.round(score * 100)}%`;
}

function millisecondsText(value) {
  return value === null ? 'n/a' : `${Math.round(value)} ms`;
}

function clsText(value) {
  return value === null ? 'n/a' : value.toFixed(3);
}

function createSummary(rows) {
  let commit = process.env.GITHUB_SHA;
  if (!commit) {
    commit = execFileSync('git', ['rev-parse', '--short=12', 'HEAD'], {
      cwd: frontendDirectory,
      encoding: 'utf8',
    }).trim();
  }

  const date = new Date().toISOString();
  const table = [
    '| Commit SHA | Date (UTC) | Route | Device | Performance | Accessibility | Best Practices | SEO | LCP | CLS | TBT |',
    '| --- | --- | --- | --- | ---: | ---: | ---: | ---: | ---: | ---: | ---: |',
    ...rows.map(
      ({ route, device, categories, lcp, cls, tbt }) =>
        `| \`${commit}\` | ${date} | \`${route}\` | ${device} | ${scoreText(categories.performance)} | ${scoreText(categories.accessibility)} | ${scoreText(categories['best-practices'])} | ${scoreText(categories.seo)} | ${millisecondsText(lcp)} | ${clsText(cls)} | ${millisecondsText(tbt)} |`,
    ),
  ].join('\n');

  return [
    '## Latest Lighthouse run',
    '',
    `Median of ${passesPerPage} Lighthouse lab passes per route and device. LCP, CLS, and TBT are lab metrics; TBT is not real-user INP.`,
    '',
    table,
    '',
  ].join('\n');
}

async function main() {
  await mkdir(reportDirectory, { recursive: true });
  await Promise.all([
    rm(resolve(reportDirectory, 'summary.md'), { force: true }),
    ...generatedReportPaths().map((path) => rm(path, { force: true })),
  ]);
  await runBuild();

  const { server, url: baseUrl } = await startStaticServer();
  let browser;

  try {
    browser = await puppeteer.launch({
      args: ['--no-sandbox', '--disable-setuid-sandbox', '--disable-dev-shm-usage'],
      headless: true,
    });
    const page = await browser.newPage();
    const rows = [];

    for (const route of routes) {
      for (const device of devices) {
        const passes = [];
        for (let passNumber = 1; passNumber <= passesPerPage; passNumber++) {
          const result = await lighthouse(
            new URL(route.path, baseUrl).toString(),
            { formFactor: device },
            device === 'desktop' ? desktopConfig : undefined,
            page,
          );
          if (!result) {
            throw new Error(`Lighthouse returned no result for ${route.path} (${device}), pass ${passNumber}.`);
          }

          const { lhr } = result;
          const reportBase = `${route.name}-${device}-pass-${passNumber}`;
          await Promise.all([
            writeFile(resolve(reportDirectory, `${reportBase}.html`), generateReport(lhr, 'html')),
            writeFile(resolve(reportDirectory, `${reportBase}.json`), generateReport(lhr, 'json')),
          ]);
          passes.push({
            categories: Object.fromEntries(categoryIds.map((id) => [id, lhr.categories[id]?.score ?? null])),
            lcp: numericValue(lhr.audits['largest-contentful-paint']),
            cls: numericValue(lhr.audits['cumulative-layout-shift']),
            tbt: numericValue(lhr.audits['total-blocking-time']),
          });
        }
        rows.push({ route: route.path, device, ...summarizePasses(passes) });
      }
    }

    const summary = createSummary(rows);
    await writeFile(resolve(reportDirectory, 'summary.md'), summary);
    console.log(summary);
  } finally {
    try {
      if (browser) {
        await browser.close();
      }
    } finally {
      await closeServer(server);
    }
  }
}

main().catch((error) => {
  console.error(error);
  process.exitCode = 1;
});
