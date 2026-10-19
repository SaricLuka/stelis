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
    created_at timestamptz NOT NULL DEFAULT now()
);

-- Also add the column when rerunning setup against an existing table.
ALTER TABLE public.role
    ADD COLUMN IF NOT EXISTS updated_at timestamptz NOT NULL DEFAULT now();

CREATE OR REPLACE TRIGGER set_updated_at
    BEFORE UPDATE ON public.role
    FOR EACH ROW EXECUTE FUNCTION public.set_updated_at();

CREATE TABLE IF NOT EXISTS public."user" (
    id bigint GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    username text NOT NULL UNIQUE CHECK (char_length(btrim(username)) BETWEEN 3 AND 32),
    password_hash text NOT NULL CHECK (
        char_length(password_hash) = 60
        AND password_hash ~ '^[$]2[aby][$](0[4-9]|[12][0-9]|3[01])[$][./A-Za-z0-9]{53}$'
    ),
    role_id bigint NOT NULL REFERENCES public.role (id) ON DELETE RESTRICT,
    created_at timestamptz NOT NULL DEFAULT now()
);

-- Also add the column when rerunning setup against an existing table.
ALTER TABLE public."user"
    ADD COLUMN IF NOT EXISTS updated_at timestamptz NOT NULL DEFAULT now();

CREATE OR REPLACE TRIGGER set_updated_at
    BEFORE UPDATE ON public."user"
    FOR EACH ROW EXECUTE FUNCTION public.set_updated_at();

CREATE INDEX IF NOT EXISTS user_role_id_idx ON public."user" (role_id);

-- Catalog of supported API providers. Populate as integrations are implemented.
CREATE TABLE IF NOT EXISTS public.api_provider (
    id bigint GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    name text NOT NULL UNIQUE CHECK (btrim(name) <> ''),
    base_url text NOT NULL CHECK (btrim(base_url) <> ''),
    created_at timestamptz NOT NULL DEFAULT now()
);

-- Also add the column when rerunning setup against an existing table.
ALTER TABLE public.api_provider
    ADD COLUMN IF NOT EXISTS updated_at timestamptz NOT NULL DEFAULT now();

CREATE OR REPLACE TRIGGER set_updated_at
    BEFORE UPDATE ON public.api_provider
    FOR EACH ROW EXECUTE FUNCTION public.set_updated_at();

-- User-owned API connections; custom connections have no catalog provider.
CREATE TABLE IF NOT EXISTS public.api (
    id bigint GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    user_id bigint NOT NULL REFERENCES public."user" (id) ON DELETE CASCADE,
    api_provider_id bigint REFERENCES public.api_provider (id) ON DELETE RESTRICT,
    name text NOT NULL CHECK (btrim(name) <> ''),
    base_url text CHECK (base_url IS NULL OR btrim(base_url) <> ''),
    created_at timestamptz NOT NULL DEFAULT now(),
    CONSTRAINT custom_api_requires_base_url CHECK (
        api_provider_id IS NOT NULL OR base_url IS NOT NULL
    )
);

-- Also add the column when rerunning setup against an existing table.
ALTER TABLE public.api
    ADD COLUMN IF NOT EXISTS updated_at timestamptz NOT NULL DEFAULT now();

CREATE OR REPLACE TRIGGER set_updated_at
    BEFORE UPDATE ON public.api
    FOR EACH ROW EXECUTE FUNCTION public.set_updated_at();

CREATE INDEX IF NOT EXISTS api_user_id_idx ON public.api (user_id);
CREATE INDEX IF NOT EXISTS api_provider_id_idx ON public.api (api_provider_id);

COMMIT;
