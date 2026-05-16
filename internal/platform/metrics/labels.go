package metrics

import "strings"

type LabelSanitizer struct {
	maxCardinality int
	allowedLabels  map[string]bool
}

func NewLabelSanitizer(maxCardinality int) *LabelSanitizer {
	return &LabelSanitizer{
		maxCardinality: maxCardinality,
		allowedLabels: map[string]bool{
			"method": true,
			"status": true,
			"dataset": true,
		},
	}
}

func (ls *LabelSanitizer) Sanitize(label string) string {
	if !ls.allowedLabels[label] {
		return "other"
	}
	return label
}

func (ls *LabelSanitizer) IsAllowed(label string) bool {
	return ls.allowedLabels[label]
}

func SanitizePath(path string) string {
	parts := strings.Split(path, "/")
	if len(parts) > 3 {
		return strings.Join(parts[:4], "/") + "/:id"
	}
	return path
}
