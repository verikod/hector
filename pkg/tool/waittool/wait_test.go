package waittool

import "testing"

func TestBoundedCapsTheWait(t *testing.T) {
	if bounded(0) != 1 || bounded(15) != 15 || bounded(90) != 30 {
		t.Fatalf("bounded values = %d %d %d", bounded(0), bounded(15), bounded(90))
	}
}

func TestWaitToolIsNamedWait(t *testing.T) {
	waitTool, err := New()
	if err != nil {
		t.Fatal(err)
	}
	if waitTool.Name() != "wait" {
		t.Fatalf("name = %s", waitTool.Name())
	}
}
