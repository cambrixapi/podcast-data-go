package podcastdata

import "encoding/json"

// PodcastType is a value of the API's podcast type field. New values may be added.
type PodcastType string

// PodcastType values the API sends today.
const (
	PodcastTypeEpisodic PodcastType = "episodic"
	PodcastTypeSerial   PodcastType = "serial"
)

// PodcastProvenance is a value of the API's podcast provenance field. New values may be added.
//
// Whether this is the publisher's own podcast. `real`: the publisher's podcast, or no evidence
// otherwise. `copy`: the same title and episodes as an earlier, better established podcast, such
// as a re-upload by someone else or a feed the publisher replaced; `duplicate_of` names that
// podcast. `junk`: no playable audio, or placeholder episode titles. Copies and junk are left out
// of search and /v1/episodes; this object and its episode list still work.
type PodcastProvenance string

// PodcastProvenance values the API sends today.
const (
	PodcastProvenanceReal PodcastProvenance = "real"
	PodcastProvenanceCopy PodcastProvenance = "copy"
	PodcastProvenanceJunk PodcastProvenance = "junk"
)

// FeedStatus is a value of the API's feed status field. New values may be added.
//
// Whether we can retrieve the feed: active (fetching normally), failing (fetches are being
// retried) or inactive (blocked or disabled). It does not describe how often the podcast
// publishes.
type FeedStatus string

// FeedStatus values the API sends today.
const (
	FeedStatusActive   FeedStatus = "active"
	FeedStatusFailing  FeedStatus = "failing"
	FeedStatusInactive FeedStatus = "inactive"
)

// LookupMatch is a value of the API's lookup match field. New values may be added.
//
// How the identifier matched: feed_url (exact), final_url (the feed's redirect target),
// normalized_feed_url (http/https, www, trailing-slash or letter-case variant), podcast_guid,
// itunes_id, feed_id or podcast_id.
type LookupMatch string

// LookupMatch values the API sends today.
const (
	LookupMatchFeedURL           LookupMatch = "feed_url"
	LookupMatchFinalURL          LookupMatch = "final_url"
	LookupMatchNormalizedFeedURL LookupMatch = "normalized_feed_url"
	LookupMatchPodcastGUID       LookupMatch = "podcast_guid"
	LookupMatchItunesID          LookupMatch = "itunes_id"
	LookupMatchFeedID            LookupMatch = "feed_id"
	LookupMatchPodcastID         LookupMatch = "podcast_id"
)

// EpisodeType is a value of the API's episode type field. New values may be added.
//
// itunes:episodeType; `full` when the feed omits it, null for values outside the spec.
type EpisodeType string

// EpisodeType values the API sends today.
const (
	EpisodeTypeFull    EpisodeType = "full"
	EpisodeTypeTrailer EpisodeType = "trailer"
	EpisodeTypeBonus   EpisodeType = "bonus"
)

// TranscriptSummaryKind is a value of the API's transcript summary kind field. New values may be
// added.
type TranscriptSummaryKind string

// TranscriptSummaryKind values the API sends today.
const (
	TranscriptSummaryKindTranscript TranscriptSummaryKind = "transcript"
	TranscriptSummaryKindCaptions   TranscriptSummaryKind = "captions"
)

// TranscriptSummaryStatus is a value of the API's transcript summary status field. New values may
// be added.
//
// available: parsed text can be fetched from the transcript endpoint. pending: not fetched or
// parsed yet, or being retried. unavailable: unsupported format or blocked.
type TranscriptSummaryStatus string

// TranscriptSummaryStatus values the API sends today.
const (
	TranscriptSummaryStatusAvailable   TranscriptSummaryStatus = "available"
	TranscriptSummaryStatusPending     TranscriptSummaryStatus = "pending"
	TranscriptSummaryStatusUnavailable TranscriptSummaryStatus = "unavailable"
)

// SearchType is a value of the API's search type field. New values may be added.
type SearchType string

// SearchType values the API sends today.
const (
	SearchTypeEpisode SearchType = "episode"
	SearchTypePodcast SearchType = "podcast"
)

// SearchSort is a value of the API's search sort field. New values may be added.
type SearchSort string

// SearchSort values the API sends today.
const (
	SearchSortRelevance SearchSort = "relevance"
	SearchSortNewest    SearchSort = "newest"
)

// SearchMetaMatched is a value of the API's search meta matched field. New values may be added.
//
// all_words: every word matched. most_words: nothing matched every word, so about 60% of them had
// to match. corrected: podcast names after spelling correction.
type SearchMetaMatched string

// SearchMetaMatched values the API sends today.
const (
	SearchMetaMatchedAllWords  SearchMetaMatched = "all_words"
	SearchMetaMatchedMostWords SearchMetaMatched = "most_words"
	SearchMetaMatchedCorrected SearchMetaMatched = "corrected"
)

// PodcastBatchItemStatus is a value of the API's podcast batch item status field. New values may
// be added.
//
// found: `podcast` is set (the canonical podcast if the id was merged). ambiguous: several
// podcasts share the GUID; `candidates` lists them.
type PodcastBatchItemStatus string

// PodcastBatchItemStatus values the API sends today.
const (
	PodcastBatchItemStatusFound     PodcastBatchItemStatus = "found"
	PodcastBatchItemStatusNotFound  PodcastBatchItemStatus = "not_found"
	PodcastBatchItemStatusAmbiguous PodcastBatchItemStatus = "ambiguous"
)

// EpisodeBatchItemStatus is a value of the API's episode batch item status field. New values may
// be added.
//
// found: `episode` is set (the canonical episode if the id was merged).
type EpisodeBatchItemStatus string

// EpisodeBatchItemStatus values the API sends today.
const (
	EpisodeBatchItemStatusFound    EpisodeBatchItemStatus = "found"
	EpisodeBatchItemStatusNotFound EpisodeBatchItemStatus = "not_found"
)

// ListPodcastEpisodesSort is a value of the API's list podcast episodes sort field. New values may
// be added.
type ListPodcastEpisodesSort string

// ListPodcastEpisodesSort values the API sends today.
const (
	ListPodcastEpisodesSortNewest ListPodcastEpisodesSort = "newest"
	ListPodcastEpisodesSortOldest ListPodcastEpisodesSort = "oldest"
)

// SearchResult is one of EpisodeSearchResult or PodcastSearchResult, chosen by Object. The field for a kind
// added after this release stays nil; MarshalJSON still writes the result as the API sent it.
type SearchResult struct {
	Object  string
	Episode *EpisodeSearchResult
	Podcast *PodcastSearchResult
	raw     json.RawMessage
}

// UnmarshalJSON reads a result and sets the field that matches its object.
func (u *SearchResult) UnmarshalJSON(data []byte) error {
	var head struct {
		Value string `json:"object"`
	}
	if err := json.Unmarshal(data, &head); err != nil {
		return err
	}
	*u = SearchResult{Object: head.Value, raw: append(json.RawMessage(nil), data...)}
	switch head.Value {
	case "episode":
		u.Episode = &EpisodeSearchResult{}
		return json.Unmarshal(data, u.Episode)
	case "podcast":
		u.Podcast = &PodcastSearchResult{}
		return json.Unmarshal(data, u.Podcast)
	}
	return nil
}

// MarshalJSON writes the result with the API's field names.
func (u SearchResult) MarshalJSON() ([]byte, error) {
	switch {
	case u.Episode != nil:
		return json.Marshal(u.Episode)
	case u.Podcast != nil:
		return json.Marshal(u.Podcast)
	case u.raw != nil:
		return u.raw, nil
	}
	return []byte("null"), nil
}

// LookupPodcastResponse is the API's lookup podcast response object.
type LookupPodcastResponse struct {
	Data Podcast                   `json:"data"`
	Meta LookupPodcastResponseMeta `json:"meta"`
}

// Podcast is the API's podcast object.
type Podcast struct {
	ID       string  `json:"id"`
	Object   string  `json:"object"`
	Title    *string `json:"title"`
	Subtitle *string `json:"subtitle"`
	// Plain text; publisher HTML is removed.
	Description *string `json:"description"`
	// Primary BCP-47 language subtag.
	Language *string      `json:"language"`
	Explicit *bool        `json:"explicit"`
	Type     *PodcastType `json:"type"`
	// True when the feed declares that no more episodes will be published.
	IsComplete bool    `json:"is_complete"`
	WebsiteURL *string `json:"website_url"`
	AuthorName *string `json:"author_name"`
	OwnerName  *string `json:"owner_name"`
	// Contact email the publisher declares in the feed (itunes:owner). Paid plans only; null on Free.
	// Shared hosting placeholder addresses are null on every plan.
	OwnerEmail  *string            `json:"owner_email"`
	Copyright   *string            `json:"copyright"`
	Artwork     *PodcastArtwork    `json:"artwork"`
	Identifiers PodcastIdentifiers `json:"identifiers"`
	// Whether this is the publisher's own podcast. `real`: the publisher's podcast, or no evidence
	// otherwise. `copy`: the same title and episodes as an earlier, better established podcast, such
	// as a re-upload by someone else or a feed the publisher replaced; `duplicate_of` names that
	// podcast. `junk`: no playable audio, or placeholder episode titles. Copies and junk are left out
	// of search and /v1/episodes; this object and its episode list still work.
	Provenance PodcastProvenance `json:"provenance"`
	// Set when `provenance` is `copy`: the id of the podcast this one copies.
	DuplicateOf *string           `json:"duplicate_of"`
	Categories  []CategorySummary `json:"categories"`
	// People the publisher declares with Podcasting 2.0 <podcast:person> tags. Empty when the feed
	// declares none, which is common for large commercial shows; hosts are not inferred from
	// descriptions.
	People  []PodcastPerson      `json:"people"`
	Funding []PodcastFundingItem `json:"funding"`
	// Every RSS feed resolved to this podcast, primary first, including feeds of podcasts merged into
	// it.
	Feeds []Feed `json:"feeds"`
	// Counted the same way as the episode list. Podcast responses are cached for up to 5 minutes, so
	// right after an episode becomes visible the list can be ahead.
	EpisodeStats PodcastEpisodeStats `json:"episode_stats"`
}

// PodcastArtwork is the API's podcast artwork object.
type PodcastArtwork struct {
	URL    string `json:"url"`
	Source string `json:"source"`
}

// PodcastIdentifiers is the API's podcast identifiers object.
type PodcastIdentifiers struct {
	PodcastGUID *string `json:"podcast_guid"`
	// Apple Podcasts id of one of the podcast's feeds (primary first), from public podcast
	// directories.
	ItunesID *int64 `json:"itunes_id"`
}

// CategorySummary is the API's category summary object.
type CategorySummary struct {
	Slug       string  `json:"slug"`
	Name       string  `json:"name"`
	ParentSlug *string `json:"parent_slug"`
}

// PodcastPerson is the API's podcast person object.
type PodcastPerson struct {
	ID   string `json:"id"`
	Name string `json:"name"`
	// Podcasting 2.0 role, for example host or guest.
	Role string `json:"role"`
	// Podcasting 2.0 group, for example cast or writing.
	Group string `json:"group"`
}

// PodcastFundingItem is the API's podcast funding item object.
type PodcastFundingItem struct {
	URL     string  `json:"url"`
	Message *string `json:"message"`
}

// Feed is the API's feed object.
type Feed struct {
	ID                  string     `json:"id"`
	Object              string     `json:"object"`
	PodcastID           string     `json:"podcast_id"`
	URL                 string     `json:"url"`
	Primary             bool       `json:"primary"`
	Status              FeedStatus `json:"status"`
	LastCheckedAt       *string    `json:"last_checked_at"`
	ConsecutiveFailures int64      `json:"consecutive_failures"`
}

// PodcastEpisodeStats is the API's podcast episode stats object.
//
// Counted the same way as the episode list. Podcast responses are cached for up to 5 minutes, so
// right after an episode becomes visible the list can be ahead.
type PodcastEpisodeStats struct {
	// Every undated episode plus every dated one up to an hour ahead, as the episode list returns
	// them.
	Total            int64   `json:"total"`
	FirstPublishedAt *string `json:"first_published_at"`
	// Newest dated episode, ignoring episodes dated more than an hour ahead.
	LatestPublishedAt *string `json:"latest_published_at"`
	// The episode at latest_published_at.
	LatestEpisodeID *string `json:"latest_episode_id"`
}

// LookupPodcastResponseMeta is the API's lookup podcast response meta object.
type LookupPodcastResponseMeta struct {
	MatchedBy LookupMatch `json:"matched_by"`
	// The feed that matched; null for podcast_guid matches on the podcast itself.
	MatchedFeedID *string `json:"matched_feed_id"`
}

// LookupEpisodeResponse is the API's lookup episode response object.
type LookupEpisodeResponse struct {
	Data Episode                   `json:"data"`
	Meta LookupEpisodeResponseMeta `json:"meta"`
}

// Episode is the API's episode object.
type Episode struct {
	ID        string         `json:"id"`
	Object    string         `json:"object"`
	PodcastID string         `json:"podcast_id"`
	Podcast   PodcastSummary `json:"podcast"`
	// The publisher's RSS GUID for the episode. When the feed gives the episode none, its audio URL,
	// as Apple Podcasts uses.
	GUID     string  `json:"guid"`
	Title    *string `json:"title"`
	Subtitle *string `json:"subtitle"`
	// Full description as plain text; publisher HTML is removed.
	Description     *string `json:"description"`
	PublishedAt     *string `json:"published_at"`
	DurationSeconds *int64  `json:"duration_seconds"`
	Explicit        *bool   `json:"explicit"`
	// itunes:episodeType; `full` when the feed omits it, null for values outside the spec.
	Type          *EpisodeType `json:"type"`
	SeasonNumber  *int64       `json:"season_number"`
	EpisodeNumber *int64       `json:"episode_number"`
	WebsiteURL    *string      `json:"website_url"`
	// Episode artwork; null when the episode has none of its own.
	ArtworkURL *string       `json:"artwork_url"`
	Media      *EpisodeMedia `json:"media"`
	// The feed whose values this episode currently reflects.
	FeedID     string  `json:"feed_id"`
	AuthorName *string `json:"author_name"`
	// People the publisher declares on this episode with <podcast:person> tags.
	People         []PodcastPerson             `json:"people"`
	Funding        []PodcastFundingItem        `json:"funding"`
	AlternateMedia []EpisodeAlternateMediaItem `json:"alternate_media"`
	// The publisher's chapters file (Podcasting 2.0 JSON chapters).
	Chapters *EpisodeChapters `json:"chapters"`
	// Publisher transcripts. Metadata only; the text is served by the transcript endpoint.
	Transcripts []TranscriptSummary `json:"transcripts"`
}

// PodcastSummary is the API's podcast summary object.
//
// Enough of the podcast to display an episode without another call.
type PodcastSummary struct {
	ID         string  `json:"id"`
	Title      *string `json:"title"`
	AuthorName *string `json:"author_name"`
	ArtworkURL *string `json:"artwork_url"`
}

// EpisodeMedia is the API's episode media object.
type EpisodeMedia struct {
	URL         string  `json:"url"`
	Type        *string `json:"type"`
	LengthBytes *int64  `json:"length_bytes"`
}

// EpisodeAlternateMediaItem is the API's episode alternate media item object.
type EpisodeAlternateMediaItem struct {
	URL         string  `json:"url"`
	Type        string  `json:"type"`
	LengthBytes *int64  `json:"length_bytes"`
	Bitrate     *int64  `json:"bitrate"`
	Height      *int64  `json:"height"`
	Language    *string `json:"language"`
	Default     *bool   `json:"default"`
}

// EpisodeChapters is the API's episode chapters object.
//
// The publisher's chapters file (Podcasting 2.0 JSON chapters).
type EpisodeChapters struct {
	URL  string `json:"url"`
	Type string `json:"type"`
}

// TranscriptSummary is the API's transcript summary object.
type TranscriptSummary struct {
	ID       string                `json:"id"`
	Language string                `json:"language"`
	Kind     TranscriptSummaryKind `json:"kind"`
	// available: parsed text can be fetched from the transcript endpoint. pending: not fetched or
	// parsed yet, or being retried. unavailable: unsupported format or blocked.
	Status TranscriptSummaryStatus `json:"status"`
	// Every transcript URL the publisher declared for this transcript, across its feeds, without
	// duplicates and sorted by URL. Declared links are not re-validated and may no longer resolve.
	Sources []TranscriptSummarySourcesItem `json:"sources"`
}

// TranscriptSummarySourcesItem is the API's transcript summary sources item object.
type TranscriptSummarySourcesItem struct {
	URL string `json:"url"`
	// MIME type exactly as the publisher declared it, e.g. text/vtt.
	Type *string `json:"type"`
}

// LookupEpisodeResponseMeta is the API's lookup episode response meta object.
type LookupEpisodeResponseMeta struct {
	MatchedBy        string      `json:"matched_by"`
	PodcastMatchedBy LookupMatch `json:"podcast_matched_by"`
}

// SearchResponse is the API's search response object.
type SearchResponse struct {
	// One type per response, chosen by `type`; each item says which with `object`.
	Data []SearchResult `json:"data"`
	Meta SearchMeta     `json:"meta"`
}

// EpisodeSearchResult is the API's episode search result object.
type EpisodeSearchResult struct {
	ID        string         `json:"id"`
	Object    string         `json:"object"`
	PodcastID string         `json:"podcast_id"`
	Podcast   PodcastSummary `json:"podcast"`
	// The publisher's RSS GUID for the episode. When the feed gives the episode none, its audio URL,
	// as Apple Podcasts uses.
	GUID     string  `json:"guid"`
	Title    *string `json:"title"`
	Subtitle *string `json:"subtitle"`
	// Full description as plain text; publisher HTML is removed.
	Description     *string `json:"description"`
	PublishedAt     *string `json:"published_at"`
	DurationSeconds *int64  `json:"duration_seconds"`
	Explicit        *bool   `json:"explicit"`
	// itunes:episodeType; `full` when the feed omits it, null for values outside the spec.
	Type          *EpisodeType `json:"type"`
	SeasonNumber  *int64       `json:"season_number"`
	EpisodeNumber *int64       `json:"episode_number"`
	WebsiteURL    *string      `json:"website_url"`
	// Episode artwork; null when the episode has none of its own.
	ArtworkURL *string                      `json:"artwork_url"`
	Media      *EpisodeMedia                `json:"media"`
	Highlight  EpisodeSearchResultHighlight `json:"highlight"`
}

// EpisodeSearchResultHighlight is the API's episode search result highlight object.
type EpisodeSearchResultHighlight struct {
	// HTML-escaped text with matched words wrapped in <em>; safe to insert as HTML. Null when this
	// field did not match.
	Title *string `json:"title"`
	// An excerpt of about 240 characters around the first match, HTML-escaped with <em> marks; falls
	// back to the start of the description.
	Description *string `json:"description"`
}

// PodcastSearchResult is the API's podcast search result object.
type PodcastSearchResult struct {
	ID       string  `json:"id"`
	Object   string  `json:"object"`
	Title    *string `json:"title"`
	Subtitle *string `json:"subtitle"`
	// Plain text; publisher HTML is removed.
	Description *string `json:"description"`
	// Primary BCP-47 language subtag.
	Language *string      `json:"language"`
	Explicit *bool        `json:"explicit"`
	Type     *PodcastType `json:"type"`
	// True when the feed declares that no more episodes will be published.
	IsComplete bool    `json:"is_complete"`
	WebsiteURL *string `json:"website_url"`
	AuthorName *string `json:"author_name"`
	OwnerName  *string `json:"owner_name"`
	// Contact email the publisher declares in the feed (itunes:owner). Paid plans only; null on Free.
	// Shared hosting placeholder addresses are null on every plan.
	OwnerEmail  *string            `json:"owner_email"`
	Copyright   *string            `json:"copyright"`
	Artwork     *PodcastArtwork    `json:"artwork"`
	Identifiers PodcastIdentifiers `json:"identifiers"`
	// Whether this is the publisher's own podcast. `real`: the publisher's podcast, or no evidence
	// otherwise. `copy`: the same title and episodes as an earlier, better established podcast, such
	// as a re-upload by someone else or a feed the publisher replaced; `duplicate_of` names that
	// podcast. `junk`: no playable audio, or placeholder episode titles. Copies and junk are left out
	// of search and /v1/episodes; this object and its episode list still work.
	Provenance PodcastProvenance `json:"provenance"`
	// Set when `provenance` is `copy`: the id of the podcast this one copies.
	DuplicateOf *string           `json:"duplicate_of"`
	Categories  []CategorySummary `json:"categories"`
	// People the publisher declares with Podcasting 2.0 <podcast:person> tags. Empty when the feed
	// declares none, which is common for large commercial shows; hosts are not inferred from
	// descriptions.
	People  []PodcastPerson      `json:"people"`
	Funding []PodcastFundingItem `json:"funding"`
	// Every RSS feed resolved to this podcast, primary first, including feeds of podcasts merged into
	// it.
	Feeds []Feed `json:"feeds"`
	// Counted the same way as the episode list. Podcast responses are cached for up to 5 minutes, so
	// right after an episode becomes visible the list can be ahead.
	EpisodeStats PodcastEpisodeStats          `json:"episode_stats"`
	Highlight    PodcastSearchResultHighlight `json:"highlight"`
}

// PodcastSearchResultHighlight is the API's podcast search result highlight object.
type PodcastSearchResultHighlight struct {
	// HTML-escaped text with matched words wrapped in <em>; safe to insert as HTML. Null when this
	// field did not match.
	Title *string `json:"title"`
	// HTML-escaped text with matched words wrapped in <em>; safe to insert as HTML. Null when this
	// field did not match.
	Author *string `json:"author"`
}

// SearchMeta is the API's search meta object.
type SearchMeta struct {
	// all_words: every word matched. most_words: nothing matched every word, so about 60% of them had
	// to match. corrected: podcast names after spelling correction.
	Matched SearchMetaMatched `json:"matched"`
	// Matching results, capped at 1,000 (the maximum depth).
	TotalEstimate int64   `json:"total_estimate"`
	HasMore       bool    `json:"has_more"`
	NextCursor    *string `json:"next_cursor"`
}

// ListLatestEpisodesResponse is the API's list latest episodes response object.
type ListLatestEpisodesResponse struct {
	Data []EpisodeSummary `json:"data"`
	Meta PageMeta         `json:"meta"`
}

// EpisodeSummary is the API's episode summary object.
type EpisodeSummary struct {
	ID        string         `json:"id"`
	Object    string         `json:"object"`
	PodcastID string         `json:"podcast_id"`
	Podcast   PodcastSummary `json:"podcast"`
	// The publisher's RSS GUID for the episode. When the feed gives the episode none, its audio URL,
	// as Apple Podcasts uses.
	GUID     string  `json:"guid"`
	Title    *string `json:"title"`
	Subtitle *string `json:"subtitle"`
	// Full description as plain text; publisher HTML is removed.
	Description     *string `json:"description"`
	PublishedAt     *string `json:"published_at"`
	DurationSeconds *int64  `json:"duration_seconds"`
	Explicit        *bool   `json:"explicit"`
	// itunes:episodeType; `full` when the feed omits it, null for values outside the spec.
	Type          *EpisodeType `json:"type"`
	SeasonNumber  *int64       `json:"season_number"`
	EpisodeNumber *int64       `json:"episode_number"`
	WebsiteURL    *string      `json:"website_url"`
	// Episode artwork; null when the episode has none of its own.
	ArtworkURL *string       `json:"artwork_url"`
	Media      *EpisodeMedia `json:"media"`
}

// PageMeta is the API's page meta object.
type PageMeta struct {
	HasMore bool `json:"has_more"`
	// Pass as `cursor` to fetch the next page; null on the last page.
	NextCursor *string `json:"next_cursor"`
}

// Category is the API's category object.
type Category struct {
	Slug       string  `json:"slug"`
	Name       string  `json:"name"`
	ParentSlug *string `json:"parent_slug"`
	Object     string  `json:"object"`
}

// BatchPodcastsResponse is the API's batch podcasts response object.
type BatchPodcastsResponse struct {
	// One item per requested identifier, in request order.
	Data []PodcastBatchItem        `json:"data"`
	Meta BatchPodcastsResponseMeta `json:"meta"`
}

// PodcastBatchItem is the API's podcast batch item object.
type PodcastBatchItem struct {
	// The identifier as sent.
	Requested string `json:"requested"`
	// found: `podcast` is set (the canonical podcast if the id was merged). ambiguous: several
	// podcasts share the GUID; `candidates` lists them.
	Status  PodcastBatchItemStatus `json:"status"`
	Podcast *Podcast               `json:"podcast"`
	// Podcasts sharing an ambiguous GUID (at most 20); empty otherwise.
	Candidates []PodcastCandidate `json:"candidates"`
}

// PodcastCandidate is the API's podcast candidate object.
//
// One of several podcasts sharing a GUID, with enough to choose between them.
type PodcastCandidate struct {
	ID    string  `json:"id"`
	Title *string `json:"title"`
	// The podcast's primary feed URL.
	FeedURL           *string `json:"feed_url"`
	EpisodeCount      int64   `json:"episode_count"`
	LatestPublishedAt *string `json:"latest_published_at"`
}

// BatchPodcastsResponseMeta is the API's batch podcasts response meta object.
type BatchPodcastsResponseMeta struct {
	Found     int64 `json:"found"`
	NotFound  int64 `json:"not_found"`
	Ambiguous int64 `json:"ambiguous"`
}

// BatchEpisodesResponse is the API's batch episodes response object.
type BatchEpisodesResponse struct {
	// One item per requested id, in request order.
	Data []EpisodeBatchItem        `json:"data"`
	Meta BatchEpisodesResponseMeta `json:"meta"`
}

// EpisodeBatchItem is the API's episode batch item object.
type EpisodeBatchItem struct {
	// The id as sent.
	Requested string `json:"requested"`
	// found: `episode` is set (the canonical episode if the id was merged).
	Status  EpisodeBatchItemStatus `json:"status"`
	Episode *Episode               `json:"episode"`
}

// BatchEpisodesResponseMeta is the API's batch episodes response meta object.
type BatchEpisodesResponseMeta struct {
	Found    int64 `json:"found"`
	NotFound int64 `json:"not_found"`
}

// ListPodcastEpisodesResponse is the API's list podcast episodes response object.
type ListPodcastEpisodesResponse struct {
	Data []EpisodeSummary `json:"data"`
	Meta PageMeta         `json:"meta"`
}

// Transcript is the API's transcript object.
type Transcript struct {
	ID       string                `json:"id"`
	Language string                `json:"language"`
	Kind     TranscriptSummaryKind `json:"kind"`
	// available: parsed text can be fetched from the transcript endpoint. pending: not fetched or
	// parsed yet, or being retried. unavailable: unsupported format or blocked.
	Status TranscriptSummaryStatus `json:"status"`
	// Every transcript URL the publisher declared for this transcript, across its feeds, without
	// duplicates and sorted by URL. Declared links are not re-validated and may no longer resolve.
	Sources   []TranscriptSummarySourcesItem `json:"sources"`
	Object    string                         `json:"object"`
	EpisodeID string                         `json:"episode_id"`
	Source    string                         `json:"source"`
	// Parsed text. Returned only with `include=segments`, when status is available; null otherwise.
	Segments []TranscriptSegment `json:"segments"`
}

// TranscriptSegment is the API's transcript segment object.
type TranscriptSegment struct {
	StartSeconds *float64 `json:"start_seconds"`
	EndSeconds   *float64 `json:"end_seconds"`
	Speaker      *string  `json:"speaker"`
	Text         string   `json:"text"`
}

func (m SearchMeta) cursor() (bool, *string) { return m.HasMore, m.NextCursor }

func (m PageMeta) cursor() (bool, *string) { return m.HasMore, m.NextCursor }

// LookupPodcastParams are the parameters of PodcastsService.Lookup.
type LookupPodcastParams struct {
	// An http(s) RSS feed URL. Matched exactly, then against the feed's redirect target, then
	// http/https, www and trailing-slash variants, then ignoring letter case when that leaves one
	// podcast.
	FeedURL *string `json:"feed_url,omitempty"`
	// The Podcasting 2.0 <podcast:guid>.
	PodcastGUID *string `json:"podcast_guid,omitempty"`
	// An Apple Podcasts id, the number in an Apple Podcasts link (…/id152249110).
	ItunesID *int64 `json:"itunes_id,omitempty"`
	// One of our feed ids (`feed_…`), from podcast.feeds.
	FeedID *string `json:"feed_id,omitempty"`
}

// LookupEpisodeParams are the parameters of EpisodesService.Lookup.
type LookupEpisodeParams struct {
	// The episode's RSS <guid>.
	GUID string `json:"guid"`
	// Our podcast id (`pod_…`).
	PodcastID *string `json:"podcast_id,omitempty"`
	// Our feed id (`feed_…`).
	FeedID *string `json:"feed_id,omitempty"`
	// An http(s) RSS feed URL. Matched exactly, then against the feed's redirect target, then
	// http/https, www and trailing-slash variants, then ignoring letter case when that leaves one
	// podcast.
	FeedURL *string `json:"feed_url,omitempty"`
}

// SearchParams are the parameters of Client.Search.
type SearchParams struct {
	// Search text. Every word must match; if nothing does, about 60% of the words must (meta.matched
	// says which). Quote "a phrase" to require it.
	Q string `json:"q"`
	// Default episode. One type per call. To find episodes with a person, search episodes for their
	// name, e.g. q="jane doe".
	Type *SearchType `json:"type,omitempty"`
	// Comma list of fields to search. Episodes: title, description, people. Podcasts: title, author,
	// people. Default: all. Applies to type=episode,podcast; any other type returns 400
	// unsupported_parameter.
	OnlyIn []string `json:"only_in,omitempty"`
	// Default relevance. Applies to type=episode,podcast; any other type returns 400
	// unsupported_parameter.
	Sort *SearchSort `json:"sort,omitempty"`
	// Results per page, 1–100. Default 20. Results end at 1,000 deep.
	Limit *int64 `json:"limit,omitempty"`
	// `meta.next_cursor` from the previous page; only valid for the same search.
	Cursor *string `json:"cursor,omitempty"`
	// Comma list of language codes, e.g. en,es. Applies to type=episode,podcast; any other type
	// returns 400 unsupported_parameter.
	Language []string `json:"language,omitempty"`
	// true: only explicit; false: only not explicit. Applies to type=episode,podcast; any other type
	// returns 400 unsupported_parameter.
	Explicit *bool `json:"explicit,omitempty"`
	// Comma list of category slugs from /v1/categories. Applies to type=episode,podcast; any other
	// type returns 400 unsupported_parameter.
	Category []string `json:"category,omitempty"`
	// Episodes: published at or after. Podcasts: latest episode at or after. Applies to
	// type=episode,podcast; any other type returns 400 unsupported_parameter.
	PublishedAfter *string `json:"published_after,omitempty"`
	// Exclusive. Applies to type=episode,podcast; any other type returns 400 unsupported_parameter.
	PublishedBefore *string `json:"published_before,omitempty"`
	// Seconds. Applies to type=episode; any other type returns 400 unsupported_parameter.
	DurationMin *int64 `json:"duration_min,omitempty"`
	// Seconds. Applies to type=episode; any other type returns 400 unsupported_parameter.
	DurationMax *int64 `json:"duration_max,omitempty"`
	// Only episodes of this itunes:episodeType. Applies to type=episode; any other type returns 400
	// unsupported_parameter.
	EpisodeType *EpisodeType `json:"episode_type,omitempty"`
	// Only episodes with a publisher transcript. Applies to type=episode; any other type returns 400
	// unsupported_parameter.
	HasTranscript *bool `json:"has_transcript,omitempty"`
	// Only these podcasts, up to 5 pod_ ids. Applies to type=episode; any other type returns 400
	// unsupported_parameter.
	PodcastID []string `json:"podcast_id,omitempty"`
	// Not these podcasts, up to 5 pod_ ids. Applies to type=episode; any other type returns 400
	// unsupported_parameter.
	ExcludePodcastID []string `json:"exclude_podcast_id,omitempty"`
	// At most one episode per podcast. Applies to type=episode; any other type returns 400
	// unsupported_parameter.
	UniquePodcasts *bool `json:"unique_podcasts,omitempty"`
	// Podcasts with at least this many episodes. Applies to type=podcast; any other type returns 400
	// unsupported_parameter.
	EpisodeCountMin *int64 `json:"episode_count_min,omitempty"`
	// Podcasts with at most this many episodes. Applies to type=podcast; any other type returns 400
	// unsupported_parameter.
	EpisodeCountMax *int64 `json:"episode_count_max,omitempty"`
	// Only podcasts whose feed currently works. Applies to type=podcast; any other type returns 400
	// unsupported_parameter.
	Active *bool `json:"active,omitempty"`
}

// ListLatestEpisodesParams are the parameters of EpisodesService.ListLatest.
type ListLatestEpisodesParams struct {
	// Only these podcasts, up to 100 comma-separated pod_ ids. With podcast_id there is no age limit;
	// without it, episodes from the last 30 days.
	PodcastID []string `json:"podcast_id,omitempty"`
	// Episodes per page, 1–100. Default 20.
	Limit *int64 `json:"limit,omitempty"`
	// `meta.next_cursor` from the previous page; only valid with the same filters. Episodes published
	// while you page do not shift pages.
	Cursor *string `json:"cursor,omitempty"`
	// Comma list of language codes, e.g. en,es.
	Language []string `json:"language,omitempty"`
	// true: only explicit; false: only not explicit.
	Explicit *bool `json:"explicit,omitempty"`
	// Comma list of category slugs from /v1/categories; a parent includes its children.
	Category []string `json:"category,omitempty"`
	// At or after this time. Without podcast_id, no earlier than 30 days ago.
	PublishedAfter *string `json:"published_after,omitempty"`
	// Exclusive.
	PublishedBefore *string `json:"published_before,omitempty"`
	// Seconds.
	DurationMin *int64 `json:"duration_min,omitempty"`
	// Seconds.
	DurationMax *int64 `json:"duration_max,omitempty"`
	// Only episodes of this itunes:episodeType.
	EpisodeType *EpisodeType `json:"episode_type,omitempty"`
	// Only episodes with a publisher transcript.
	HasTranscript *bool `json:"has_transcript,omitempty"`
}

// BatchPodcastsParams are the parameters of PodcastsService.Batch.
type BatchPodcastsParams struct {
	// Our podcast ids (`pod_…`).
	IDs []string `json:"ids,omitempty"`
	// RSS feed URLs, matched like /v1/podcasts/lookup.
	FeedURLs []string `json:"feed_urls,omitempty"`
	// Podcasting 2.0 <podcast:guid> values, matched like /v1/podcasts/lookup.
	PodcastGUIDs []string `json:"podcast_guids,omitempty"`
	// Apple Podcasts ids, matched like /v1/podcasts/lookup.
	ItunesIDs []int64 `json:"itunes_ids,omitempty"`
}

// BatchEpisodesParams are the parameters of EpisodesService.Batch.
type BatchEpisodesParams struct {
	// Our episode ids (`ep_…`).
	IDs []string `json:"ids"`
}

// ListPodcastEpisodesParams are the parameters of PodcastsService.ListEpisodes.
type ListPodcastEpisodesParams struct {
	// Episodes per page, 1–100. Default 20.
	Limit *int64 `json:"limit,omitempty"`
	// Default `newest`. Episodes without a publication date come last when sorting newest first and
	// first when sorting oldest first.
	Sort *ListPodcastEpisodesSort `json:"sort,omitempty"`
	// `meta.next_cursor` from the previous page. Only valid with the same podcast, sort and date
	// filters.
	Cursor *string `json:"cursor,omitempty"`
	// Only episodes published at or after this RFC 3339 time. Undated episodes are excluded when any
	// date filter is set.
	PublishedAfter *string `json:"published_after,omitempty"`
	// Only episodes published before this RFC 3339 time.
	PublishedBefore *string `json:"published_before,omitempty"`
}

// GetTranscriptParams are the parameters of TranscriptsService.Get.
type GetTranscriptParams struct {
	// `segments` returns the parsed text.
	Include *string `json:"include,omitempty"`
}
