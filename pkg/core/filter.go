package core

type PatternFilter struct {
	Domain          string
	Tags            []string
	PatternTypes    []PatternType
	IncludeNegative bool
}
