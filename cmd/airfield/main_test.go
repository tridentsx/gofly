package main

import "testing"

func TestContributedLicense(t *testing.T) {
	for _, ok := range []string{"CC-BY-4.0", "CC0-1.0", " CC0-1.0 "} {
		if err := contributedLicense(ok); err != nil {
			t.Error(ok, err)
		}
	}
	for _, bad := range []string{"", "private", "Private", "CC-BY-NC-4.0", "CC-BY-ND-4.0", "CC-BY-SA-4.0", "cc-by-4.0", "all rights reserved"} {
		if contributedLicense(bad) == nil {
			t.Error("accepted", bad)
		}
	}
}
