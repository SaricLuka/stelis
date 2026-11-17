-- Initialize the current schema in an empty application database.
-- Run automatically by PostgreSQL during Docker Compose initialization.
\set ON_ERROR_STOP on
\getenv db_name STELIS_DATABASE_NAME
\getenv db_user STELIS_DATABASE_USER
\getenv db_password STELIS_DATABASE_PASSWORD

SELECT format('CREATE ROLE %I LOGIN', :'db_user')
WHERE NOT EXISTS (SELECT 1 FROM pg_roles WHERE rolname = :'db_user')
\gexec
ALTER ROLE :"db_user" WITH LOGIN PASSWORD :'db_password';

-- CREATE DATABASE must run outside a transaction.
SELECT format('CREATE DATABASE %I OWNER %I', :'db_name', :'db_user')
WHERE NOT EXISTS (SELECT 1 FROM pg_database WHERE datname = :'db_name')
\gexec

\connect :db_name

BEGIN;
SET LOCAL ROLE :"db_user";

CREATE OR REPLACE FUNCTION public.set_updated_at()
RETURNS trigger
LANGUAGE plpgsql
AS $$
BEGIN
    NEW.updated_at := clock_timestamp();
    RETURN NEW;
END;
$$;

-- Application roles, separate from PostgreSQL login roles.
CREATE TABLE IF NOT EXISTS public.role (
    id bigint GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    name text NOT NULL UNIQUE CHECK (char_length(btrim(name)) BETWEEN 3 AND 32),
    description text NOT NULL CHECK (char_length(btrim(description)) BETWEEN 1 AND 255),
    created_at timestamptz NOT NULL DEFAULT now(),
    updated_at timestamptz NOT NULL DEFAULT now()
);

CREATE OR REPLACE TRIGGER set_updated_at
    BEFORE UPDATE ON public.role
    FOR EACH ROW EXECUTE FUNCTION public.set_updated_at();

INSERT INTO public.role (name, description)
VALUES ('admin', 'Application administrator'),
       ('user', 'Standard application user')
ON CONFLICT (name) DO NOTHING;

CREATE TABLE IF NOT EXISTS public.users (
    id bigint GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    username text NOT NULL UNIQUE CHECK (char_length(btrim(username)) BETWEEN 3 AND 32),
    password_hash text NOT NULL CHECK (
        char_length(password_hash) = 60
        AND password_hash ~ '^[$]2[aby][$](0[4-9]|[12][0-9]|3[01])[$][./A-Za-z0-9]{53}$'
    ),
    role_id bigint NOT NULL REFERENCES public.role (id) ON DELETE RESTRICT,
    created_at timestamptz NOT NULL DEFAULT now(),
    updated_at timestamptz NOT NULL DEFAULT now()
);

CREATE OR REPLACE TRIGGER set_updated_at
    BEFORE UPDATE ON public.users
    FOR EACH ROW EXECUTE FUNCTION public.set_updated_at();

CREATE INDEX IF NOT EXISTS users_role_id_idx ON public.users (role_id);

-- Store only the SHA-256 hash of the random session token, never the token itself.
-- Authentication must reject expired sessions; logout deletes the session row.
CREATE TABLE IF NOT EXISTS public.sessions (
    id bigint GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    user_id bigint NOT NULL REFERENCES public.users (id) ON DELETE CASCADE,
    token_hash bytea NOT NULL UNIQUE CHECK (octet_length(token_hash) = 32),
    expires_at timestamptz NOT NULL,
    created_at timestamptz NOT NULL DEFAULT now(),
    updated_at timestamptz NOT NULL DEFAULT now(),
    CONSTRAINT sessions_expiry_after_creation CHECK (expires_at > created_at)
);

CREATE OR REPLACE TRIGGER set_updated_at
    BEFORE UPDATE ON public.sessions
    FOR EACH ROW EXECUTE FUNCTION public.set_updated_at();

CREATE INDEX IF NOT EXISTS sessions_user_id_idx ON public.sessions (user_id);
CREATE INDEX IF NOT EXISTS sessions_expires_at_idx ON public.sessions (expires_at);

-- Supported API formats; names identify the corresponding runtime adapters.
CREATE TABLE IF NOT EXISTS public.api_protocol (
    id bigint GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    name text NOT NULL UNIQUE CHECK (btrim(name) <> ''),
    created_at timestamptz NOT NULL DEFAULT now(),
    updated_at timestamptz NOT NULL DEFAULT now()
);

CREATE OR REPLACE TRIGGER set_updated_at
    BEFORE UPDATE ON public.api_protocol
    FOR EACH ROW EXECUTE FUNCTION public.set_updated_at();

INSERT INTO public.api_protocol (name)
VALUES ('openai'), ('anthropic'), ('gemini')
ON CONFLICT (name) DO NOTHING;

-- Provider presets for connection settings; runtime AI integrations are separate.
CREATE TABLE IF NOT EXISTS public.api_provider (
    id bigint GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    name text NOT NULL UNIQUE CHECK (btrim(name) <> ''),
    base_url text NOT NULL CHECK (btrim(base_url) <> ''),
    api_protocol_id bigint NOT NULL REFERENCES public.api_protocol (id) ON DELETE RESTRICT,
    created_at timestamptz NOT NULL DEFAULT now(),
    updated_at timestamptz NOT NULL DEFAULT now()
);

CREATE OR REPLACE TRIGGER set_updated_at
    BEFORE UPDATE ON public.api_provider
    FOR EACH ROW EXECUTE FUNCTION public.set_updated_at();

-- Reference endpoints:
-- https://developers.openai.com/api/reference/overview
-- https://platform.claude.com/docs/en/api/overview
-- https://ai.google.dev/api/models
-- Preserve administrator edits when setup is rerun.
INSERT INTO public.api_provider (name, base_url, api_protocol_id)
SELECT preset.name, preset.base_url, protocol.id
FROM (VALUES
    ('OpenAI', 'https://api.openai.com/v1', 'openai'),
    ('Anthropic', 'https://api.anthropic.com/v1', 'anthropic'),
    ('Google Gemini', 'https://generativelanguage.googleapis.com/v1beta', 'gemini')
) AS preset(name, base_url, protocol_name)
JOIN public.api_protocol protocol ON protocol.name = preset.protocol_name
ON CONFLICT (name) DO NOTHING;

CREATE INDEX IF NOT EXISTS api_provider_api_protocol_id_idx ON public.api_provider (api_protocol_id);

-- User-owned API connections must select a provider from the catalog.
-- Token encryption uses a password-derived key, never the stored password_hash.
-- Store a complete encoded encryption format (such as password-based JWE),
-- including algorithm identifiers, KDF settings, salt, nonce, and auth tag.
CREATE TABLE IF NOT EXISTS public.api (
    id bigint GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    user_id bigint NOT NULL REFERENCES public.users (id) ON DELETE CASCADE,
    api_provider_id bigint NOT NULL REFERENCES public.api_provider (id) ON DELETE RESTRICT,
    name text NOT NULL CHECK (btrim(name) <> ''),
    token_encrypted text CHECK (btrim(token_encrypted) <> ''),
    created_at timestamptz NOT NULL DEFAULT now(),
    updated_at timestamptz NOT NULL DEFAULT now(),
    CONSTRAINT api_id_user_id_key UNIQUE (id, user_id)
);

CREATE OR REPLACE TRIGGER set_updated_at
    BEFORE UPDATE ON public.api
    FOR EACH ROW EXECUTE FUNCTION public.set_updated_at();

CREATE INDEX IF NOT EXISTS api_user_id_idx ON public.api (user_id);
CREATE INDEX IF NOT EXISTS api_provider_id_idx ON public.api (api_provider_id);

-- A chat and its API connection must belong to the same user.
-- Deleting a connection deletes its chats and messages.
CREATE TABLE IF NOT EXISTS public.chat (
    id bigint GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    user_id bigint NOT NULL REFERENCES public.users (id) ON DELETE CASCADE,
    connection_id bigint NOT NULL,
    model text NOT NULL CHECK (model ~ '^[a-zA-Z0-9][a-zA-Z0-9._:/-]{0,199}$'),
    title text NOT NULL DEFAULT '' CHECK (char_length(title) <= 200),
    revision bigint NOT NULL DEFAULT 0,
    created_at timestamptz NOT NULL DEFAULT now(),
    updated_at timestamptz NOT NULL DEFAULT now(),
    FOREIGN KEY (connection_id, user_id) REFERENCES public.api (id, user_id) ON DELETE CASCADE
);

CREATE INDEX IF NOT EXISTS chat_user_id_idx ON public.chat(user_id, id DESC);
CREATE OR REPLACE TRIGGER set_updated_at
    BEFORE UPDATE ON public.chat
    FOR EACH ROW EXECUTE FUNCTION public.set_updated_at();

CREATE TABLE IF NOT EXISTS public.chat_message (
    id bigint GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    chat_id bigint NOT NULL REFERENCES public.chat (id) ON DELETE CASCADE,
    role text NOT NULL CHECK (role IN ('user', 'assistant')),
    content text NOT NULL CHECK (btrim(content) <> ''),
    created_at timestamptz NOT NULL DEFAULT now(),
    updated_at timestamptz NOT NULL DEFAULT now()
);

CREATE INDEX IF NOT EXISTS chat_message_chat_id_idx ON public.chat_message(chat_id, id);
CREATE OR REPLACE TRIGGER set_updated_at
    BEFORE UPDATE ON public.chat_message
    FOR EACH ROW EXECUTE FUNCTION public.set_updated_at();

COMMIT;
