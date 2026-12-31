package security

// CSVCell neutralizes spreadsheet formula injection (CWE-1236) by prefixing
// cells that start with formula-trigger characters with a single quote.
func CSVCell(v string) string {
	if v == "" {
		return v
	}
	switch v[0] {
	case '=', '+', '-', '@', '\t', '\r':
		return "'" + v
	default:
		return v
	}
}
