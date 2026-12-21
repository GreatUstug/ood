package spatial

import (
	"L8/components"
	"testing"

	"L8/ecs"
)

func mustAddPos(t *testing.T, w *ecs.World, x, y float64) ecs.Entity {
	t.Helper()
	e := w.CreateEntity()
	if err := ecs.Add(w, e, components.Position{X: x, Y: y}); err != nil {
		t.Fatalf("Add Position: %v", err)
	}
	return e
}

func TestQueryRadiusFindsNeighborCell(t *testing.T) {
	w := ecs.NewWorld()
	idx := NewSpatialIndex(50)

	a := mustAddPos(t, w, 25, 25)
	b := mustAddPos(t, w, 65, 25)
	idx.Rebuild(w)

	got := idx.QueryRadius(w, 25, 25, 60, a)
	if len(got) != 1 || got[0] != b {
		t.Fatalf("ожидался сосед %d из соседней ячейки, получили %v", b, got)
	}
}

func TestQueryRadiusExcludesFarEntityInSameCell(t *testing.T) {
	w := ecs.NewWorld()
	idx := NewSpatialIndex(50)

	a := mustAddPos(t, w, 1, 1)
	_ = mustAddPos(t, w, 46, 1)
	idx.Rebuild(w)

	got := idx.QueryRadius(w, 1, 1, 30, a)
	if len(got) != 0 {
		t.Fatalf("далёкая сущность в той же ячейке не должна находиться, получили %v", got)
	}
}

func TestQueryRadiusExcludesSelf(t *testing.T) {
	w := ecs.NewWorld()
	idx := NewSpatialIndex(50)

	a := mustAddPos(t, w, 10, 10)
	b := mustAddPos(t, w, 15, 10)
	idx.Rebuild(w)

	got := idx.QueryRadius(w, 10, 10, 100, a)
	if len(got) != 1 || got[0] != b {
		t.Fatalf("должна находиться только b, получили %v", got)
	}
}

func TestSpatialIndexActualAfterMove(t *testing.T) {
	w := ecs.NewWorld()
	idx := NewSpatialIndex(50)

	a := mustAddPos(t, w, 10, 10)
	b := mustAddPos(t, w, 200, 200)
	idx.Rebuild(w)

	if got := idx.QueryRadius(w, 10, 10, 30, a); len(got) != 0 {
		t.Fatalf("до перемещения b далеко, получили %v", got)
	}

	if err := ecs.Update(w, b, components.Position{X: 20, Y: 10}); err != nil {
		t.Fatalf("Update Position: %v", err)
	}
	idx.Rebuild(w)

	got := idx.QueryRadius(w, 10, 10, 30, a)
	if len(got) != 1 || got[0] != b {
		t.Fatalf("после перемещения b должен находиться, получили %v", got)
	}
}

func TestSpatialIndexActualAfterDestroy(t *testing.T) {
	w := ecs.NewWorld()
	idx := NewSpatialIndex(50)

	a := mustAddPos(t, w, 10, 10)
	b := mustAddPos(t, w, 20, 10)
	idx.Rebuild(w)

	if got := idx.QueryRadius(w, 10, 10, 30, a); len(got) != 1 || got[0] != b {
		t.Fatalf("до удаления b должен находиться, получили %v", got)
	}

	w.DestroyEntity(b)
	w.Flush()
	idx.Rebuild(w)

	if got := idx.QueryRadius(w, 10, 10, 30, a); len(got) != 0 {
		t.Fatalf("после удаления b не должен находиться, получили %v", got)
	}
}

func TestQueryRadiusZero(t *testing.T) {
	w := ecs.NewWorld()
	idx := NewSpatialIndex(50)

	a := mustAddPos(t, w, 10, 10)
	b := mustAddPos(t, w, 10, 10)
	idx.Rebuild(w)

	got := idx.QueryRadius(w, 10, 10, 0, a)
	if len(got) != 1 || got[0] != b {
		t.Fatalf("при радиусе 0 должна находиться сущность в той же точке, получили %v", got)
	}
}
