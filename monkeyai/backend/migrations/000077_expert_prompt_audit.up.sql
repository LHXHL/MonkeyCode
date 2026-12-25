ALTER TABLE experts
    ADD COLUMN IF NOT EXISTS audit_verdict text CHECK (audit_verdict IN ('safe', 'suspicious', 'malicious')),
    ADD COLUMN IF NOT EXISTS audit_safe boolean,
    ADD COLUMN IF NOT EXISTS audit_reason text;

DROP TRIGGER IF EXISTS clear_prompt_audit ON experts;
CREATE TRIGGER clear_prompt_audit BEFORE UPDATE OF revision, name, description, prompt, enabled ON experts
    FOR EACH ROW EXECUTE FUNCTION clear_prompt_audit();
