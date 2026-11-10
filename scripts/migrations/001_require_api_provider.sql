-- Run against the application database. Existing custom URLs need manual mapping
-- to catalog providers before this migration can remove the override column.
\set ON_ERROR_STOP on
BEGIN;
LOCK TABLE public.api IN ACCESS EXCLUSIVE MODE;
DO $$
BEGIN
    IF EXISTS (SELECT 1 FROM public.api WHERE api_provider_id IS NULL) THEN
        RAISE EXCEPTION 'Assign existing custom connections to catalog providers before migrating';
    END IF;
    IF EXISTS (
        SELECT 1 FROM information_schema.columns
        WHERE table_schema = 'public' AND table_name = 'api' AND column_name = 'base_url'
    ) THEN
        IF EXISTS (SELECT 1 FROM public.api WHERE base_url IS NOT NULL) THEN
            RAISE EXCEPTION 'Move connection URL overrides into catalog providers and clear base_url before migrating';
        END IF;
    END IF;
END;
$$;
ALTER TABLE public.api ALTER COLUMN api_provider_id SET NOT NULL;
ALTER TABLE public.api DROP CONSTRAINT IF EXISTS custom_api_requires_base_url;
ALTER TABLE public.api DROP COLUMN IF EXISTS base_url;
COMMIT;
