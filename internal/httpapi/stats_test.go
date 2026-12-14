package httpapi

import (
	"net/http"
	"testing"
)

func TestUserStatsAggregatesPagesBlocksWordsAndTags(t *testing.T) {
	admin, _ := setupAPI(t)
	status, before := admin.json(http.MethodGet, "/api/me/stats", nil)
	if status != http.StatusOK {
		t.Fatalf("baseline stats: %d %v", status, before)
	}
	beforeTotals, _ := before["totals"].(map[string]any)
	beforePages, _ := before["pages"].([]any)
	basePages := int(beforeTotals["pages"].(float64))
	baseWords := int(beforeTotals["words"].(float64))
	baseBlocks := int(beforeTotals["blocks"].(float64))
	baseTags := int(beforeTotals["tags"].(float64))
	baseTrashed := int(beforeTotals["trashed"].(float64))

	status, page := admin.json(http.MethodPost, "/api/pages", map[string]any{
		"title": "Statistics page",
		"tags":  []string{"alpha", "beta"},
	})
	if status != http.StatusCreated {
		t.Fatalf("create page: %d %v", status, page)
	}
	pageID, _ := page["id"].(string)

	status, _ = admin.json(http.MethodPut, "/api/pages/"+pageID+"/blocks", map[string]any{
		"blocks": []map[string]any{
			{"type": "text", "text": "one two three"},
			{"type": "heading1", "text": "four"},
		},
	})
	if status != http.StatusOK {
		t.Fatalf("save blocks: %d", status)
	}

	status, trashed := admin.json(http.MethodPost, "/api/pages", map[string]any{
		"title": "Trashed page",
		"tags":  []string{"alpha"},
	})
	if status != http.StatusCreated {
		t.Fatalf("create trashed page: %d %v", status, trashed)
	}
	trashedID, _ := trashed["id"].(string)
	if status, _ := admin.json(http.MethodDelete, "/api/pages/"+trashedID, nil); status != http.StatusOK {
		t.Fatalf("trash page: %d", status)
	}

	status, stats := admin.json(http.MethodGet, "/api/me/stats", nil)
	if status != http.StatusOK {
		t.Fatalf("stats: %d %v", status, stats)
	}

	totals, _ := stats["totals"].(map[string]any)
	if int(totals["pages"].(float64))-basePages != 1 {
		t.Fatalf("pages delta: %v", totals["pages"])
	}
	if int(totals["blocks"].(float64))-baseBlocks != 2 {
		t.Fatalf("blocks delta: %v", totals["blocks"])
	}
	if int(totals["words"].(float64))-baseWords != 4 {
		t.Fatalf("words delta: %v", int(totals["words"].(float64))-baseWords)
	}
	if int(totals["tags"].(float64))-baseTags != 2 {
		t.Fatalf("tags delta: %v", totals["tags"])
	}
	if int(totals["trashed"].(float64))-baseTrashed != 1 {
		t.Fatalf("trashed delta: %v", totals["trashed"])
	}

	pages, _ := stats["pages"].([]any)
	if len(pages) != len(beforePages)+1 {
		t.Fatalf("expected one more page: %v", len(pages))
	}
	var first map[string]any
	for _, item := range pages {
		candidate, _ := item.(map[string]any)
		if candidate["id"] == pageID {
			first = candidate
			break
		}
	}
	if first == nil {
		t.Fatalf("page %s missing from stats", pageID)
	}
	if first["words"] != float64(4) || first["blocks"] != float64(2) {
		t.Fatalf("page counts: %v", first)
	}
	if first["characters"] != float64(17) {
		t.Fatalf("characters: %v", first["characters"])
	}
}
