CREATE OR REPLACE FUNCTION clear_prompt_audit() RETURNS trigger LANGUAGE plpgsql AS $$
BEGIN
    NEW.audit_safe := NULL;
    NEW.audit_reason := NULL;
    RETURN NEW;
END;
$$;

ALTER TABLE rules DROP COLUMN IF EXISTS audit_verdict;
ALTER TABLE skills DROP COLUMN IF EXISTS audit_verdict;
