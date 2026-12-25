ALTER TABLE rules ADD COLUMN IF NOT EXISTS audit_verdict text
    CHECK (audit_verdict IN ('safe', 'suspicious', 'malicious'));
ALTER TABLE skills ADD COLUMN IF NOT EXISTS audit_verdict text
    CHECK (audit_verdict IN ('safe', 'suspicious', 'malicious'));

-- 旧版只标记了风险，不能据此推断恶意。重复执行时保留新的三级结论。
UPDATE rules SET audit_verdict = CASE WHEN audit_safe THEN 'safe' ELSE 'suspicious' END
WHERE audit_verdict IS NULL AND audit_safe IS NOT NULL;
UPDATE skills SET audit_verdict = CASE WHEN audit_safe THEN 'safe' ELSE 'suspicious' END
WHERE audit_verdict IS NULL AND audit_safe IS NOT NULL;

CREATE OR REPLACE FUNCTION clear_prompt_audit() RETURNS trigger LANGUAGE plpgsql AS $$
BEGIN
    NEW.audit_verdict := NULL;
    NEW.audit_safe := NULL;
    NEW.audit_reason := NULL;
    RETURN NEW;
END;
$$;
