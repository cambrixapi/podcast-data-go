// Package podcastdata is the official Go client for PodcastDataAPI: podcast and episode metadata
// from publishers' RSS feeds, transcripts, and full-text search.
//
// Create a Client with NewClient and call its methods; the API key defaults to the
// PODCASTDATA_API_KEY environment variable. API errors are *Error; see Error.Type for the kinds.
// List methods return a *Page, and their AutoPaging variants return an *Iter over every item.
//
// API documentation: https://podcastdataapi.com/documentation
package podcastdata
