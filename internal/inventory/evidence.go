package inventory

// ClassifyEvidence describes the origin of evidence, not endpoint validity.
func ClassifyEvidence(sources []string) string {
	declared, inferred := false, false
	for _, source := range sources {
		switch source {
		case "http", "har":
			return "observed"
		case "openapi", "go-source", "next-source":
			declared = true
		case "resource-reference", "script-source-reference", "next-route-file":
			inferred = true
		}
	}
	if declared {
		return "declared"
	}
	if inferred {
		return "inferred"
	}
	return "unknown"
}
