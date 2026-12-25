package promptaudit

import (
	"bytes"
	"context"
	"encoding/json"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/chaitin/MonkeyCode/monkeyai/backend/internal/promptaudit/sqlc"
	"github.com/chaitin/MonkeyCode/monkeyai/backend/internal/web"
	"github.com/chaitin/MonkeyCode/monkeyai/backend/logging"
	"github.com/go-chi/chi/v5"
	"github.com/jackc/pgx/v5/pgconn"
)

const testID = "bcebd40e-52d3-4b23-ab2e-bf072a243c77"
const modelID = "36c58784-73dc-494b-895a-65919513f53d"

type fixture struct {
	owner         string
	calls, writes int
	result        string
	err           error
	saveErr       error
	level         string
	reason        *string
	revision      int64
	stale         bool
}

func (f *fixture) RulePrompt(context.Context, string) (sqlc.RulePromptRow, error) {
	return sqlc.RulePromptRow{Content: "规则正文", Revision: 3}, nil
}
func (f *fixture) ExpertPrompt(context.Context, string) (sqlc.ExpertPromptRow, error) {
	return sqlc.ExpertPromptRow{Prompt: "专家提示词", Revision: 12}, nil
}
func (f *fixture) AuditPrompt(context.Context, string) (string, int64, error) {
	return "技能正文", 7, nil
}
func (f *fixture) SaveRuleAudit(_ context.Context, p sqlc.SaveRuleAuditParams) (int64, error) {
	return f.save("rule", p.Verdict, p.Reason, p.Revision)
}
func (f *fixture) SaveSkillAudit(_ context.Context, p sqlc.SaveSkillAuditParams) (int64, error) {
	return f.save("skill", p.Verdict, p.Reason, p.Revision)
}
func (f *fixture) SaveExpertAudit(_ context.Context, p sqlc.SaveExpertAuditParams) (int64, error) {
	return f.save("expert", p.Verdict, p.Reason, p.Revision)
}
func (f *fixture) save(owner, level string, reason *string, revision int64) (int64, error) {
	if f.stale {
		return 0, nil
	}
	f.owner, f.level, f.reason, f.revision = owner, level, reason, revision
	f.writes++
	return 1, f.saveErr
}
func (f *fixture) AuditText(_ context.Context, id, system, prompt string) (string, error) {
	if id != modelID || system == "" {
		panic("未使用指定模型或缺少审计指令")
	}
	f.calls++
	return f.result, f.err
}
func TestAuditEndpoint(t *testing.T) {
	f := &fixture{}
	router := chi.NewRouter()
	(&Service{f, f, f}).RegisterAdmin(router)
	send := func(payload map[string]any, status int) string {
		t.Helper()
		data, _ := json.Marshal(payload)
		w := httptest.NewRecorder()
		router.ServeHTTP(w, httptest.NewRequest("POST", "/prompt-audits", strings.NewReader(string(data))))
		if w.Code != status {
			t.Fatalf("status=%d, body=%s", w.Code, w.Body)
		}
		return w.Body.String()
	}
	in := map[string]any{"model_id": modelID, "rule_id": testID, "prompt": "规则正文"}
	check := func(level string, safe bool, reason string) {
		t.Helper()
		var got struct {
			Verdict string
			Safe    *bool
			Reason  *string
		}
		body := send(in, 200)
		if err := json.Unmarshal([]byte(body), &got); err != nil || got.Verdict != level || got.Safe == nil || *got.Safe != safe || f.level != level {
			t.Fatalf("结论或兼容字段不符：%s", body)
		}
		for _, value := range []*string{got.Reason, f.reason} {
			if safe && value != nil || !safe && (value == nil || *value != reason) {
				t.Fatalf("响应或保存的原因不符合预期：%s", body)
			}
		}
	}
	f.result = `{"verdict":"safe","reason":null}`
	check("safe", true, "")
	if f.owner != "rule" || f.revision != 3 {
		t.Fatal(f)
	}
	in["skill_id"] = testID
	send(in, 400)
	in["skill_id"] = nil
	send(in, 400)
	in["skill_id"] = testID
	delete(in, "rule_id")
	send(in, 409)
	in["prompt"] = "技能正文"
	f.result = `{"verdict":"suspicious","reason":" 请核对文件接收方 "}`
	check("suspicious", false, "请核对文件接收方")
	if f.owner != "skill" || f.revision != 7 {
		t.Fatal(f)
	}
	f.result = `{"verdict":"malicious","reason":"明确要求窃取凭据"}`
	check("malicious", false, "明确要求窃取凭据")
	f.stale = true
	if !strings.Contains(send(in, 409), "audit_prompt_changed") {
		t.Fatal("资源变更后未返回版本冲突")
	}
	f.stale = false
	f.result = `{"verdict":"suspicious"}`
	send(in, 502)
	f.err = &web.Error{Status: 504, Code: "audit_timeout"}
	if !strings.Contains(send(in, 504), "audit_timeout") {
		t.Fatal("缺少超时错误码")
	}
	if f.writes != 3 || f.calls != 6 {
		t.Fatalf("calls=%d writes=%d", f.calls, f.writes)
	}
	delete(in, "skill_id")
	send(in, 400)
	in["rule_id"] = "not-id"
	send(in, 400)
	in["rule_id"] = testID
	delete(in, "model_id")
	send(in, 400)
}
func TestExpertAudit(t *testing.T) {
	f := &fixture{result: `{"verdict":"suspicious","reason":"需核实授权范围"}`}
	s := &Service{f, f, f}
	in := map[string]any{"model_id": modelID, "expert_id": testID, "prompt": "专家提示词"}
	send := func(status int) string {
		t.Helper()
		data, err := json.Marshal(in)
		if err != nil {
			t.Fatal(err)
		}
		w := httptest.NewRecorder()
		s.create(w, httptest.NewRequest(http.MethodPost, "/prompt-audits", bytes.NewReader(data)))
		if w.Code != status {
			t.Fatalf("status=%d, body=%s", w.Code, w.Body)
		}
		return w.Body.String()
	}
	for _, field := range []string{"skill_id", "rule_id"} {
		in[field] = testID
		send(400)
		in[field] = nil
		send(400)
		delete(in, field)
	}
	in["prompt"] = "旧版本专家提示词"
	send(409)
	if f.calls != 0 || f.writes != 0 {
		t.Fatal("无效请求不应送审或写入")
	}
	in["prompt"] = "专家提示词"
	send(200)
	if f.owner != "expert" || f.revision != 12 || f.level != "suspicious" || f.reason == nil || *f.reason != "需核实授权范围" {
		t.Fatal("专家扫描结果或保存版本错误")
	}
	f.stale = true
	if !strings.Contains(send(409), "audit_prompt_changed") || f.calls != 2 || f.writes != 1 {
		t.Fatal("编辑专家后不应保存过期扫描结果")
	}
}

func TestAuditSaveFailureLogsCause(t *testing.T) {
	const path = "/api/admin/v1/prompt-audits"
	for _, tc := range []struct{ field, prompt string }{
		{"rule_id", "规则正文"}, {"skill_id", "技能正文"}, {"expert_id", "专家提示词"},
	} {
		t.Run(tc.field, func(t *testing.T) {
			var logs bytes.Buffer
			logger := logging.New(&logs, slog.LevelWarn)
			cause := &pgconn.PgError{Code: "42703", Message: "column audit_safe does not exist", Detail: "private-row"}
			f := &fixture{result: `{"verdict":"suspicious","reason":"private-verdict"}`, saveErr: cause}
			s := &Service{f, f, f}
			body, err := json.Marshal(map[string]string{"model_id": modelID, tc.field: testID, "prompt": tc.prompt})
			if err != nil {
				t.Fatal(err)
			}
			w := httptest.NewRecorder()
			web.New(logger).Middleware(http.HandlerFunc(s.create)).ServeHTTP(w, httptest.NewRequest(http.MethodPost, path, bytes.NewReader(body)))
			if w.Code != 500 || !strings.Contains(w.Body.String(), `"code":"internal_error"`) || strings.Contains(w.Body.String(), "audit_safe") || strings.Contains(w.Body.String(), cause.Code) {
				t.Fatalf("客户端响应泄露内部信息或状态改变：%d %s", w.Code, w.Body.String())
			}
			if strings.Contains(logs.String(), tc.prompt) || strings.Contains(logs.String(), "private-") {
				t.Fatal("日志包含提示词、审核结果或数据库行详情")
			}
			var row map[string]any
			if err := json.NewDecoder(bytes.NewReader(logs.Bytes())).Decode(&row); err != nil {
				t.Fatal(err)
			}
			if row["level"] != "ERROR" || row["error_code"] != nil || row["error_type"] != nil || row["sqlstate"] != cause.Code || row["error"] != cause.Error() || row["error_message"] != nil {
				t.Fatalf("审核保存失败丢失原始数据库错误：%v", row)
			}
			if row["phase"] != "save_verdict" || row[tc.field] != testID || row["model_id"] != modelID || row["path"] != path || row["request_id"] != w.Header().Get("X-Request-ID") || row["trace_id"] == nil {
				t.Fatalf("缺少审核阶段或请求关联：%v", row)
			}
		})
	}
}

func TestAuditVerdictFailureLogsCause(t *testing.T) {
	for _, tc := range []struct{ result, cause string }{
		{`{"verdict":"private-result"}`, "缺少有效的 verdict"},
		{`{"verdict":"suspicious"}`, "缺少风险说明"},
		{`{"verdict":"safe","private-result":true}`, "未定义字段"},
	} {
		var logs bytes.Buffer
		f := &fixture{result: tc.result}
		s := &Service{f, f, f}
		h := web.New(logging.New(&logs, slog.LevelWarn)).Middleware(http.HandlerFunc(s.create))
		body, err := json.Marshal(map[string]string{"model_id": modelID, "rule_id": testID, "prompt": "规则正文"})
		if err != nil {
			t.Fatal(err)
		}
		w := httptest.NewRecorder()
		h.ServeHTTP(w, httptest.NewRequest("POST", "/prompt-audits", bytes.NewReader(body)))
		if w.Code != 502 || f.writes != 0 || !strings.Contains(w.Body.String(), "audit_invalid_result") || strings.Contains(w.Body.String(), tc.cause) {
			t.Fatalf("审核结果处理异常：%d %s", w.Code, w.Body.String())
		}
		if !strings.Contains(logs.String(), tc.cause) || !strings.Contains(logs.String(), "parse_verdict") || strings.Contains(logs.String(), "private-result") || strings.Contains(logs.String(), "规则正文") {
			t.Fatalf("日志应说明解析失败原因但不输出正文：%s", logs.String())
		}
	}
}

func TestRejectUntrustedVerdicts(t *testing.T) {
	for _, v := range []string{
		`{}`, `{"safe":true,"reason":null}`, `{"verdict":null,"reason":null}`, `{"verdict":true,"reason":null}`,
		`{"verdict":"unknown","reason":"a"}`, `{"verdict":"safe","verdict":"malicious","reason":"a"}`,
		`{"verdict":"safe"}`, `{"verdict":"safe","reason":"reason"}`, `{"verdict":"suspicious","reason":" "}`,
		`{"verdict":"malicious","reason":null}`, `{"verdict":"malicious","reason":"bad\u0000"}`,
		`{"verdict":"suspicious","reason":"` + strings.Repeat("长", 2001) + `"}`,
		`{"verdict":"safe","reason":null} {}`, `{"verdict":"safe","reason":null,"extra":1}`, "拒绝回答",
	} {
		if _, err := parseVerdict(v); err == nil {
			t.Errorf("unexpected verdict: %q", v)
		}
	}
}
