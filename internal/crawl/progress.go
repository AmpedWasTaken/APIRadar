package crawl

import "context"

// Progress is emitted after each completed batch from the coordinator.
type Progress struct {
	Requests  int
	Resources int
	Entries   int
	Queued    int
	Errors    int
}

// Coverage records known limitations, not a measure of total application coverage.
type Coverage struct {
	StatusCodes      map[int]int `json:"status_codes"`
	Duplicates       int         `json:"duplicate_links"`
	DepthLimited     int         `json:"depth_limited_links"`
	BudgetLimited    int         `json:"budget_limited_links"`
	Oversized        int         `json:"oversized_responses"`
	Unvisited        int         `json:"queued_unvisited"`
	ScriptResources  int         `json:"script_resources"`
	LexicalScripts   int         `json:"lexical_scripts"`
	FallbackRequests int         `json:"fallback_requests"`
	FallbackReason   string      `json:"fallback_reason,omitempty"`
}

func contextReason(ctx context.Context) string {
	if ctx.Err() == context.DeadlineExceeded {
		return "deadline_exceeded"
	}
	return "cancelled"
}
