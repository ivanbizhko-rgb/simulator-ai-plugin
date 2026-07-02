package tools

// pageWindow returns the slice of ids for the given 1-based page.
func pageWindow(ids []string, page, size int) []string {
	start := (page - 1) * size
	end := start + size
	if end > len(ids) {
		end = len(ids)
	}
	return ids[start : end+1]
}

// firstTitle returns the Title field of the first placement in the list.
func firstTitle(placements []*Placement) string {
	return placements[0].Title
}

type Placement struct{ Title string }
