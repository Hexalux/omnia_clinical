package certification

import (
	"strings"
	"unicode/utf8"

	"github.com/shakinm/xlsReader/xls"
)

func toValidUTF8(s string) string {
	if utf8.ValidString(s) {
		return strings.ReplaceAll(s, "\x00", "")
	}
	var b strings.Builder
	b.Grow(len(s) * 2)
	for _, c := range []byte(s) {
		if c == 0 {
			continue
		}
		b.WriteRune(rune(c))
	}
	return b.String()
}

// StreamXLS reads every sheet of a legacy Microsoft OLE2/BIFF8 .xls workbook
// and invokes onRow(sheetIdx, rowIdx, cells) for each non-empty row.
func StreamXLS(path string, onRow func(sheetIdx, rowIdx int, cells []string) error) error {
	wb, err := xls.OpenFile(path)
	if err != nil {
		return err
	}

	numSheets := wb.GetNumberSheets()
	for s := 0; s < numSheets; s++ {
		sheet, err := wb.GetSheet(s)
		if err != nil || sheet == nil {
			continue
		}
		totalRows := sheet.GetNumberRows()
		for r := 0; r < totalRows; r++ {
			row, err := sheet.GetRow(r)
			if err != nil || row == nil {
				continue
			}
			cols := row.GetCols()
			if len(cols) == 0 {
				continue
			}
			cells := make([]string, len(cols))
			nonEmpty := false
			for i, c := range cols {
				if c != nil {
					v := strings.TrimSpace(toValidUTF8(c.GetString()))
					cells[i] = v
					if v != "" {
						nonEmpty = true
					}
				}
			}
			if !nonEmpty {
				continue
			}
			if err := onRow(s, r, cells); err != nil {
				return err
			}
		}
	}

	return nil
}
