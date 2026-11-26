/*
Copyright 2026 AUMOVIO. All rights reserved.
*/

package filesystem

import "testing"

func setupTempHome(t *testing.T) string {
	t.Helper()
	tmpHome := t.TempDir()
	t.Setenv("HOME", tmpHome)
	return tmpHome
}
