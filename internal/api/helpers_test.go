/*
Copyright 2026 AUMOVIO. All rights reserved.
*/

package api

func stringPtr(s string) *string { return &s }

func msgPtr(s string) *MESSAGE {
	m := MESSAGE(s)
	return &m
}
