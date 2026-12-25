export type AuditVerdict = "safe" | "suspicious" | "malicious"
export type AuditResult =
  { outcome: "safe" } | { outcome: "suspicious" | "malicious"; reason: string }

// 旧版的风险标记不能作为恶意证据。
function toVerdict(value: unknown, safe: unknown): AuditVerdict | null {
  if (value == null) {
    if (safe === true) return "safe"
    if (safe === false) return "suspicious"
  }
  return value === "safe" || value === "suspicious" || value === "malicious"
    ? value
    : null
}

export function storedVerdict(resource: {
  audit_verdict?: AuditVerdict | null
  audit_safe?: boolean | null
}) {
  return toVerdict(resource.audit_verdict, resource.audit_safe)
}

export function parseAuditResult(response: {
  verdict?: unknown
  safe?: unknown
  reason?: unknown
}): AuditResult | null {
  const outcome = toVerdict(response?.verdict, response?.safe)
  if (!outcome) return null
  if (outcome === "safe") {
    return response.reason === null ? { outcome } : null
  }
  const reason =
    typeof response.reason === "string" ? response.reason.trim() : ""
  return reason ? { outcome, reason } : null
}
