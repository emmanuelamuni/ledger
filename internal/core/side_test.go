package core

import (
	"errors"
	"testing"
)

func TestSideIsValid(t *testing.T) {
	tests := []struct {
		name string
		side Side
		want bool
	}{
		{name: "debit", side: Debit, want: true},
		{name: "credit", side: Credit, want: true},
		{name: "zero value", side: Side(0), want: false},
		{name: "out of range", side: Side(3), want: false},
		{name: "max value", side: Side(255), want: false},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			if got := tc.side.IsValid(); got != tc.want {
				t.Errorf("Side(%d).IsValid() = %v, want %v", tc.side, got, tc.want)
			}
		})
	}
}

func TestSideOpposite(t *testing.T) {
	tests := []struct {
		name    string
		side    Side
		want    Side
		wantErr error
	}{
		{name: "debit becomes credit", side: Debit, want: Credit},
		{name: "credit becomes debit", side: Credit, want: Debit},
		{name: "zero value is rejected", side: Side(0), want: 0, wantErr: ErrValidation},
		{name: "out of range is rejected", side: Side(3), want: 0, wantErr: ErrValidation},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			got, err := tc.side.Opposite()

			if !errors.Is(err, tc.wantErr) {
				t.Fatalf("error = %v, want %v", err, tc.wantErr)
			}
			if got != tc.want {
				t.Errorf("Opposite() = %v, want %v", got, tc.want)
			}
		})
	}
}

func TestSideOppositeTwiceReturnsOriginal(t *testing.T) {
	// A reversal of a reversal must land back where it started.
	for _, side := range []Side{Debit, Credit} {
		once, err := side.Opposite()
		if err != nil {
			t.Fatalf("Opposite() on %v returned error: %v", side, err)
		}
		twice, err := once.Opposite()
		if err != nil {
			t.Fatalf("Opposite() on %v returned error: %v", once, err)
		}
		if twice != side {
			t.Errorf("Opposite twice on %v gave %v", side, twice)
		}
	}
}

func TestSideString(t *testing.T) {
	tests := []struct {
		side Side
		want string
	}{
		{side: Debit, want: "Debit"},
		{side: Credit, want: "Credit"},
		{side: Side(0), want: "Invalid account side"},
		{side: Side(3), want: "Invalid account side"},
	}

	for _, tc := range tests {
		if got := tc.side.String(); got != tc.want {
			t.Errorf("Side(%d).String() = %q, want %q", uint8(tc.side), got, tc.want)
		}
	}
}
