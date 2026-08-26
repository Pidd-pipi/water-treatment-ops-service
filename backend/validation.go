package main

import "fmt"

func validateMode(mode string) error {
	for _, allowed := range []string{"standby", "filtering", "backwash"} {
		if mode == allowed {
			return nil
		}
	}
	return fmt.Errorf("unsupported mode %q", mode)
}
