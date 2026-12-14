package podcastdata

import (
	"context"
	"net/url"
	"strconv"
	"strings"
)

// Client is the PodcastDataAPI client. Create one and reuse it.
type Client struct {
	core        *core
	Podcasts    *PodcastsService
	Episodes    *EpisodesService
	Categories  *CategoriesService
	Transcripts *TranscriptsService
}

// NewClient creates a client. The API key defaults to the PODCASTDATA_API_KEY environment variable.
func NewClient(options ...Option) (*Client, error) {
	core, err := newCore(options)
	if err != nil {
		return nil, err
	}
	return &Client{
		core:        core,
		Podcasts:    &PodcastsService{core: core},
		Episodes:    &EpisodesService{core: core},
		Categories:  &CategoriesService{core: core},
		Transcripts: &TranscriptsService{core: core},
	}, nil
}

// Search searches podcasts or episodes (GET /v1/search). Full-text search with filters. Results
// are the same objects as detail plus `highlight`; podcast names are spelling-corrected. Costs one
// request, including zero results. Search has its own rate limit, shared by all your keys, on top
// of the per-key limit.
func (c *Client) Search(ctx context.Context, params SearchParams) (*Page[SearchResult, SearchMeta], error) {
	return c.searchPage(ctx, params, nil)
}

// SearchAutoPaging iterates over every item of Search, fetching pages as needed.
func (c *Client) SearchAutoPaging(ctx context.Context, params SearchParams) *Iter[SearchResult] {
	return newIter(ctx, func(ctx context.Context, cursor *string) (*Page[SearchResult, SearchMeta], error) {
		return c.searchPage(ctx, params, cursor)
	})
}

func (c *Client) searchPage(ctx context.Context, params SearchParams, cursor *string) (*Page[SearchResult, SearchMeta], error) {
	query := url.Values{}
	query.Set("q", params.Q)
	if params.Type != nil {
		query.Set("type", string(*params.Type))
	}
	if len(params.OnlyIn) > 0 {
		query.Set("only_in", strings.Join(params.OnlyIn, ","))
	}
	if params.Sort != nil {
		query.Set("sort", string(*params.Sort))
	}
	if params.Limit != nil {
		query.Set("limit", strconv.FormatInt(*params.Limit, 10))
	}
	if params.Cursor != nil {
		query.Set("cursor", *params.Cursor)
	}
	if cursor != nil {
		query.Set("cursor", *cursor)
	}
	if len(params.Language) > 0 {
		query.Set("language", strings.Join(params.Language, ","))
	}
	if params.Explicit != nil {
		query.Set("explicit", strconv.FormatBool(*params.Explicit))
	}
	if len(params.Category) > 0 {
		query.Set("category", strings.Join(params.Category, ","))
	}
	if params.PublishedAfter != nil {
		query.Set("published_after", *params.PublishedAfter)
	}
	if params.PublishedBefore != nil {
		query.Set("published_before", *params.PublishedBefore)
	}
	if params.DurationMin != nil {
		query.Set("duration_min", strconv.FormatInt(*params.DurationMin, 10))
	}
	if params.DurationMax != nil {
		query.Set("duration_max", strconv.FormatInt(*params.DurationMax, 10))
	}
	if params.EpisodeType != nil {
		query.Set("episode_type", string(*params.EpisodeType))
	}
	if params.HasTranscript != nil {
		query.Set("has_transcript", strconv.FormatBool(*params.HasTranscript))
	}
	if len(params.PodcastID) > 0 {
		query.Set("podcast_id", strings.Join(params.PodcastID, ","))
	}
	if len(params.ExcludePodcastID) > 0 {
		query.Set("exclude_podcast_id", strings.Join(params.ExcludePodcastID, ","))
	}
	if params.UniquePodcasts != nil {
		query.Set("unique_podcasts", strconv.FormatBool(*params.UniquePodcasts))
	}
	if params.EpisodeCountMin != nil {
		query.Set("episode_count_min", strconv.FormatInt(*params.EpisodeCountMin, 10))
	}
	if params.EpisodeCountMax != nil {
		query.Set("episode_count_max", strconv.FormatInt(*params.EpisodeCountMax, 10))
	}
	if params.Active != nil {
		query.Set("active", strconv.FormatBool(*params.Active))
	}
	page := &Page[SearchResult, SearchMeta]{}
	if sent := query.Get("cursor"); sent != "" {
		page.used = &sent
	}
	if err := c.core.do(ctx, request{method: "GET", path: "/v1/search", query: query}, page); err != nil {
		return nil, err
	}
	page.fetch = func(ctx context.Context, cursor *string) (*Page[SearchResult, SearchMeta], error) {
		return c.searchPage(ctx, params, cursor)
	}
	return page, nil
}

// PodcastsService groups the podcasts endpoints.
type PodcastsService struct {
	core *core
}

// Lookup finds a podcast by feed URL, podcast GUID, Apple Podcasts id or feed id (GET
// /v1/podcasts/lookup). Pass exactly one identifier. Returns the same podcast object as podcast
// detail, always the canonical podcast, with meta describing how it matched. Costs one request.
func (s *PodcastsService) Lookup(ctx context.Context, params LookupPodcastParams) (*LookupPodcastResponse, error) {
	query := url.Values{}
	if params.FeedURL != nil {
		query.Set("feed_url", *params.FeedURL)
	}
	if params.PodcastGUID != nil {
		query.Set("podcast_guid", *params.PodcastGUID)
	}
	if params.ItunesID != nil {
		query.Set("itunes_id", strconv.FormatInt(*params.ItunesID, 10))
	}
	if params.FeedID != nil {
		query.Set("feed_id", *params.FeedID)
	}
	out := &LookupPodcastResponse{}
	if err := s.core.do(ctx, request{method: "GET", path: "/v1/podcasts/lookup", query: query}, out); err != nil {
		return nil, err
	}
	return out, nil
}

// Batch gets up to 25 podcasts (POST /v1/podcasts/batch). Send exactly one of ids, feed_urls,
// podcast_guids or itunes_ids, up to 25 items. Each item comes back in request order with a status
// and the same podcast object as podcast detail. Costs one request per call. Starter and above.
func (s *PodcastsService) Batch(ctx context.Context, params BatchPodcastsParams) (*BatchPodcastsResponse, error) {
	out := &BatchPodcastsResponse{}
	if err := s.core.do(ctx, request{method: "POST", path: "/v1/podcasts/batch", body: params}, out); err != nil {
		return nil, err
	}
	return out, nil
}

// Get gets a podcast (GET /v1/podcasts/{podcast_id}). Publisher metadata, every feed with its
// health, and episode statistics for one podcast. Costs one request.
func (s *PodcastsService) Get(ctx context.Context, podcastID string) (*Podcast, error) {
	var out struct {
		Data *Podcast `json:"data"`
	}
	if err := s.core.do(ctx, request{method: "GET", path: "/v1/podcasts/" + url.PathEscape(podcastID)}, &out); err != nil {
		return nil, err
	}
	return out.Data, nil
}

// ListEpisodes lists the episodes of a podcast (GET /v1/podcasts/{podcast_id}/episodes). Episodes
// of one podcast, newest or oldest first, with cursor pagination and no depth limit. Merged
// duplicate episodes are excluded. Costs one request per page.
func (s *PodcastsService) ListEpisodes(ctx context.Context, podcastID string, params ListPodcastEpisodesParams) (*Page[EpisodeSummary, PageMeta], error) {
	return s.listEpisodesPage(ctx, podcastID, params, nil)
}

// ListEpisodesAutoPaging iterates over every item of ListEpisodes, fetching pages as needed.
func (s *PodcastsService) ListEpisodesAutoPaging(ctx context.Context, podcastID string, params ListPodcastEpisodesParams) *Iter[EpisodeSummary] {
	return newIter(ctx, func(ctx context.Context, cursor *string) (*Page[EpisodeSummary, PageMeta], error) {
		return s.listEpisodesPage(ctx, podcastID, params, cursor)
	})
}

func (s *PodcastsService) listEpisodesPage(ctx context.Context, podcastID string, params ListPodcastEpisodesParams, cursor *string) (*Page[EpisodeSummary, PageMeta], error) {
	query := url.Values{}
	if params.Limit != nil {
		query.Set("limit", strconv.FormatInt(*params.Limit, 10))
	}
	if params.Sort != nil {
		query.Set("sort", string(*params.Sort))
	}
	if params.Cursor != nil {
		query.Set("cursor", *params.Cursor)
	}
	if cursor != nil {
		query.Set("cursor", *cursor)
	}
	if params.PublishedAfter != nil {
		query.Set("published_after", *params.PublishedAfter)
	}
	if params.PublishedBefore != nil {
		query.Set("published_before", *params.PublishedBefore)
	}
	page := &Page[EpisodeSummary, PageMeta]{}
	if sent := query.Get("cursor"); sent != "" {
		page.used = &sent
	}
	if err := s.core.do(ctx, request{method: "GET", path: "/v1/podcasts/" + url.PathEscape(podcastID) + "/episodes", query: query}, page); err != nil {
		return nil, err
	}
	page.fetch = func(ctx context.Context, cursor *string) (*Page[EpisodeSummary, PageMeta], error) {
		return s.listEpisodesPage(ctx, podcastID, params, cursor)
	}
	return page, nil
}

// EpisodesService groups the episodes endpoints.
type EpisodesService struct {
	core *core
}

// Lookup finds an episode by its GUID (GET /v1/episodes/lookup). Pass the episode guid and exactly
// one of podcast_id, feed_id or feed_url (GUIDs repeat across podcasts). Returns the same episode
// object as episode detail. Costs one request.
func (s *EpisodesService) Lookup(ctx context.Context, params LookupEpisodeParams) (*LookupEpisodeResponse, error) {
	query := url.Values{}
	query.Set("guid", params.GUID)
	if params.PodcastID != nil {
		query.Set("podcast_id", *params.PodcastID)
	}
	if params.FeedID != nil {
		query.Set("feed_id", *params.FeedID)
	}
	if params.FeedURL != nil {
		query.Set("feed_url", *params.FeedURL)
	}
	out := &LookupEpisodeResponse{}
	if err := s.core.do(ctx, request{method: "GET", path: "/v1/episodes/lookup", query: query}, out); err != nil {
		return nil, err
	}
	return out, nil
}

// ListLatest lists the latest episodes across podcasts (GET /v1/episodes). Newest first, across
// every podcast or up to 100 you name, with the same filters as search. Episodes dated more than
// an hour ahead are left out. Costs one request per page.
func (s *EpisodesService) ListLatest(ctx context.Context, params ListLatestEpisodesParams) (*Page[EpisodeSummary, PageMeta], error) {
	return s.listLatestPage(ctx, params, nil)
}

// ListLatestAutoPaging iterates over every item of ListLatest, fetching pages as needed.
func (s *EpisodesService) ListLatestAutoPaging(ctx context.Context, params ListLatestEpisodesParams) *Iter[EpisodeSummary] {
	return newIter(ctx, func(ctx context.Context, cursor *string) (*Page[EpisodeSummary, PageMeta], error) {
		return s.listLatestPage(ctx, params, cursor)
	})
}

func (s *EpisodesService) listLatestPage(ctx context.Context, params ListLatestEpisodesParams, cursor *string) (*Page[EpisodeSummary, PageMeta], error) {
	query := url.Values{}
	if len(params.PodcastID) > 0 {
		query.Set("podcast_id", strings.Join(params.PodcastID, ","))
	}
	if params.Limit != nil {
		query.Set("limit", strconv.FormatInt(*params.Limit, 10))
	}
	if params.Cursor != nil {
		query.Set("cursor", *params.Cursor)
	}
	if cursor != nil {
		query.Set("cursor", *cursor)
	}
	if len(params.Language) > 0 {
		query.Set("language", strings.Join(params.Language, ","))
	}
	if params.Explicit != nil {
		query.Set("explicit", strconv.FormatBool(*params.Explicit))
	}
	if len(params.Category) > 0 {
		query.Set("category", strings.Join(params.Category, ","))
	}
	if params.PublishedAfter != nil {
		query.Set("published_after", *params.PublishedAfter)
	}
	if params.PublishedBefore != nil {
		query.Set("published_before", *params.PublishedBefore)
	}
	if params.DurationMin != nil {
		query.Set("duration_min", strconv.FormatInt(*params.DurationMin, 10))
	}
	if params.DurationMax != nil {
		query.Set("duration_max", strconv.FormatInt(*params.DurationMax, 10))
	}
	if params.EpisodeType != nil {
		query.Set("episode_type", string(*params.EpisodeType))
	}
	if params.HasTranscript != nil {
		query.Set("has_transcript", strconv.FormatBool(*params.HasTranscript))
	}
	page := &Page[EpisodeSummary, PageMeta]{}
	if sent := query.Get("cursor"); sent != "" {
		page.used = &sent
	}
	if err := s.core.do(ctx, request{method: "GET", path: "/v1/episodes", query: query}, page); err != nil {
		return nil, err
	}
	page.fetch = func(ctx context.Context, cursor *string) (*Page[EpisodeSummary, PageMeta], error) {
		return s.listLatestPage(ctx, params, cursor)
	}
	return page, nil
}

// Batch gets up to 25 episodes (POST /v1/episodes/batch). Up to 25 episode ids. Each comes back in
// request order with a status and the same episode object as episode detail. Costs one request per
// call. Starter and above.
func (s *EpisodesService) Batch(ctx context.Context, params BatchEpisodesParams) (*BatchEpisodesResponse, error) {
	out := &BatchEpisodesResponse{}
	if err := s.core.do(ctx, request{method: "POST", path: "/v1/episodes/batch", body: params}, out); err != nil {
		return nil, err
	}
	return out, nil
}

// Get gets an episode (GET /v1/episodes/{episode_id}). One episode with its podcast summary,
// people, funding, alternate media, chapters link and transcript metadata. Costs one request.
func (s *EpisodesService) Get(ctx context.Context, episodeID string) (*Episode, error) {
	var out struct {
		Data *Episode `json:"data"`
	}
	if err := s.core.do(ctx, request{method: "GET", path: "/v1/episodes/" + url.PathEscape(episodeID)}, &out); err != nil {
		return nil, err
	}
	return out.Data, nil
}

// CategoriesService groups the categories endpoints.
type CategoriesService struct {
	core *core
}

// List lists categories (GET /v1/categories). Every category slug that podcasts carry and the
// category filters accept. Needs an API key; not billed.
func (s *CategoriesService) List(ctx context.Context) ([]Category, error) {
	var out struct {
		Data []Category `json:"data"`
	}
	if err := s.core.do(ctx, request{method: "GET", path: "/v1/categories"}, &out); err != nil {
		return nil, err
	}
	return out.Data, nil
}

// TranscriptsService groups the transcripts endpoints.
type TranscriptsService struct {
	core *core
}

// Get gets a transcript (GET /v1/transcripts/{transcript_id}). Transcript metadata, and with
// include=segments its parsed text with timings and speakers. Costs one request.
func (s *TranscriptsService) Get(ctx context.Context, transcriptID string, params GetTranscriptParams) (*Transcript, error) {
	query := url.Values{}
	if params.Include != nil {
		query.Set("include", string(*params.Include))
	}
	var out struct {
		Data *Transcript `json:"data"`
	}
	if err := s.core.do(ctx, request{method: "GET", path: "/v1/transcripts/" + url.PathEscape(transcriptID), query: query}, &out); err != nil {
		return nil, err
	}
	return out.Data, nil
}
