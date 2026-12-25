import assert from "node:assert/strict"
import test from "node:test"

import { parseAuditResult, storedVerdict } from "../src/lib/scan-verdict.ts"

test("扫描回执与资源卡片使用同一三级判定，旧风险不升级为恶意", () => {
  for (const verdict of ["safe", "suspicious", "malicious"]) {
    const safe = verdict === "safe"
    const reason = safe ? null : "需要说明的具体行为"
    const result = parseAuditResult({ verdict, safe, reason })
    assert.deepEqual(
      result,
      safe ? { outcome: verdict } : { outcome: verdict, reason }
    )
    assert.equal(
      storedVerdict({ audit_verdict: verdict, audit_safe: safe }),
      verdict
    )
  }
  assert.equal(storedVerdict({ audit_safe: false }), "suspicious")
  assert.equal(storedVerdict({ audit_safe: true }), "safe")
  assert.equal(storedVerdict({ audit_verdict: null, audit_safe: null }), null)
  assert.equal(
    parseAuditResult({ safe: false, reason: "旧风险" }).outcome,
    "suspicious"
  )
})

test("未知判定和缺失原因不能被显示为有效结论", () => {
  for (const invalid of [
    { verdict: "other", safe: true, reason: null },
    { verdict: "safe", reason: "异常" },
    { verdict: "suspicious", reason: "  " },
    { verdict: "malicious", reason: null },
    { safe: false },
  ]) {
    assert.equal(parseAuditResult(invalid), null)
  }
})
