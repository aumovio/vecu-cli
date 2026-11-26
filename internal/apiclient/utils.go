/*
Copyright 2026 AUMOVIO. All rights reserved.
*/

package apiclient

import (
	"cmp"
	"strconv"
	"strings"
)

// CompareVersions compares two version strings (e.g., "1.2.3" vs "1.10.0") numerically.
// It splits each version by ".", converts parts to integers, and compares them component-wise.
// Returns:
//
//	-1 if a < b
//	 0 if a == b
//	 1 if a > b
//
// Uses:
//   - max() for determining the longest version length (Go 1.21+)
//   - range over int for looping from 0 to maxLen-1 (Go 1.25+)
//   - cmp.Compare() for cleaner integer comparison (Go 1.21+)
//
// Example:
//
//	CompareVersions("1.2.3", "1.10.0") -> -1
func CompareVersions(a, b string) int {
	partsA := strings.Split(a, ".")
	partsB := strings.Split(b, ".")

	maxLen := max(len(partsA), len(partsB))

	for i := range maxLen {
		var ai, bi int
		if i < len(partsA) {
			ai, _ = strconv.Atoi(partsA[i])
		}
		if i < len(partsB) {
			bi, _ = strconv.Atoi(partsB[i])
		}

		if diff := cmp.Compare(ai, bi); diff != 0 {
			return diff
		}
	}
	return 0
}
