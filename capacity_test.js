import http from 'k6/http';
import exec from 'k6/execution';
import { check, fail } from 'k6';
import { Gauge } from 'k6/metrics';

const BASE_URL = 'http://127.0.0.1:3333';
const TARGET_RPS = [80, 120, 160, 220, 300];
const STEP_SECONDS = 25;
const READ_SHARE = 0.8;
const REQUESTS_PER_ITERATION = 2;
const loadStartTime = new Gauge('load_start_time_ms');

function arrivalScenario(name, share, preAllocatedVUs, maxVUs) {
  const rates = TARGET_RPS.map((rps) => Math.round(rps * share / REQUESTS_PER_ITERATION));
  return {
    executor: 'ramping-arrival-rate',
    exec: name,
    startRate: rates[0],
    timeUnit: '1s',
    preAllocatedVUs,
    maxVUs,
    gracefulStop: '5s',
    stages: rates.flatMap((target, index) => {
      const plateau = { target, duration: `${STEP_SECONDS}s` };
      return index === 0 ? [plateau] : [{ target, duration: '0s' }, plateau];
    }),
  };
}

export const options = {
  summaryTrendStats: ['med', 'p(95)', 'p(99)', 'max'],
  scenarios: {
    reads: arrivalScenario('read', READ_SHARE, 50, 320),
    writes: arrivalScenario('write', 1 - READ_SHARE, 20, 100),
  },
  thresholds: {
    http_req_duration: ['p(95)<150', 'p(99)<300'],
    http_req_failed: ['rate<0.01'],
    checks: ['rate>0.99'],
  },
};

function request(method, path, status, validateBody, { body, token, stage = 'setup' } = {}) {
  const name = `${method} ${path}`;
  const headers = { Accept: 'application/json' };
  if (body !== undefined) headers['Content-Type'] = 'application/json';
  if (token) headers.Authorization = `Token ${token}`;

  const response = http.request(method, `${BASE_URL}${path}`, JSON.stringify(body), {
    headers,
    tags: { name, stage },
    responseCallback: http.expectedStatuses(status),
    timeout: '3s',
  });
  let payload = null;
  try {
    payload = response.json();
  } catch {
    // Transport failures and non-JSON responses are counted as failed checks.
  }
  const valid = check(payload, {
    [`${name} status ${status}`]: () => response.status === status,
    [`${name} valid JSON body`]: validateBody,
  }, { name, stage });
  return valid ? payload : null;
}

const positiveInt = (value) => Number.isSafeInteger(value) && value > 0;
const validRating = (rating) => (
  positiveInt(rating?.id) && positiveInt(rating?.pizza_id) &&
  Number.isInteger(rating?.stars) && rating.stars >= 1 && rating.stars <= 5
);
const randomInt = (min, max) => min + Math.floor(Math.random() * (max - min + 1));

export function setup() {
  const credentials = {
    username: `k6-${Date.now()}-${randomInt(100000, 999999)}`,
    password: `QuickPizza-${randomInt(10000000, 99999999)}`,
  };
  const registered = request('POST', '/api/users', 201,
    (user) => positiveInt(user?.id) && user.username === credentials.username,
    { body: credentials });
  if (!registered) fail('QuickPizza user registration failed');

  const login = request('POST', '/api/users/token/login', 200,
    (user) => typeof user?.token === 'string' && user.token.length > 0,
    { body: credentials });
  if (!login) fail('QuickPizza login failed');
  return { token: login.token };
}

function iterationStage() {
  const { startTime, iterationInTest } = exec.scenario;
  if (iterationInTest === 0) loadStartTime.add(startTime);
  const index = Math.floor((Date.now() - startTime) / (STEP_SECONDS * 1000));
  return String(Math.min(index + 1, TARGET_RPS.length));
}

export function read({ token }) {
  const stage = iterationStage();
  request('GET', '/api/quotes', 200,
    (data) => Array.isArray(data?.quotes) && data.quotes.length > 0 &&
      data.quotes.every((quote) => typeof quote === 'string' && quote.length > 0),
    { stage });
  request('GET', '/api/ratings', 200,
    (data) => Array.isArray(data?.ratings) && data.ratings.every(validRating),
    { token, stage });
}

export function write({ token }) {
  const stage = iterationStage();
  const pizza = request('POST', '/api/pizza', 200,
    (data) => positiveInt(data?.pizza?.id) && typeof data.pizza.name === 'string' &&
      Array.isArray(data.pizza.ingredients),
    {
      token,
      stage,
      body: {
        maxCaloriesPerSlice: randomInt(400, 1200),
        mustBeVegetarian: Math.random() < 0.5,
        minNumberOfToppings: 2,
        maxNumberOfToppings: randomInt(2, 6),
      },
    });
  if (!pizza) return;

  const body = { pizza_id: pizza.pizza.id, stars: randomInt(1, 5) };
  request('POST', '/api/ratings', 201,
    (rating) => validRating(rating) && rating.pizza_id === body.pizza_id && rating.stars === body.stars,
    { body, token, stage });
}
