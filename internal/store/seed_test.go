package store

import (
	"context"
	"path/filepath"
	"testing"
)

func TestDeletedCategoriesAreNotReseeded(t *testing.T) {
	path := filepath.Join(t.TempDir(), "seed.db")
	first, err := Open(path)
	if err != nil {
		t.Fatal(err)
	}
	ctx := context.Background()
	cats, err := first.Categories(ctx)
	if err != nil {
		t.Fatal(err)
	}
	for _, c := range cats {
		if err := first.DeleteCategory(ctx, c.ID); err != nil {
			t.Fatal(err)
		}
	}
	if err := first.Close(); err != nil {
		t.Fatal(err)
	}

	second, err := Open(path)
	if err != nil {
		t.Fatal(err)
	}
	defer second.Close()
	cats, err = second.Categories(ctx)
	if err != nil {
		t.Fatal(err)
	}
	if len(cats) != 0 {
		t.Fatalf("categories were reseeded after deletion: %+v", cats)
	}
}
