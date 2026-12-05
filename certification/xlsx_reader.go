package certification

import (
	"archive/zip"
	"encoding/xml"
	"errors"
	"fmt"
	"io"
	"strings"
)

// StreamXLSX streams rows from the first worksheet of an .xlsx file with O(1)
// row memory using archive/zip and encoding/xml.
func StreamXLSX(path string, onRow func(rowIdx int, cells []string) error) error {
	zr, err := zip.OpenReader(path)
	if err != nil {
		return err
	}
	defer zr.Close()

	var sharedFile, sheetFile *zip.File
	for _, f := range zr.File {
		switch f.Name {
		case "xl/sharedStrings.xml":
			sharedFile = f
		case "xl/worksheets/sheet1.xml":
			sheetFile = f
		}
	}
	if sheetFile == nil {
		for _, f := range zr.File {
			if strings.HasPrefix(f.Name, "xl/worksheets/sheet") && strings.HasSuffix(f.Name, ".xml") {
				sheetFile = f
				break
			}
		}
	}
	if sheetFile == nil {
		return errors.New("xlsx: no se encontró hoja de cálculo")
	}

	var shared []string
	if sharedFile != nil {
		var err error
		shared, err = readSharedStrings(sharedFile)
		if err != nil {
			return err
		}
	}

	rc, err := sheetFile.Open()
	if err != nil {
		return err
	}
	defer rc.Close()

	dec := xml.NewDecoder(rc)
	rowIdx := 0
	var currentRow []string
	inRow := false
	cellType := ""
	cellCol := -1

	for {
		tok, err := dec.Token()
		if err != nil {
			if errors.Is(err, io.EOF) {
				break
			}
			return err
		}

		switch t := tok.(type) {
		case xml.StartElement:
			switch t.Name.Local {
			case "row":
				inRow = true
				currentRow = currentRow[:0]
			case "c":
				if !inRow {
					continue
				}
				cellType = ""
				cellCol = len(currentRow)
				for _, attr := range t.Attr {
					switch attr.Name.Local {
					case "t":
						cellType = attr.Value
					case "r":
						if idx := colRefToIndex(attr.Value); idx >= 0 {
							cellCol = idx
						}
					}
				}
			case "v", "t":
				if !inRow {
					continue
				}
				var val string
				if err := dec.DecodeElement(&val, &t); err != nil {
					return err
				}
				if cellType == "s" && t.Name.Local == "v" {
					var sIdx int
					if _, err := fmt.Sscanf(val, "%d", &sIdx); err == nil && sIdx >= 0 && sIdx < len(shared) {
						val = shared[sIdx]
					}
				}
				if cellCol >= len(currentRow) {
					grown := make([]string, cellCol+1)
					copy(grown, currentRow)
					currentRow = grown
				}
				if cellCol >= 0 {
					currentRow[cellCol] = strings.TrimSpace(val)
				}
			}

		case xml.EndElement:
			if t.Name.Local == "row" && inRow {
				inRow = false
				if len(currentRow) > 0 {
					rowCopy := make([]string, len(currentRow))
					copy(rowCopy, currentRow)
					if err := onRow(rowIdx, rowCopy); err != nil {
						return err
					}
					rowIdx++
				}
			}
		}
	}

	return nil
}

func readSharedStrings(f *zip.File) ([]string, error) {
	rc, err := f.Open()
	if err != nil {
		return nil, err
	}
	defer rc.Close()

	dec := xml.NewDecoder(rc)
	var out []string
	var buf strings.Builder
	inSI := false

	for {
		tok, err := dec.Token()
		if err != nil {
			if errors.Is(err, io.EOF) {
				break
			}
			return nil, err
		}
		switch t := tok.(type) {
		case xml.StartElement:
			if t.Name.Local == "si" {
				inSI = true
				buf.Reset()
			} else if t.Name.Local == "t" && inSI {
				var txt string
				if err := dec.DecodeElement(&txt, &t); err != nil {
					return nil, err
				}
				buf.WriteString(txt)
			}
		case xml.EndElement:
			if t.Name.Local == "si" && inSI {
				inSI = false
				out = append(out, buf.String())
			}
		}
	}
	return out, nil
}

func colRefToIndex(ref string) int {
	col := 0
	seen := false
	for i := 0; i < len(ref); i++ {
		c := ref[i]
		if c >= 'A' && c <= 'Z' {
			col = col*26 + int(c-'A'+1)
			seen = true
		} else if c >= 'a' && c <= 'z' {
			col = col*26 + int(c-'a'+1)
			seen = true
		} else {
			break
		}
	}
	if !seen {
		return -1
	}
	return col - 1
}
