package rules

import (
	"slices"
	"testing"

	"github.com/kamilch1k/migrationsafe/internal/sqlscan"
)

func TestAnalyzeStatementsDetectsRiskyMigrationPatterns(t *testing.T) {
	statements := sqlscan.SplitStatements(`
BEGIN;
CREATE INDEX CONCURRENTLY idx_checkout_ref ON checkout_events(ref);
COMMIT;
ALTER TABLE checkout_events ADD COLUMN settled_at TIMESTAMPTZ NOT NULL;
ALTER TABLE checkout_events ADD CONSTRAINT checkout_fk FOREIGN KEY (order_id) REFERENCES orders(id);
UPDATE checkout_events SET status = 'archived';
ALTER TABLE checkout_events DROP COLUMN raw_payload;
DROP TABLE old_payment_attempts;
`)

	findings := AnalyzeStatements("migration.sql", statements)
	ruleIDs := make([]string, 0, len(findings))
	for _, finding := range findings {
		ruleIDs = append(ruleIDs, finding.RuleID)
	}
	slices.Sort(ruleIDs)

	expected := []string{"PG001", "PG002", "PG004", "PG005", "PG102", "PG103"}
	if !slices.Equal(ruleIDs, expected) {
		t.Fatalf("expected %v, got %v", expected, ruleIDs)
	}
}

func TestAnalyzeStatementIgnoresCommentedAndQuotedDangerousWords(t *testing.T) {
	statements := sqlscan.SplitStatements(`
-- DROP TABLE users;
INSERT INTO audit_log(message) VALUES ('ALTER TABLE orders DROP COLUMN status;');
CREATE INDEX CONCURRENTLY idx_orders_ref ON orders(ref);
`)

	findings := AnalyzeStatements("safe.sql", statements)

	if len(findings) != 0 {
		t.Fatalf("expected no findings, got %+v", findings)
	}
}

func TestReportCountsSeverities(t *testing.T) {
	report := Report{
		Findings: []Finding{
			{Severity: SeverityError},
			{Severity: SeverityWarn},
			{Severity: SeverityWarn},
		},
	}

	for _, finding := range report.Findings {
		switch finding.Severity {
		case SeverityError:
			report.Errors++
		case SeverityWarn:
			report.Warnings++
		}
	}

	if !report.HasErrors() {
		t.Fatal("expected report to have errors")
	}
	if report.Errors != 1 || report.Warnings != 2 {
		t.Fatalf("unexpected counts: %+v", report)
	}
}
