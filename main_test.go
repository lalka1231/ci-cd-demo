package main

import "testing"

func TestAdd(t *testing.T) {
    result := Add(2, 3)
    if result != 5 {
        t.Errorf("Add(2, 3) = %d; want 5", result)
    }
}

func TestMultiply(t *testing.T) {
    result := Multiply(2, 3)
    if result != 6 {
        t.Errorf("Multiply(2, 3) = %d; want 6", result)
    }
}

func TestPower(t *testing.T) {
    result := Power(2, 3)
    if result != 8 {
        t.Errorf("Power(2, 3) = %d; want 8", result)
    }
    
    result = Power(5, 0)
    if result != 1 {
        t.Errorf("Power(5, 0) = %d; want 1", result)
    }
}
