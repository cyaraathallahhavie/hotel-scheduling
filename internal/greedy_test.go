package internal

import "testing"

func TestGreedyEmpty(t *testing.T) {
	data := []Booking{}
	if res := GreedyIterative(data); len(res) != 0 {
		t.Fatalf("expected 0, got %d", len(res))
	}
	if res := GreedyRecursive(data); len(res) != 0 {
		t.Fatalf("expected 0, got %d", len(res))
	}
}

func TestGreedySingle(t *testing.T) {
	data := []Booking{{ID: 1, Start: 10, End: 12}}
	if res := GreedyIterative(data); len(res) != 1 {
		t.Fatalf("expected 1, got %d", len(res))
	}
	if res := GreedyRecursive(data); len(res) != 1 {
		t.Fatalf("expected 1, got %d", len(res))
	}
}

func TestGreedyOverlap(t *testing.T) {
	data := []Booking{
		{ID: 1, Start: 1, End: 4},
		{ID: 2, Start: 2, End: 5},
		{ID: 3, Start: 3, End: 6},
	}
	iter := GreedyIterative(data)
	rec := GreedyRecursive(data)
	if len(iter) != 1 || len(rec) != 1 {
		t.Fatalf("expected 1, got iter=%d rec=%d", len(iter), len(rec))
	}
}

func TestGreedyBackToBack(t *testing.T) {
	data := []Booking{
		{ID: 1, Start: 1, End: 3},
		{ID: 2, Start: 3, End: 5},
		{ID: 3, Start: 5, End: 8},
	}
	iter := GreedyIterative(data)
	rec := GreedyRecursive(data)
	if len(iter) != 3 || len(rec) != 3 {
		t.Fatalf("expected 3, got iter=%d rec=%d", len(iter), len(rec))
	}
}

func TestGreedyConsistency(t *testing.T) {
	data := []Booking{
		{ID: 1, Start: 181, End: 183},
		{ID: 2, Start: 182, End: 185},
		{ID: 3, Start: 183, End: 186},
		{ID: 4, Start: 185, End: 187},
	}
	iter := GreedyIterative(data)
	rec := GreedyRecursive(data)
	if len(iter) != len(rec) {
		t.Fatalf("mismatch length: iter=%d rec=%d", len(iter), len(rec))
	}
	for i := range iter {
		if iter[i].ID != rec[i].ID {
			t.Fatalf("mismatch at %d: iter=%d rec=%d", i, iter[i].ID, rec[i].ID)
		}
	}
}
