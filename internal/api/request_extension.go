/*
Copyright 2026 AUMOVIO. All rights reserved.
*/

package api

import (
	"fmt"
	"strings"
)

func (r VECUConfigurationRequestObject) String() string {
	return fmt.Sprintf(`
CONFIG:       %s
VERSION:      %s
PARTITIONS:   %s`,
		r.ConfigName,
		func() string {
			if r.Version == nil {
				return "latest"
			} else {
				return *r.Version
			}
		}(),
		func() string {
			if r.PartitionsToStart == nil {
				return "all"
			} else {
				return strings.Join(*r.PartitionsToStart, ", ")
			}
		}(),
	)
}
