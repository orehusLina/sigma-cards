/**
 * SigmaCards — k6 load test
 *
 * Prerequisites:
 *   docker compose up -d --build
 *   psql "postgresql://sigma:sigma@localhost:5432/sigmacards" \
 *        -f loadtests/seed.sql
 *
 * Run (from repo root):
 *   k6 run --summary-export loadtests/results/stages-summary.json \
 *          loadtests/load.js
 *
 * Environment variables:
 *   BASE_URL     — API base URL (default: http://localhost:8080)
 *   USER_COUNT   — number of pre-seeded users (default: 100)
 *   USER_PASS    — shared password for all test users (default: loadtest1234)
 */

import http from 'k6/http';
import { check, sleep } from 'k6';
import { Rate, Trend } from 'k6/metrics';

const errorRate     = new Rate('errors');
const reviewLatency = new Trend('review_latency');

export const options = {
  stages: [
    { duration: '1m', target: 50   },  // разогрев / connection-pool warm-up
    { duration: '3m', target: 200  },  // базовая нагрузка (NFR-1: ≥500 RPS, P95 < 200 ms)
    { duration: '1m', target: 500  },  // пиковая нагрузка
    { duration: '1m', target: 800  },  // стресс
    { duration: '1m', target: 1000 },  // насыщение / поиск точки деградации
    { duration: '1m', target: 0    },  // спад / recovery
  ],
  thresholds: {
    http_req_duration: ['p(95)<200'],  // NFR-1
    errors:            ['rate<0.01'],
  },
};

const BASE       = __ENV.BASE_URL   || 'http://localhost:8080';
const USER_COUNT = parseInt(__ENV.USER_COUNT || '100', 10);
const USER_PASS  = __ENV.USER_PASS  || 'loadtest1234';

/**
 * setup() вызывается один раз перед стартом теста.
 * Логинимся от имени всех тестовых пользователей и возвращаем пул токенов.
 * Каждый VU выберет свой токен по индексу (__VU - 1) % tokens.length,
 * чтобы разные VU работали с разными user_cards и не создавали version-конфликты.
 */
export function setup() {
  const tokens = [];
  for (let i = 1; i <= USER_COUNT; i++) {
    const email = `loadtest${String(i).padStart(2, '0')}@sigmacards.local`;
    const res = http.post(
      `${BASE}/api/v1/auth/login`,
      JSON.stringify({ email, password: USER_PASS }),
      { headers: { 'Content-Type': 'application/json' } },
    );
    if (res.status === 200) {
      tokens.push(res.json('access_token'));
    } else {
      console.warn(`Login failed for ${email}: ${res.status}`);
    }
  }
  console.log(`Logged in ${tokens.length}/${USER_COUNT} users`);
  return { tokens };
}

export default function (data) {
  // Каждый виртуальный пользователь получает свой токен из пула.
  // При max_VU > USER_COUNT несколько VU делят одного пользователя,
  // что может порождать 409 (version conflict) на POST /study/reviews —
  // это ожидаемое поведение оптимистичной блокировки.
  const token = data.tokens[(__VU - 1) % data.tokens.length];
  const headers = {
    'Authorization': `Bearer ${token}`,
    'Content-Type':  'application/json',
  };

  // ── 1. GET /decks — read-heavy, без вычислений ─────────────────────────────
  const decks = http.get(`${BASE}/api/v1/decks`, { headers });
  check(decks, { 'decks 200': (r) => r.status === 200 });
  errorRate.add(decks.status !== 200);

  // ── 2. GET /study/queue — read-heavy, фильтрация по next_review ────────────
  const due = http.get(`${BASE}/api/v1/study/queue`, { headers });
  check(due, { 'queue 200': (r) => r.status === 200 });
  errorRate.add(due.status !== 200);

  // ── 3. POST /study/reviews — write + FSRS-вычисления ──────────────────────
  const cards = due.json() || [];
  if (cards.length > 0) {
    // Случайная карточка из первых 5 позиций уменьшает коллизии
    // версий между VU, работающими с одним пользователем.
    const idx  = Math.floor(Math.random() * Math.min(cards.length, 5));
    const card = cards[idx];

    // Idempotency-Key уникален по (VU, iteration, card),
    // чтобы идемпотентный middleware различал разные карточки.
    const idempotencyKey = `lt-${__VU}-${__ITER}-${card.user_card_id}`;
    const r = http.post(
      `${BASE}/api/v1/study/reviews`,
      JSON.stringify({
        user_card_id: card.user_card_id,
        rating:       3,        // Good
        duration_ms:  4200,
        version:      card.version,
      }),
      { headers: { ...headers, 'Idempotency-Key': idempotencyKey } },
    );
    // 409 = version conflict при параллельной работе нескольких VU
    // с одним пользователем — ожидаемое поведение, не считается ошибкой.
    check(r, { 'review ok': (r) => r.status === 200 || r.status === 409 });
    errorRate.add(r.status !== 200 && r.status !== 409);
    if (r.status === 200) {
      reviewLatency.add(r.timings.duration);
    }
  }

  sleep(0.5);
}
