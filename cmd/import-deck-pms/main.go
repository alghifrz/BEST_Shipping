// Command import-deck-pms imports normalized PMS Deck rows from an external CSV file.
package main

import (
	"bytes"
	"context"
	"encoding/csv"
	"flag"
	"fmt"
	"io"
	"os"
	"strconv"
	"strings"

	_ "github.com/jackc/pgx/v5/stdlib"

	"github.com/diuk-solution/best-fleet/internal/platform/config"
	"github.com/diuk-solution/best-fleet/internal/platform/db"
	"github.com/diuk-solution/best-fleet/internal/pms"
)

func main() {
	if err := run(); err != nil {
		fmt.Fprintf(os.Stderr, "import-deck-pms: %v\n", err)
		os.Exit(1)
	}
}

func run() error {
	filePath := flag.String("file", "", "path to normalized Deck PMS CSV")
	flag.Parse()
	if strings.TrimSpace(*filePath) == "" {
		return fmt.Errorf("-file is required")
	}

	rows, err := readRows(*filePath)
	if err != nil {
		return err
	}
	cfg, err := config.Load(os.Getenv)
	if err != nil {
		return fmt.Errorf("load config: %w", err)
	}
	conn, err := db.Open(context.Background(), cfg.DatabaseURL)
	if err != nil {
		return err
	}
	defer conn.Close()

	result, err := pms.NewService(conn).ImportDeckTemplates(context.Background(), rows)
	if err != nil {
		return err
	}
	fmt.Printf(
		"PMS Deck imported: categories=%d tasks=%d vessels=%d\n",
		result.Categories, result.Tasks, result.Vessels,
	)
	return nil
}

func readRows(path string) ([]pms.DeckImportRow, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, fmt.Errorf("open CSV: %w", err)
	}
	data = bytes.TrimPrefix(data, []byte{0xEF, 0xBB, 0xBF})

	reader := csv.NewReader(bytes.NewReader(data))
	reader.TrimLeadingSpace = true
	header, err := reader.Read()
	if err != nil {
		return nil, fmt.Errorf("read CSV header: %w", err)
	}
	expected := []string{
		"source_no", "category_order", "category", "description", "interval_kind", "interval_value",
	}
	if len(header) != len(expected) {
		return nil, fmt.Errorf("CSV header must contain %s", strings.Join(expected, ","))
	}
	header[0] = strings.TrimPrefix(header[0], "\uFEFF")
	for i := range expected {
		if strings.TrimSpace(header[i]) != expected[i] {
			return nil, fmt.Errorf("CSV column %d must be %s", i+1, expected[i])
		}
	}

	var rows []pms.DeckImportRow
	for line := 2; ; line++ {
		record, err := reader.Read()
		if err == io.EOF {
			break
		}
		if err != nil {
			return nil, fmt.Errorf("read CSV line %d: %w", line, err)
		}
		sourceNo, err := strconv.Atoi(strings.TrimSpace(record[0]))
		if err != nil {
			return nil, fmt.Errorf("line %d source_no: %w", line, err)
		}
		categoryOrder, err := strconv.Atoi(strings.TrimSpace(record[1]))
		if err != nil {
			return nil, fmt.Errorf("line %d category_order: %w", line, err)
		}
		var intervalValue *int
		if raw := strings.TrimSpace(record[5]); raw != "" {
			value, err := strconv.Atoi(raw)
			if err != nil {
				return nil, fmt.Errorf("line %d interval_value: %w", line, err)
			}
			intervalValue = &value
		}
		rows = append(rows, pms.DeckImportRow{
			SourceNo: sourceNo, CategoryOrder: categoryOrder,
			Category: strings.TrimSpace(record[2]), Description: strings.TrimSpace(record[3]),
			IntervalKind: strings.TrimSpace(record[4]), IntervalValue: intervalValue,
		})
	}
	return rows, nil
}
