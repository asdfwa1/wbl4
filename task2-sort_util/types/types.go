package types

type SortingOptions struct {
	Column       int    `json:"column"`
	Delimiter    string `json:"delimiter"`
	Numeric      bool   `json:"numeric"`
	Reverse      bool   `json:"reverse"`
	Unique       bool   `json:"unique"`
	MonthSort    bool   `json:"month_sort"`
	IgnoreBlanks bool   `json:"ignore_blanks"`
	HumanNumeric bool   `json:"human_numeric"`
}

type Task struct {
	ID      string         `json:"id"`
	Lines   []string       `json:"lines"`
	Options SortingOptions `json:"options"`
}

type Result struct {
	ID      string   `json:"id"`
	Lines   []string `json:"lines"`
	NodeID  string   `json:"node_id"`
	Success bool     `json:"success"`
	Error   string   `json:"error,omitempty"`
}
