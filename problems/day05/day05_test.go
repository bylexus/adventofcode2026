package day05

import "testing"

func TestPlainNrBtn(t *testing.T) {
	b := PlainNrBtn{nr: "0"}
	if b.apply("0") != "0" {
		t.Errorf("0 applied to 0 must result in 0")
	}
	b = PlainNrBtn{nr: "3"}
	if b.apply("3") != "33" {
		t.Errorf("3 applied to 3 must result in 33")
	}

	b = PlainNrBtn{nr: "5"}
	if res := b.apply("3"); res != "35" {
		t.Errorf("3 [5] -> 35, got %s\n", res)
	}

	b = PlainNrBtn{nr: "5"}
	if res := b.apply("34"); res != "345" {
		t.Errorf("34 [5] -> 345, got %s\n", res)
	}
}

func TestMultBtn(t *testing.T) {
	b := MultBtn{nr: "0"}
	if res := b.apply("0"); res != "0" {
		t.Errorf("0 [*0] -> 0, got %s", res)
	}

	b = MultBtn{nr: "5"}
	if res := b.apply("0"); res != "0" {
		t.Errorf("0 [*5] -> 0, got %s", res)
	}

	b = MultBtn{nr: "5"}
	if res := b.apply("2"); res != "10" {
		t.Errorf("2 [*5] -> 10, got %s", res)
	}
	b = MultBtn{nr: "0"}
	if res := b.apply("2"); res != "0" {
		t.Errorf("2 [*0] -> 0, got %s", res)
	}

	b = MultBtn{nr: "3"}
	if res := b.apply("12"); res != "36" {
		t.Errorf("12 [*3] -> 36, got %s", res)
	}
}

func TestDivBtn(t *testing.T) {
	b := DivBtn{nr: "0"}
	if res := b.apply("0"); res != "0" {
		t.Errorf("0 [/0] -> 0, got %s", res)
	}

	b = DivBtn{nr: "5"}
	if res := b.apply("0"); res != "0" {
		t.Errorf("0 [/5] -> 0, got %s", res)
	}

	// b = DivBtn{nr: "0"}
	// if res := b.apply("5"); res != "0" {
	// 	t.Errorf("5 [/0] -> 0, got %s", res)
	// }

	b = DivBtn{nr: "2"}
	if res := b.apply("5"); res != "2" {
		t.Errorf("5 [/2] -> 2, got %s", res)
	}
	b = DivBtn{nr: "3"}
	if res := b.apply("33"); res != "11" {
		t.Errorf("33 [/3] -> 33, got %s", res)
	}

	b = DivBtn{nr: "3"}
	if res := b.apply("13"); res != "4" {
		t.Errorf("13 [/3] -> 4, got %s", res)
	}
}

func TestSwapBtn(t *testing.T) {
	b := SwapBtn{nrA: "0", nrB: "0"}
	if res := b.apply("0"); res != "0" {
		t.Errorf("0 [0->0] -> 0, got %s", res)
	}

	b = SwapBtn{nrA: "0", nrB: "4"}
	if res := b.apply("0"); res != "4" {
		t.Errorf("0 [0->4] -> 4, got %s", res)
	}

	b = SwapBtn{nrA: "2", nrB: "4"}
	if res := b.apply("0"); res != "0" {
		t.Errorf("0 [2->4] -> 0, got %s", res)
	}

	b = SwapBtn{nrA: "4", nrB: "2"}
	if res := b.apply("4"); res != "2" {
		t.Errorf("4 [4->2] -> 2, got %s", res)
	}

	b = SwapBtn{nrA: "4", nrB: "2"}
	if res := b.apply("12341234"); res != "12321232" {
		t.Errorf("12341234 [4->2] -> 12321232, got %s", res)
	}
}

func TestOctBtn(t *testing.T) {
	b := OctBtn{}
	if res := b.apply("0"); res != "0" {
		t.Errorf("0 [oct] -> 0, got %s", res)
	}
	if res := b.apply("3"); res != "3" {
		t.Errorf("3 [oct] -> 3, got %s", res)
	}
	if res := b.apply("7"); res != "7" {
		t.Errorf("7 [oct] -> 7, got %s", res)
	}
	if res := b.apply("8"); res != "10" {
		t.Errorf("8 [oct] -> 10, got %s", res)
	}
	if res := b.apply("12"); res != "14" {
		t.Errorf("12 [oct] -> 14, got %s", res)
	}
	if res := b.apply("123"); res != "173" {
		t.Errorf("123 [oct] -> 173, got %s", res)
	}
}

func TestBkspBtn(t *testing.T) {
	b := BkspBtn{}
	if res := b.apply("0"); res != "0" {
		t.Errorf("0 [bksp] -> 0, got %s", res)
	}
	if res := b.apply("3"); res != "0" {
		t.Errorf("3 [bksp] -> 0, got %s", res)
	}
	if res := b.apply("33"); res != "3" {
		t.Errorf("33 [bksp] -> 3, got %s", res)
	}
	if res := b.apply("35"); res != "3" {
		t.Errorf("35 [bksp] -> 3, got %s", res)
	}
	if res := b.apply("123"); res != "12" {
		t.Errorf("123 [bksp] -> 12, got %s", res)
	}
}
