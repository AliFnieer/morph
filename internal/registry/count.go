package registry

// Count returns the number of distinct conversions.
func Count() int {
	return len(AllPairs())
}
