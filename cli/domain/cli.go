package domain

type CLIOptions struct {
	ServerID         string
	Precision        int
	Format           string
	Unit             string
	Progress         string
	ProgressInterval int
	CookieFile       string
	Verbosity        int
	OutputHeader     bool
	SelectionDetails bool
}
