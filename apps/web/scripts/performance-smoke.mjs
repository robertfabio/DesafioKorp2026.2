import { performance } from 'node:perf_hooks';

const defaults = {
  baseUrl: 'http://localhost:8080',
  concurrency: 10,
  requests: 200,
  timeoutMs: 5_000,
  warmupRequests: 20,
};

function readInteger(name, fallback, minimum) {
  const rawValue = process.env[name];
  if (rawValue === undefined) {
    return fallback;
  }

  if (!/^\d+$/.test(rawValue)) {
    throw new Error(`${name} must be an integer greater than or equal to ${minimum}.`);
  }

  const value = Number(rawValue);
  if (!Number.isSafeInteger(value) || value < minimum) {
    throw new Error(`${name} must be an integer greater than or equal to ${minimum}.`);
  }

  return value;
}

function readBaseUrl() {
  const value = process.env.PERF_BASE_URL ?? defaults.baseUrl;
  const url = new URL(value);

  if (url.protocol !== 'http:' && url.protocol !== 'https:') {
    throw new Error('PERF_BASE_URL must use HTTP or HTTPS.');
  }

  return url;
}

function readPaths() {
  const configuredPaths = process.env.PERF_PATHS;
  const paths = configuredPaths
    ? configuredPaths.split(',').map((path) => path.trim())
    : [
        '/api/inventory/v1/products?page=1&pageSize=20',
        '/api/billing/v1/invoices?page=1&pageSize=20',
      ];

  if (paths.length === 0 || paths.some((path) => !path.startsWith('/') || path.startsWith('//'))) {
    throw new Error('PERF_PATHS must contain comma-separated, same-origin absolute paths.');
  }

  return paths;
}

function percentile(sortedValues, ratio) {
  const index = Math.max(0, Math.ceil(sortedValues.length * ratio) - 1);
  return sortedValues[index];
}

async function executePhase({ baseUrl, concurrency, paths, requests, timeoutMs }) {
  let failure;
  let nextRequest = 0;
  const latencies = [];
  const phaseStartedAt = performance.now();

  async function worker() {
    while (failure === undefined) {
      const requestIndex = nextRequest;
      nextRequest += 1;

      if (requestIndex >= requests) {
        return;
      }

      const path = paths[requestIndex % paths.length];
      const url = new URL(path, baseUrl);
      const requestStartedAt = performance.now();

      try {
        const response = await fetch(url, {
          headers: { accept: 'application/json' },
          signal: AbortSignal.timeout(timeoutMs),
        });

        if (!response.ok) {
          await response.body?.cancel();
          throw new Error(`GET ${url} returned HTTP ${response.status}.`);
        }

        await response.arrayBuffer();
        latencies.push(performance.now() - requestStartedAt);
      } catch (error) {
        failure ??= new Error(`Request ${requestIndex + 1} failed: ${error.message}`, {
          cause: error,
        });
      }
    }
  }

  const workerCount = Math.min(concurrency, requests);
  await Promise.all(Array.from({ length: workerCount }, () => worker()));

  if (failure !== undefined) {
    throw failure;
  }

  return {
    durationMs: performance.now() - phaseStartedAt,
    latencies,
  };
}

function formatNumber(value) {
  return value.toFixed(2);
}

async function main() {
  const configuration = {
    baseUrl: readBaseUrl(),
    concurrency: readInteger('PERF_CONCURRENCY', defaults.concurrency, 1),
    paths: readPaths(),
    requests: readInteger('PERF_REQUESTS', defaults.requests, 1),
    timeoutMs: readInteger('PERF_TIMEOUT_MS', defaults.timeoutMs, 1),
    warmupRequests: readInteger('PERF_WARMUP_REQUESTS', defaults.warmupRequests, 0),
  };

  console.log('HTTP performance smoke');
  console.log(`Base URL: ${configuration.baseUrl}`);
  console.log(`Paths: ${configuration.paths.join(', ')}`);
  console.log(
    `Node: ${process.version} | Platform: ${process.platform}/${process.arch} | Concurrency: ${configuration.concurrency}`,
  );
  console.log(
    `Load: warm-up=${configuration.warmupRequests} | measured=${configuration.requests} | timeout=${configuration.timeoutMs} ms`,
  );

  if (configuration.warmupRequests > 0) {
    await executePhase({
      ...configuration,
      requests: configuration.warmupRequests,
    });
  }

  const measurement = await executePhase(configuration);
  const sortedLatencies = measurement.latencies.toSorted((left, right) => left - right);
  const requestsPerSecond = configuration.requests / (measurement.durationMs / 1_000);

  console.log(`Measured requests: ${configuration.requests}`);
  console.log(`Duration: ${formatNumber(measurement.durationMs)} ms`);
  console.log(`Throughput: ${formatNumber(requestsPerSecond)} requests/s`);
  console.log(
    `Latency: p50=${formatNumber(percentile(sortedLatencies, 0.5))} ms | p95=${formatNumber(percentile(sortedLatencies, 0.95))} ms | p99=${formatNumber(percentile(sortedLatencies, 0.99))} ms`,
  );
  console.log('Result: PASS (all responses were successful; timings are informational).');
}

main().catch((error) => {
  console.error(`Result: FAIL (${error.message})`);
  process.exitCode = 1;
});
