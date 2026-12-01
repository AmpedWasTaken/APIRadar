package source

// ParseIssue contains location and a numeric parser code, never source text.
type ParseIssue struct {
	File   string `json:"file,omitempty"`
	Code   int    `json:"code,omitempty"`
	Line   int    `json:"line,omitempty"`
	Column int    `json:"column,omitempty"`
}

const maxReportedIssues = 100

func appendIssues(dst []ParseIssue, file string, issues []ParseIssue) []ParseIssue {
	for _, issue := range issues {
		if len(dst) >= maxReportedIssues {
			break
		}
		issue.File = file
		dst = append(dst, issue)
	}
	return dst
}
