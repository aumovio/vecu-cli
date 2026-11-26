/*
Copyright 2026 AUMOVIO. All rights reserved.
*/

package apiclient

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestCompareVersions(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name     string
		a, b     string
		expected int // -1 if a<b, 0 if equal, 1 if a>b
	}{
		// Basic equality
		{"EqualSimple", "1.2.3", "1.2.3", 0},
		{"EqualWithTrailingZeros", "1.2.0", "1.2", 0},
		{"EqualWithDifferentLengths", "1.0.0.0", "1", 0},

		// Basic ordering
		{"GreaterMajor", "2.0.0", "1.99.99", 1},
		{"LessMinor", "1.2.3", "1.3.0", -1},
		{"GreaterPatch", "1.2.10", "1.2.3", 1},
		{"LessWithMissingSegments", "1.2", "1.2.1", -1},

		// Leading zeros
		{"LeadingZerosEqual", "01.02.003", "1.2.3", 0},
		{"LeadingZerosGreater", "01.02.010", "1.2.9", 1},

		// Non-numeric segments -> treated as 0 because Atoi error is ignored
		{"NonNumericA", "1.a.3", "1.0.3", 0},
		{"NonNumericB", "1.2.b", "1.2.1", -1},
		{"NonNumericBoth", "x.y.z", "0.0.0", 0},
		{"NonNumericVsNumeric", "x.1", "0.1", 0},

		// Empty strings
		{"BothEmpty", "", "", 0},        // both interpret to ["" -> Atoi("")=0 err -> 0] only if loop runs; but loop length is 0. Equal.
		{"EmptyVsZero", "", "0", 0},     // parts: [] vs ["0"] => loop runs once with bi=0, ai default 0 => equal
		{"EmptyVsNonZero", "", "1", -1}, // ai=0 vs bi=1
		{"NonZeroVsEmpty", "1", "", 1},  // ai=1 vs bi=0

		// Negative numbers (odd for versions but numerically valid in your impl)
		{"NegativeLess", "-1.2.3", "0.2.3", -1},
		{"NegativeGreater", "1.-2.3", "1.-3.3", 1},

		// Longer right-hand side but equal prefixes
		{"LongerRightGreater", "1.2.3", "1.2.3.1", -1},
		{"LongerRightEqualTrailingZeros", "1.2.3.0.0", "1.2.3", 0},

		// Large numbers
		{"LargeNumbers", "1.2000000000.3", "1.1999999999.9", 1},
		{"VeryLargePatch", "1.2.1000000000", "1.2.999999999", 1},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			got := CompareVersions(tc.a, tc.b)

			switch {
			case tc.expected < 0:
				assert.Lessf(t, got, 0, "CompareVersions(%q, %q) = %d; want < 0", tc.a, tc.b, got)
			case tc.expected == 0:
				assert.Equalf(t, 0, got, "CompareVersions(%q, %q) = %d; want 0", tc.a, tc.b, got)
			default: // tc.expected > 0
				assert.Greaterf(t, got, 0, "CompareVersions(%q, %q) = %d; want > 0", tc.a, tc.b, got)
			}
		})
	}
}
