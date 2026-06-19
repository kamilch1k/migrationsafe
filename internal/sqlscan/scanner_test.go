package sqlscan

import "testing"

func TestSplitStatementsIgnoresSemicolonsInsideStringsAndComments(t *testing.T) {
	sql := `
-- DROP TABLE users;
INSERT INTO audit_log(message) VALUES ('hello; still one statement');
/* ALTER TABLE orders DROP COLUMN old_status; */
CREATE INDEX CONCURRENTLY idx_orders_ref ON orders(ref);
`

	statements := SplitStatements(sql)

	if len(statements) != 2 {
		t.Fatalf("expected 2 statements, got %d: %+v", len(statements), statements)
	}
	if statements[0].StartLine != 3 {
		t.Fatalf("expected first statement to start on line 3, got %d", statements[0].StartLine)
	}
	if statements[1].Normalized != "CREATE INDEX CONCURRENTLY IDX_ORDERS_REF ON ORDERS(REF);" {
		t.Fatalf("unexpected normalized statement: %q", statements[1].Normalized)
	}
}

func TestSplitStatementsHandlesDollarQuotedFunctions(t *testing.T) {
	sql := `
CREATE FUNCTION touch_updated_at() RETURNS trigger AS $$
BEGIN
  NEW.updated_at = now();
  RETURN NEW;
END;
$$ LANGUAGE plpgsql;

DROP TABLE old_data;
`

	statements := SplitStatements(sql)

	if len(statements) != 2 {
		t.Fatalf("expected 2 statements, got %d", len(statements))
	}
	if statements[1].Normalized != "DROP TABLE OLD_DATA;" {
		t.Fatalf("expected drop table after function, got %q", statements[1].Normalized)
	}
}
