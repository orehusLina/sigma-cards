-- Drop trigger and function first (before the table they reference)
DROP TRIGGER  IF EXISTS flashcards_search_vector_trigger ON flashcards;
DROP FUNCTION IF EXISTS flashcards_search_vector_update();

-- Drop tables in reverse dependency order
DROP TABLE IF EXISTS images            CASCADE;
DROP TABLE IF EXISTS generation_cards  CASCADE;
DROP TABLE IF EXISTS generations       CASCADE;
DROP TABLE IF EXISTS review_logs       CASCADE;
DROP TABLE IF EXISTS user_cards        CASCADE;
DROP TABLE IF EXISTS flashcards        CASCADE;
DROP TABLE IF EXISTS decks             CASCADE;
DROP TABLE IF EXISTS refresh_sessions  CASCADE;
DROP TABLE IF EXISTS users             CASCADE;

-- Extensions (comment out if shared with other databases)
-- DROP EXTENSION IF EXISTS pg_trgm;
-- DROP EXTENSION IF EXISTS pgcrypto;
