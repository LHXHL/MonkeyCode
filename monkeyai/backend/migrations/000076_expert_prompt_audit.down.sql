DROP TRIGGER IF EXISTS clear_prompt_audit ON experts;
ALTER TABLE experts
    DROP COLUMN IF EXISTS audit_verdict,
    DROP COLUMN IF EXISTS audit_safe,
    DROP COLUMN IF EXISTS audit_reason;
