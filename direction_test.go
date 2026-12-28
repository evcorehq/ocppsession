//go:build !functional && !integration

package ocppsession_test

import (
	"testing"

	"github.com/evcorehq/ocppsession"
)

func TestDirectionString(t *testing.T) {
	t.Parallel()

	tests := map[ocppsession.Direction]string{
		ocppsession.CSMSToStation: "CSMSToStation",
		ocppsession.StationToCSMS: "StationToCSMS",
		zeroDirection:             "Direction(0)",
		unknownDirection:          "Direction(3)",
	}

	for direction, want := range tests {
		got := direction.String()
		if got != want {
			t.Errorf("String() = %q, want %q", got, want)
		}
	}
}
