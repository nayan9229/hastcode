package builder

import "slices"

func init() {
	// After the page index (5), before the sitemap (30) and IndexNow (50),
	// which both read it.
	registerStep(phaseWrite, 6, "unlist later listing pages", unlistLaterListingPages)
}

// unlistLaterListingPages keeps page 2 and up of every paginated listing
// out of sitemap.xml and the IndexNow request. Their contents shift on
// almost every Release, so listing or pinging them spends crawls on pages
// whose Pieces are already listed on their own. The pages stay written,
// indexable and linked by rel prev/next. The manifest keeps them, so one
// that disappears is not pinged as gone either.
func unlistLaterListingPages(s *site) error {
	s.index.pages = slices.DeleteFunc(s.index.pages, func(p indexedPage) bool {
		return isLaterListingPage(p.canonical)
	})
	s.index.changed = slices.DeleteFunc(s.index.changed, isLaterListingPage)
	return nil
}
