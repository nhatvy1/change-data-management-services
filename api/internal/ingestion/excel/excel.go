// Package excel parses and builds the Excel interchange format used by the
// REST upload channel and the inventory emulator export endpoint.
package excel

import (
	"bytes"
	"fmt"
	"io"
	"math"
	"strconv"
	"strings"
	"time"

	"CDMS/internal/change"

	"github.com/xuri/excelize/v2"
)

const (
	MaxFileSizeBytes = 10 << 20 // 10 MiB
	MaxRows          = 10000
	sheetName        = "products"
)

var (
	headers = []string{
		"product_id",
		"sku",
		"name",
		"description",
		"price",
		"stock_quantity",
		"status",
		"version",
		"updated_at",
		"event_id",
	}
	requiredHeaders = []string{
		"product_id",
		"sku",
		"name",
		"price",
		"stock_quantity",
		"status",
		"version",
		"updated_at",
	}
)

type ParsedRow struct {
	RowNumber int
	EventID   string
	Product   change.Product
}

type RowIssue struct {
	RowNumber int
	ProductID string
	Version   int
	Message   string
}

type ParseResult struct {
	Rows      []ParsedRow
	Issues    []RowIssue
	TotalRows int
}

// Parse reads the first worksheet of an .xlsx workbook. File-level problems
// (unreadable workbook, missing headers, too many rows) are returned as error.
// Row-level problems are collected in Issues so valid rows can still be imported.
func Parse(reader io.Reader) (ParseResult, error) {
	f, err := excelize.OpenReader(reader)
	if err != nil {
		return ParseResult{}, fmt.Errorf("open workbook: %w", err)
	}
	defer func() { _ = f.Close() }()

	sheets := f.GetSheetList()
	if len(sheets) == 0 {
		return ParseResult{}, fmt.Errorf("workbook has no worksheet")
	}
	rows, err := f.GetRows(sheets[0])
	if err != nil {
		return ParseResult{}, fmt.Errorf("read worksheet: %w", err)
	}
	if len(rows) == 0 {
		return ParseResult{}, fmt.Errorf("worksheet is empty")
	}

	columnIndex := make(map[string]int, len(rows[0]))
	for i, header := range rows[0] {
		key := strings.ToLower(strings.TrimSpace(header))
		if key != "" {
			if _, exists := columnIndex[key]; !exists {
				columnIndex[key] = i
			}
		}
	}

	var missing []string
	for _, required := range requiredHeaders {
		if _, ok := columnIndex[required]; !ok {
			missing = append(missing, required)
		}
	}
	if len(missing) > 0 {
		return ParseResult{}, fmt.Errorf("missing required columns: %s", strings.Join(missing, ", "))
	}

	result := ParseResult{}
	for i := 1; i < len(rows); i++ {
		row := rows[i]
		if isBlank(row) {
			continue
		}

		result.TotalRows++
		if result.TotalRows > MaxRows {
			return ParseResult{}, fmt.Errorf("worksheet has more than %d data rows", MaxRows)
		}

		rowNumber := i + 1
		value := func(name string) string {
			idx, ok := columnIndex[name]
			if !ok || idx >= len(row) {
				return ""
			}
			return strings.TrimSpace(row[idx])
		}

		productID := value("product_id")
		version := bestEffortInt(value("version"))

		fail := func(message string) {
			result.Issues = append(result.Issues, RowIssue{
				RowNumber: rowNumber,
				ProductID: productID,
				Version:   version,
				Message:   message,
			})
		}

		eventID, err := change.ValidateEventID(value("event_id"))
		if err != nil {
			fail(err.Error())
			continue
		}

		price, err := parsePrice(value("price"))
		if err != nil {
			fail("price: " + err.Error())
			continue
		}
		stock, err := parseInt(value("stock_quantity"))
		if err != nil {
			fail("stock_quantity: " + err.Error())
			continue
		}
		parsedVersion, err := parseInt(value("version"))
		if err != nil {
			fail("version: " + err.Error())
			continue
		}
		updatedAt, err := change.ParseTime(value("updated_at"))
		if err != nil {
			fail("updated_at: " + err.Error())
			continue
		}

		product, err := change.Normalize(change.Product{
			ProductID:     productID,
			SKU:           value("sku"),
			Name:          value("name"),
			Description:   value("description"),
			Price:         price,
			StockQuantity: stock,
			Status:        value("status"),
			Version:       parsedVersion,
			UpdatedAt:     updatedAt,
		})
		if err != nil {
			fail(err.Error())
			continue
		}

		result.Rows = append(result.Rows, ParsedRow{
			RowNumber: rowNumber,
			EventID:   eventID,
			Product:   product,
		})
	}

	return result, nil
}

func isBlank(row []string) bool {
	for _, cell := range row {
		if strings.TrimSpace(cell) != "" {
			return false
		}
	}
	return true
}

func parseInt(raw string) (int, error) {
	raw = strings.TrimSpace(raw)
	if raw == "" {
		return 0, fmt.Errorf("is required")
	}
	if value, err := strconv.Atoi(raw); err == nil {
		return value, nil
	}
	// Excel may return integral numbers formatted as "100.0" or "1E+2".
	value, err := strconv.ParseFloat(raw, 64)
	if err != nil || math.IsNaN(value) || math.IsInf(value, 0) || value != math.Trunc(value) {
		return 0, fmt.Errorf("must be an integer")
	}
	return int(value), nil
}

func parsePrice(raw string) (float64, error) {
	raw = strings.TrimSpace(raw)
	if raw == "" {
		return 0, fmt.Errorf("is required")
	}
	value, err := strconv.ParseFloat(raw, 64)
	if err != nil || math.IsNaN(value) || math.IsInf(value, 0) {
		return 0, fmt.Errorf("must be a number")
	}
	return value, nil
}

func bestEffortInt(raw string) int {
	value, _ := parseInt(raw)
	return value
}

// BuildWorkbook creates an importable workbook from normalized products.
func BuildWorkbook(products []change.Product) ([]byte, error) {
	f := excelize.NewFile()
	defer func() { _ = f.Close() }()

	if err := f.SetSheetName("Sheet1", sheetName); err != nil {
		return nil, err
	}

	headerStyle, err := f.NewStyle(&excelize.Style{
		Font: &excelize.Font{Bold: true, Color: "FFFFFF"},
		Fill: excelize.Fill{Type: "pattern", Pattern: 1, Color: []string{"2457D6"}},
	})
	if err != nil {
		return nil, err
	}

	for col, header := range headers {
		cell, _ := excelize.CoordinatesToCellName(col+1, 1)
		if err := f.SetCellValue(sheetName, cell, header); err != nil {
			return nil, err
		}
		if err := f.SetCellStyle(sheetName, cell, cell, headerStyle); err != nil {
			return nil, err
		}
	}

	for i, product := range products {
		row := i + 2
		values := []any{
			product.ProductID,
			product.SKU,
			product.Name,
			product.Description,
			change.FormatPrice(product.Price),
			product.StockQuantity,
			product.Status,
			product.Version,
			product.UpdatedAt.UTC().Format(time.RFC3339),
			"",
		}
		for col, value := range values {
			cell, _ := excelize.CoordinatesToCellName(col+1, row)
			if err := f.SetCellValue(sheetName, cell, value); err != nil {
				return nil, err
			}
		}
	}

	widths := map[string]float64{
		"A": 18, "B": 18, "C": 34, "D": 46, "E": 12,
		"F": 16, "G": 14, "H": 10, "I": 24, "J": 20,
	}
	for col, width := range widths {
		if err := f.SetColWidth(sheetName, col, col, width); err != nil {
			return nil, err
		}
	}

	buffer, err := f.WriteToBuffer()
	if err != nil {
		return nil, err
	}
	return buffer.Bytes(), nil
}

// Template returns a sample workbook with three rows: two new products and one
// intentional duplicate of the first row (to demonstrate in-file deduplication).
func Template() ([]byte, error) {
	at := time.Date(2026, 1, 4, 8, 0, 0, 0, time.UTC)
	products := []change.Product{
		{
			ProductID: "DEMO-0001", SKU: "DEMO-SKU-01", Name: "Trà xanh hòa tan",
			Description: "Hộp 20 gói", Price: 45.5, StockQuantity: 120,
			Status: "active", Version: 1, UpdatedAt: at,
		},
		{
			ProductID: "DEMO-0002", SKU: "DEMO-SKU-02", Name: "Cà phê rang xay",
			Description: "Gói 500g", Price: 129, StockQuantity: 40,
			Status: "active", Version: 1, UpdatedAt: at.Add(time.Minute),
		},
		{
			// Same change key and content as row 1: will be reported as duplicate.
			ProductID: "DEMO-0001", SKU: "DEMO-SKU-01", Name: "Trà xanh hòa tan",
			Description: "Hộp 20 gói", Price: 45.5, StockQuantity: 120,
			Status: "active", Version: 1, UpdatedAt: at,
		},
	}
	return BuildWorkbook(products)
}

// BytesReader is a tiny helper for tests and handlers.
func BytesReader(data []byte) io.Reader {
	return bytes.NewReader(data)
}
