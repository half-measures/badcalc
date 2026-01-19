package main

import (
	"testing"
)

func TestCalculate(t *testing.T) {
	tests := []struct {
		num1     float64
		num2     float64
		op       string
		expected float64
		wantErr  bool
	}{
		{10, 5, "+", 15, false},
		{10, 5, "-", 5, false},
		{10, 5, "*", 50, false},
		{10, 5, "/", 2, false},
		{10, 0, "/", 0, true},
		{10, 5, "%", 0, true},
		{10.5, 2, "+", 12.5, false},
	}

	for _, tt := range tests {
		got, err := calculate(tt.num1, tt.num2, tt.op)
		if (err != nil) != tt.wantErr {
			t.Errorf("calculate(%v, %v, %q) error = %v, wantErr %v", tt.num1, tt.num2, tt.op, err, tt.wantErr)
			continue
		}
		if !tt.wantErr && got != tt.expected {
			t.Errorf("calculate(%v, %v, %q) = %v, want %v", tt.num1, tt.num2, tt.op, got, tt.expected)
		}
	}
}
