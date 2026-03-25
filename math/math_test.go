package math

import "testing"

type addTest struct {
	arg1, arg2, expected int
}

type subTest struct {
	arg1, arg2, expected int
}

var addTests = []addTest{
	addTest{2,3,5},
	addTest{4,5,9},
	addTest{10,15,25},
	addTest{30,15,45},
}

var subTests = []addTest{
	addTest{2,3,-1},
	addTest{4,5,-1},
	addTest{10,15,-5},
	addTest{30,15,15},
}

func TestAdd(t *testing.T){
	for _, test := range addTests {
		if output := Add(test.arg1, test.arg2); output != test.expected{
			t.Errorf("Output %d not equal to expected %d", output, test.expected)
		}
	}
}

func TestSub(t *testing.T){
	for _, test := range subTests{
		if output := Sub(test.arg1, test.arg2); output != test.expected{
			t.Errorf("Output %d not equal to expected %d", output, test.expected)
		}
	}
}

func BenchmarkAdd(b *testing.B){
	for i:=0; i<=b.N; i++{
		Add(4, 6)
	}
}

func BenchmarkSub(b *testing.B){
	for i:=0; i<=b.N; i++{
		Sub(16, 6)
	}
}