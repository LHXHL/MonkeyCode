-- name: RulePrompt :one
SELECT content, revision FROM rules WHERE id = $1 AND deleted_at IS NULL;

-- name: ExpertPrompt :one
SELECT prompt, revision FROM experts WHERE id = $1 AND deleted_at IS NULL;

-- name: SaveRuleAudit :execrows
UPDATE rules SET audit_verdict = sqlc.arg(verdict)::text,
    audit_safe = (sqlc.arg(verdict)::text = 'safe'), audit_reason = sqlc.narg(reason)::text
WHERE id = sqlc.arg(id) AND revision = sqlc.arg(revision) AND deleted_at IS NULL;

-- name: SaveSkillAudit :execrows
UPDATE skills SET audit_verdict = sqlc.arg(verdict)::text,
    audit_safe = (sqlc.arg(verdict)::text = 'safe'), audit_reason = sqlc.narg(reason)::text
WHERE id = sqlc.arg(id) AND revision = sqlc.arg(revision) AND deleted_at IS NULL;

-- name: SaveExpertAudit :execrows
UPDATE experts SET audit_verdict = sqlc.arg(verdict)::text,
    audit_safe = (sqlc.arg(verdict)::text = 'safe'), audit_reason = sqlc.narg(reason)::text
WHERE id = sqlc.arg(id) AND revision = sqlc.arg(revision) AND deleted_at IS NULL;
