package scene

import "testing"

func TestListFiltersGroup(t *testing.T) {
	items := List("travel")
	if len(items) == 0 {
		t.Fatal("travel scenes are empty")
	}
	for _, item := range items {
		if item.Group != "travel" {
			t.Fatalf("scene %q has group %q", item.Key, item.Group)
		}
	}
}

func TestCatalogHasTwentyUniqueScenes(t *testing.T) {
	items := List("")
	if len(items) != 20 {
		t.Fatalf("got %d scenes, want 20", len(items))
	}
	seen := make(map[string]bool, len(items))
	for _, item := range items {
		if seen[item.Key] {
			t.Fatalf("duplicate scene key %q", item.Key)
		}
		seen[item.Key] = true
	}
}

func TestEverySceneKeywordHasChineseComparison(t *testing.T) {
	for _, item := range List("all") {
		for _, word := range item.Keywords {
			if word.Zh == "" {
				t.Fatalf("scene %q has keyword without Chinese comparison", item.Key)
			}
		}
	}
}
