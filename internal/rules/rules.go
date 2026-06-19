package rules

import (
	"cmp"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strings"

	"github.com/kamilch1k/migrationsafe/internal/sqlscan"
)

type Severity string

const (
	SeverityError Severity = "error"
	SeverityWarn  Severity = "warn"
)

type Finding struct {
	File      string   `json:"file"`
	Line      int      `json:"line"`
	Statement int      `json:"statement"`
	RuleID    string   `json:"ruleId"`
	Severity  Severity `json:"severity"`
	Message   string   `json:"message"`
	Hint      string   `json:"hint"`
}

type Report struct {
	FilesScanned int       `json:"filesScanned"`
	Statements   int       `json:"statements"`
	Errors       int       `json:"errors"`
	Warnings     int       `json:"warnings"`
	Findings     []Finding `json:"findings"`
}

func (r Report) HasErrors() bool {
	return r.Errors > 0
}

func AnalyzePath(root string) (Report, error) {
	var files []string
	info, err := os.Stat(root)
	if err != nil {
		return Report{}, err
	}

	if !info.IsDir() {
		files = append(files, root)
	} else {
		err = filepath.WalkDir(root, func(path string, entry os.DirEntry, err error) error {
			if err != nil {
				return err
			}
			if entry.IsDir() {
				return nil
			}
			ext := strings.ToLower(filepath.Ext(entry.Name()))
			if ext == ".sql" {
				files = append(files, path)
			}
			return nil
		})
		if err != nil {
			return Report{}, err
		}
	}

	slices.Sort(files)
	report := Report{FilesScanned: len(files)}
	for _, file := range files {
		content, err := os.ReadFile(file)
		if err != nil {
			return Report{}, err
		}
		statements := sqlscan.SplitStatements(string(content))
		report.Statements += len(statements)
		report.Findings = append(report.Findings, AnalyzeStatements(file, statements)...)
	}

	slices.SortFunc(report.Findings, func(a, b Finding) int {
		if c := cmp.Compare(a.File, b.File); c != 0 {
			return c
		}
		if c := cmp.Compare(a.Line, b.Line); c != 0 {
			return c
		}
		return cmp.Compare(a.RuleID, b.RuleID)
	})

	for _, finding := range report.Findings {
		switch finding.Severity {
		case SeverityError:
			report.Errors++
		case SeverityWarn:
			report.Warnings++
		}
	}

	return report, nil
}

func AnalyzeStatements(file string, statements []sqlscan.Statement) []Finding {
	var findings []Finding
	inTransaction := false
	for _, statement := range statements {
		findings = append(findings, analyzeStatement(file, statement, inTransaction)...)

		sql := statement.Normalized
		if strings.HasPrefix(sql, "BEGIN") {
			inTransaction = true
		}
		if strings.HasPrefix(sql, "COMMIT") || strings.HasPrefix(sql, "ROLLBACK") {
			inTransaction = false
		}
	}
	return findings
}

func AnalyzeStatement(file string, statement sqlscan.Statement) []Finding {
	return analyzeStatement(file, statement, false)
}

func analyzeStatement(file string, statement sqlscan.Statement, inTransaction bool) []Finding {
	sql := statement.Normalized
	var findings []Finding
	add := func(ruleID string, severity Severity, message, hint string) {
		findings = append(findings, Finding{
			File:      file,
			Line:      statement.StartLine,
			Statement: statement.Number,
			RuleID:    ruleID,
			Severity:  severity,
			Message:   message,
			Hint:      hint,
		})
	}

	switch {
	case strings.HasPrefix(sql, "DROP TABLE"):
		add("PG001", SeverityError, "DROP TABLE is destructive.", "Use a two-step deprecation: stop writes, backfill/verify, then drop in a later migration.")
	case strings.Contains(sql, " DROP COLUMN"):
		add("PG002", SeverityError, "DROP COLUMN can permanently remove production data.", "Ship a compatibility release first, verify no readers use the column, then drop later.")
	case strings.HasPrefix(sql, "TRUNCATE"):
		add("PG003", SeverityError, "TRUNCATE removes all rows and takes strong locks.", "Use an explicit archival/delete plan with backups and operational approval.")
	case isDeleteOrUpdateWithoutWhere(sql):
		add("PG004", SeverityError, "UPDATE/DELETE without WHERE may rewrite the whole table.", "Add a WHERE clause or split the operation into reviewed batches.")
	case strings.Contains(sql, "CREATE INDEX CONCURRENTLY") && inTransaction:
		add("PG005", SeverityError, "CREATE INDEX CONCURRENTLY cannot run inside an explicit transaction block.", "Run concurrent index creation outside BEGIN/COMMIT.")
	}

	if isCreateIndex(sql) && !strings.Contains(sql, "CONCURRENTLY") {
		add("PG101", SeverityWarn, "CREATE INDEX without CONCURRENTLY can block writes on large PostgreSQL tables.", "Prefer CREATE INDEX CONCURRENTLY for online migrations.")
	}
	if strings.HasPrefix(sql, "ALTER TABLE") && strings.Contains(sql, " ADD COLUMN ") && strings.Contains(sql, " NOT NULL") {
		add("PG102", SeverityWarn, "Adding a NOT NULL column in one migration can lock or fail on existing rows.", "Add nullable column, backfill in batches, then enforce NOT NULL separately.")
	}
	if strings.HasPrefix(sql, "ALTER TABLE") && strings.Contains(sql, " ADD CONSTRAINT ") && strings.Contains(sql, " FOREIGN KEY") && !strings.Contains(sql, " NOT VALID") {
		add("PG103", SeverityWarn, "Adding a foreign key without NOT VALID can scan and lock existing data.", "Add the constraint NOT VALID, then VALIDATE CONSTRAINT in a later step.")
	}
	if strings.HasPrefix(sql, "ALTER TABLE") && strings.Contains(sql, " SET NOT NULL") {
		add("PG104", SeverityWarn, "SET NOT NULL may scan the table and take a strong lock.", "Prove non-null data first, then apply during a low-risk deployment window.")
	}
	if strings.HasPrefix(sql, "LOCK TABLE") || strings.Contains(sql, " LOCK TABLE ") {
		add("PG105", SeverityWarn, "Explicit table locks are risky in application migrations.", "Document why the lock is necessary and keep the transaction short.")
	}

	return findings
}

func WriteText(report Report) string {
	var builder strings.Builder
	fmt.Fprintf(&builder, "files=%d statements=%d errors=%d warnings=%d\n", report.FilesScanned, report.Statements, report.Errors, report.Warnings)
	for _, finding := range report.Findings {
		fmt.Fprintf(
			&builder,
			"%s:%d [%s] %s %s\n  hint: %s\n",
			finding.File,
			finding.Line,
			finding.Severity,
			finding.RuleID,
			finding.Message,
			finding.Hint,
		)
	}
	return builder.String()
}

func WriteJSON(report Report) ([]byte, error) {
	return json.MarshalIndent(report, "", "  ")
}

func isDeleteOrUpdateWithoutWhere(sql string) bool {
	return (strings.HasPrefix(sql, "UPDATE ") || strings.HasPrefix(sql, "DELETE FROM ")) &&
		!strings.Contains(sql, " WHERE ")
}

func isCreateIndex(sql string) bool {
	return strings.HasPrefix(sql, "CREATE INDEX ") ||
		strings.HasPrefix(sql, "CREATE UNIQUE INDEX ")
}
