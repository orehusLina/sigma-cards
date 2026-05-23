-- =============================================================================
--  SigmaCards — load-test seed
--
--  Создаёт 100 тестовых пользователей, по 5 колод на каждого,
--  по 50 карточек в каждой колоде (итого: 500 колод, 25 000 карточек).
--  У 30 % карточек next_review установлен в прошлое → сразу в очереди.
--
--  Запуск:
--    psql "postgresql://sigma:sigma@localhost:5432/sigmacards" \
--         -f loadtests/seed.sql
--
--  Учётные данные пользователей:
--    email:    loadtest01@sigmacards.local … loadtest100@sigmacards.local
--    password: loadtest1234
--    (bcrypt hash cost=12, одинаковый для всех — тестовая среда)
-- =============================================================================

BEGIN;

-- ── 100 тестовых пользователей ───────────────────────────────────────────────
INSERT INTO users (id, username, email, password_hash)
SELECT
  gen_random_uuid(),
  'loadtest' || lpad(n::text, 2, '0'),
  'loadtest' || lpad(n::text, 2, '0') || '@sigmacards.local',
  '$2a$12$LQv3c1yqBWVHxkd0LHAkCOYz6TtxMQJqhN8/LewdBPj0GCxrIRFN6'
  -- password: loadtest1234
FROM generate_series(1, 100) AS n
ON CONFLICT DO NOTHING;

-- ── 5 колод на каждого пользователя ─────────────────────────────────────────
INSERT INTO decks (id, user_id, title, version)
SELECT
  gen_random_uuid(),
  u.id,
  'Load Deck ' || d,
  1
FROM users u
CROSS JOIN generate_series(1, 5) AS d
WHERE u.email LIKE 'loadtest%@sigmacards.local'
ON CONFLICT DO NOTHING;

-- ── 50 карточек в каждой колоде ─────────────────────────────────────────────
INSERT INTO flashcards (id, deck_id, content, position)
SELECT
  gen_random_uuid(),
  d.id,
  jsonb_build_object(
    'front', jsonb_build_array(
      jsonb_build_object('id', gen_random_uuid()::text, 'type', 'text',
                         'content', 'Q' || c)
    ),
    'back', jsonb_build_array(
      jsonb_build_object('id', gen_random_uuid()::text, 'type', 'text',
                         'content', 'A' || c)
    )
  ),
  c
FROM decks d
CROSS JOIN generate_series(1, 50) AS c
WHERE d.user_id IN (
    SELECT id FROM users WHERE email LIKE 'loadtest%@sigmacards.local'
)
ON CONFLICT DO NOTHING;

-- ── user_cards: 30 % карточек просрочены, 70 % с next_review через неделю ────
INSERT INTO user_cards (id, user_id, card_id, state, stability, difficulty,
                        reps, lapses, next_review, last_review, version)
SELECT
  gen_random_uuid(),
  d.user_id,
  f.id,
  0,    -- New
  0.0,
  5.0,
  0, 0,
  CASE WHEN random() < 0.30
    THEN now() - interval '1 day'   -- просрочена → в очереди
    ELSE now() + interval '7 days'  -- не просрочена → не в очереди
  END,
  NULL,
  1
FROM flashcards f
JOIN decks d ON f.deck_id = d.id
WHERE d.user_id IN (
    SELECT id FROM users WHERE email LIKE 'loadtest%@sigmacards.local'
)
ON CONFLICT (user_id, card_id) DO NOTHING;

COMMIT;

-- Итог: 100 пользователей × 5 колод × 50 карточек = 25 000 карточек;
--       ~7 500 записей user_cards с next_review в прошлом.
