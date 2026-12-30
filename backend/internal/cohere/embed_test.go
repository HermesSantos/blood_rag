package cohere

import "testing"

func TestVectorsFromFloats(t *testing.T) {
	row := make([]float64, embedDim)
	row[0] = 0.5
	got, err := vectorsFromFloats([][]float64{row, row}, 2)
	if err != nil {
		t.Fatal(err)
	}
	if len(got) != 2 || got[0][0] != 0.5 || len(got[1]) != embedDim {
		t.Fatalf("unexpected vectors: %#v", got)
	}
}

func TestVectorsFromFloatsRejectsCountMismatch(t *testing.T) {
	row := make([]float64, embedDim)
	if _, err := vectorsFromFloats([][]float64{row}, 2); err == nil {
		t.Fatal("expected count mismatch")
	}
}
