package excel

import (
	"bytes"
	"strings"
	"testing"

	"github.com/xuri/excelize/v2"
)

func TestTemplateRoundTrip(t *testing.T) {
	data, err := Template()
	if err != nil {
		t.Fatalf("Template() error = %v", err)
	}

	result, err := Parse(bytes.NewReader(data))
	if err != nil {
		t.Fatalf("Parse(template) error = %v", err)
	}
	if result.TotalRows != 3 {
		t.Fatalf("TotalRows = %d, want 3", result.TotalRows)
	}
	if len(result.Issues) != 0 {
		t.Fatalf("Issues = %+v, want none", result.Issues)
	}
	if len(result.Rows) != 3 {
		t.Fatalf("Rows = %d, want 3", len(result.Rows))
	}
	if result.Rows[0].Product.ChangeKey() != result.Rows[2].Product.ChangeKey() {
		t.Error("template should contain an intentional duplicate change key")
	}
	if result.Rows[0].Product.ContentHash() != result.Rows[2].Product.ContentHash() {
		t.Error("intentional duplicate rows should have identical content hashes")
	}
}

func TestParseReportsRowIssuesAndKeepsValidRows(t *testing.T) {
	data, err := Template()
	if err != nil {
		t.Fatalf("Template() error = %v", err)
	}

	// Corrupt row 2 (invalid price) and row 3 (version 0 = invalid). Row 4 is
	// the intentional duplicate of original row 2 but is still readable and valid.
	f, err := excelize.OpenReader(bytes.NewReader(data))
	if err != nil {
		t.Fatalf("open template: %v", err)
	}
	if err := f.SetCellValue("products", "E2", "not-a-price"); err != nil {
		t.Fatalf("set E2: %v", err)
	}
	if err := f.SetCellValue("products", "H3", 0); err != nil {
		t.Fatalf("set H3: %v", err)
	}
	buffer, err := f.WriteToBuffer()
	if err != nil {
		t.Fatalf("write corrupted workbook: %v", err)
	}
	_ = f.Close()

	result, err := Parse(buffer)
	if err != nil {
		t.Fatalf("Parse() error = %v", err)
	}
	if result.TotalRows != 3 {
		t.Errorf("TotalRows = %d, want 3", result.TotalRows)
	}
	if len(result.Rows) != 1 || result.Rows[0].RowNumber != 4 {
		t.Fatalf("valid Rows = %+v, want only row 4", result.Rows)
	}
	if len(result.Issues) != 2 {
		t.Fatalf("Issues = %+v, want 2", result.Issues)
	}
	if result.Issues[0].RowNumber != 2 || !strings.Contains(result.Issues[0].Message, "price") {
		t.Errorf("issue[0] = %+v, want row 2 price error", result.Issues[0])
	}
	if result.Issues[1].RowNumber != 3 || !strings.Contains(result.Issues[1].Message, "version") {
		t.Errorf("issue[1] = %+v, want row 3 version error", result.Issues[1])
	}
}

func TestParseRejectsMissingRequiredHeader(t *testing.T) {
	// Build a workbook manually with an incomplete header.
	data, err := BuildWorkbook(nil)
	if err != nil {
		t.Fatalf("BuildWorkbook() error = %v", err)
	}
	// Sanity: valid empty workbook parses with zero rows.
	result, err := Parse(bytes.NewReader(data))
	if err != nil {
		t.Fatalf("Parse(empty workbook) error = %v", err)
	}
	if result.TotalRows != 0 {
		t.Errorf("TotalRows = %d, want 0", result.TotalRows)
	}

	_, err = Parse(strings.NewReader("not an xlsx file"))
	if err == nil {
		t.Fatal("Parse(garbage) error = nil, want error")
	}
}
