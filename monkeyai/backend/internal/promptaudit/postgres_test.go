package promptaudit

import (
	"context"
	"crypto/rand"
	"github.com/chaitin/MonkeyCode/monkeyai/backend/internal/promptaudit/sqlc"
	"github.com/jackc/pgx/v5"
	"os"
	"strings"
	"testing"
)

// Keep all DDL and writes in an isolated schema inside a rolled-back transaction.
func TestPostgresVerdictLifecycle(t *testing.T) {
	dsn := os.Getenv("MONKEYAI_TEST_DATABASE_URL")
	if dsn == "" {
		t.Skip("设置 MONKEYAI_TEST_DATABASE_URL 验证真实数据库")
	}
	ctx := t.Context()
	conn, err := pgx.Connect(ctx, dsn)
	if err != nil {
		t.Fatal(err)
	}
	defer conn.Close(context.Background())
	tx, err := conn.Begin(ctx)
	if err != nil {
		t.Fatal(err)
	}
	defer tx.Rollback(context.Background())
	exec := func(sql string) {
		t.Helper()
		if _, err := tx.Exec(ctx, sql); err != nil {
			t.Fatal(err)
		}
	}
	schema := pgx.Identifier{"audit_test_" + strings.ToLower(rand.Text())}.Sanitize()
	exec("CREATE SCHEMA " + schema)
	exec("SET LOCAL search_path TO " + schema)
	exec("CREATE TABLE rules(id uuid primary key, revision bigint, name text, description text, content text, enabled boolean,deleted_at timestamptz);CREATE TABLE skills(LIKE rules INCLUDING ALL,package_sha256 text,package_s3_key text)")
	exec("CREATE TABLE experts(LIKE rules INCLUDING ALL, prompt text NOT NULL)")
	migrate := func(name string) {
		b, e := os.ReadFile("../../migrations/" + name + ".sql")
		if e != nil {
			t.Fatal(e)
		}
		exec(string(b))
	}
	migrate("000069_prompt_audit.up")
	exec("INSERT INTO rules(id,revision,audit_safe) VALUES ('" + testID + "',1,true)")
	exec("INSERT INTO skills(id,revision,audit_safe,audit_reason) VALUES ('" + testID + "',1,false,'旧风险')")
	migrate("000075_prompt_audit_verdict.up")
	exec("INSERT INTO experts(id,revision,prompt) VALUES ('" + testID + "',1,'专家提示词')")
	migrate("000076_expert_prompt_audit.up")
	db := sqlc.New(tx)
	if row, e := db.ExpertPrompt(ctx, testID); e != nil || row.Revision != 1 || row.Prompt != "专家提示词" {
		t.Fatalf("读取专家正文失败：%v", e)
	}
	reason := "可能披露敏感信息"
	for _, table := range []string{"rules", "skills", "experts"} {
		check := func(want, reason string) {
			t.Helper()
			var safe *bool
			var level, why *string
			if err := tx.QueryRow(ctx, "SELECT audit_verdict,audit_safe,audit_reason FROM "+table).Scan(&level, &safe, &why); err != nil {
				t.Fatal(err)
			}
			if want == "" {
				if level != nil || safe != nil || why != nil {
					t.Fatalf("%s 修改后仍有旧结论", table)
				}
				return
			}
			if level == nil || *level != want || safe == nil || *safe != (want == "safe") ||
				(reason == "" && why != nil) || (reason != "" && (why == nil || *why != reason)) {
				t.Fatalf("%s 期望结论 %s 及相符的兼容字段和原因", table, want)
			}
		}
		switch table {
		case "rules":
			check("safe", "")
		case "skills":
			check("suspicious", "旧风险")
		case "experts":
			check("", "")
		}
		save := func(level string, why *string, wantRows int64) {
			t.Helper()
			var n int64
			switch table {
			case "rules":
				n, err = db.SaveRuleAudit(ctx, sqlc.SaveRuleAuditParams{ID: testID, Revision: 1, Reason: why, Verdict: level})
			case "skills":
				n, err = db.SaveSkillAudit(ctx, sqlc.SaveSkillAuditParams{ID: testID, Revision: 1, Reason: why, Verdict: level})
			case "experts":
				n, err = db.SaveExpertAudit(ctx, sqlc.SaveExpertAuditParams{ID: testID, Revision: 1, Reason: why, Verdict: level})
			}
			if err != nil || n != wantRows {
				t.Fatal(table, n, err)
			}
		}
		save("suspicious", &reason, 1)
		check("suspicious", reason)
		save("safe", nil, 1)
		check("safe", "")
		save("malicious", &reason, 1)
		migrate("000075_prompt_audit_verdict.up")
		migrate("000076_expert_prompt_audit.up")
		check("malicious", reason)
		if table == "experts" {
			exec("UPDATE experts SET prompt='改写提示词'")
			check("", "")
			save("safe", nil, 1)
		}
		exec("UPDATE " + table + " SET revision=revision+1,description='修改'")
		check("", "")
		save("safe", nil, 0)
		check("", "")
	}
	migrate("000076_expert_prompt_audit.down")
	exec("UPDATE experts SET prompt='迁移回滚'")
	migrate("000075_prompt_audit_verdict.down")
	exec("UPDATE rules SET revision=revision+1; UPDATE skills SET revision=revision+1")
	migrate("000069_prompt_audit.down")
}
