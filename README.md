# PodcastDataAPI Go library

The official Go client for [PodcastDataAPI](https://podcastdataapi.com): podcast and episode metadata from publishers' RSS feeds, transcripts, and full-text search. Typed, standard library only.

See the [API documentation](https://podcastdataapi.com/documentation) for every endpoint, field and error code, and [pkg.go.dev](https://pkg.go.dev/github.com/cambrixapi/podcast-data-go) for the package reference.

## Requirements

Go 1.21 or newer. No dependencies outside the standard library.

## Install

```sh
go get github.com/cambrixapi/podcast-data-go
```

## Usage

```go
package main

import (
	"context"
	"fmt"
	"log"

	podcastdata "github.com/cambrixapi/podcast-data-go"
)

func main() {
	ctx := context.Background()
	client, err := podcastdata.NewClient()
	if err != nil {
		log.Fatal(err)
	}

	results, err := client.Search(ctx, podcastdata.SearchParams{
		Q:        "gardening",
		Type:     podcastdata.Ptr(podcastdata.SearchTypePodcast),
		Language: []string{"en"},
		Limit:    podcastdata.Int(5),
	})
	if err != nil {
		log.Fatal(err)
	}
	for _, result := range results.Data {
		if result.Podcast != nil && result.Podcast.Title != nil {
			fmt.Println(result.Podcast.ID, *result.Podcast.Title)
		}
	}
	if len(results.Data) == 0 || results.Data[0].Podcast == nil {
		return
	}

	podcast, err := client.Podcasts.Get(ctx, results.Data[0].Podcast.ID)
	if err != nil {
		log.Fatal(err)
	}
	episodes := client.Podcasts.ListEpisodesAutoPaging(ctx, podcast.ID, podcastdata.ListPodcastEpisodesParams{Limit: podcastdata.Int(100)})
	for episodes.Next() {
		fmt.Println(episodes.Current().ID)
	}
	if err := episodes.Err(); err != nil {
		log.Fatal(err)
	}
}
```

## Example

[`examples/`](https://github.com/cambrixapi/podcast-data-go/tree/main/examples) has a complete program that finds an episode with transcript text, then prints its podcast, the podcast's latest episodes and the start of the transcript, with the steps to run it.

## Configuration

`NewClient` takes options:

```go
client, err := podcastdata.NewClient(
	podcastdata.WithAPIKey(os.Getenv("PODCASTDATA_API_KEY")),
	podcastdata.WithBaseURL("https://api.podcastdataapi.com"),
	podcastdata.WithTimeout(20*time.Second),
	podcastdata.WithMaxRetries(5),
	podcastdata.WithHTTPClient(&http.Client{Transport: &http.Transport{Proxy: http.ProxyFromEnvironment}}),
)
```

| Option | Default | |
|---|---|---|
| `WithAPIKey` | the `PODCASTDATA_API_KEY` environment variable | Get a key at [podcastdataapi.com](https://podcastdataapi.com). `NewClient` returns an error when there is none. |
| `WithBaseURL` | `https://api.podcastdataapi.com` | |
| `WithTimeout` | 60 seconds | Covers each attempt, from connecting to reading the whole response. Must be positive. A deadline on `ctx` also applies. |
| `WithMaxRetries` | 2 | See [Retries](#retries). 0 turns retries off. |
| `WithHTTPClient` | `http.DefaultClient` | Your own `*http.Client`, for a proxy or custom transport. The library never follows redirects with it, so the API key is never sent to another host. |

A `Client` is safe for concurrent use; create one and reuse it.

## Methods

| Method | Endpoint | Description |
|---|---|---|
| `client.Podcasts.Lookup()` | `GET /v1/podcasts/lookup` | Find a podcast by feed URL, podcast GUID, Apple Podcasts id or feed id |
| `client.Episodes.Lookup()` | `GET /v1/episodes/lookup` | Find an episode by its GUID |
| `client.Search()` | `GET /v1/search` | Search podcasts or episodes |
| `client.Episodes.ListLatest()` | `GET /v1/episodes` | List the latest episodes across podcasts |
| `client.Categories.List()` | `GET /v1/categories` | List categories |
| `client.Podcasts.Batch()` | `POST /v1/podcasts/batch` | Get up to 25 podcasts |
| `client.Episodes.Batch()` | `POST /v1/episodes/batch` | Get up to 25 episodes |
| `client.Podcasts.Get()` | `GET /v1/podcasts/{podcast_id}` | Get a podcast |
| `client.Podcasts.ListEpisodes()` | `GET /v1/podcasts/{podcast_id}/episodes` | List the episodes of a podcast |
| `client.Episodes.Get()` | `GET /v1/episodes/{episode_id}` | Get an episode |
| `client.Transcripts.Get()` | `GET /v1/transcripts/{transcript_id}` | Get a transcript |

Every method takes a `context.Context` first. `Get` and `List` methods return the data itself (a `*Podcast`, a `[]Category`), and list methods a `*Page`. `Lookup` and `Batch` return the whole response: the result in `Data` and details in `Meta` (how the identifier matched; how many ids were found):

```go
found, err := client.Podcasts.Lookup(ctx, podcastdata.LookupPodcastParams{FeedURL: podcastdata.String(podcast.Feeds[0].URL)})
if err != nil {
	log.Fatal(err)
}
fmt.Println(found.Meta.MatchedBy, found.Data.ID)

batch, err := client.Podcasts.Batch(ctx, podcastdata.BatchPodcastsParams{IDs: []string{podcast.ID}})
if err != nil {
	log.Fatal(err)
}
for _, item := range batch.Data {
	fmt.Println(item.Requested, item.Status)
}
```

Optional parameters are pointers: use `podcastdata.String`, `podcastdata.Int`, `podcastdata.Bool` or `podcastdata.Ptr`. Fields the API may send as `null` are pointers too. Dates are ISO 8601 strings. Enum fields have their own string types, with the known values as constants (`podcastdata.PodcastTypeEpisodic`); a value added later still parses.

A search result is a `SearchResult` with either `Episode` or `Podcast` set, chosen by `Object`; a kind added after this release leaves both nil.

## Pagination

List methods return one `*Page`; their `AutoPaging` variants walk every page:

```go
page, err := client.Episodes.ListLatest(ctx, podcastdata.ListLatestEpisodesParams{Limit: podcastdata.Int(50)})
if err != nil {
	log.Fatal(err)
}
for _, episode := range page.Data {
	fmt.Println(episode.ID)
}
if page.HasNextPage() {
	next, err := page.GetNextPage(ctx)
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println(len(next.Data), "more")
}

iter := client.Episodes.ListLatestAutoPaging(ctx, podcastdata.ListLatestEpisodesParams{PodcastID: []string{podcast.ID}})
for iter.Next() {
	fmt.Println(iter.Current().ID)
}
if err := iter.Err(); err != nil {
	log.Fatal(err)
}
```

`GetNextPage` returns `podcastdata.ErrNoMorePages` when `HasNextPage` is false.

## Errors

API errors are `*podcastdata.Error` with `Status`, `Code` (e.g. `podcast_not_found`), `Message` and `Param`, plus `Candidates` (the matching podcasts, on `ambiguous_identifier`) and the response `Header`. `Type()` names the kind:

| Status | Type() |
|---|---|
| 400 | `BadRequestError` |
| 401 | `AuthenticationError` |
| 403 | `PermissionDeniedError` |
| 404 | `NotFoundError` |
| 409 | `ConflictError` |
| 429 | `RateLimitError` |
| 5xx | `InternalServerError` |
| other, or a success response that isn't JSON | `APIError` |

When no response arrives the error is `*podcastdata.APIConnectionError` or `*podcastdata.APITimeoutError` (which `errors.As` also matches as an `*APIConnectionError`). A cancelled `ctx` returns `ctx.Err()`.

```go
_, err = client.Podcasts.Get(ctx, "pod_00000000000000000000000000")
var apiErr *podcastdata.Error
if errors.As(err, &apiErr) && apiErr.Status == 404 {
	fmt.Println(apiErr.Code)
}
```

## Retries

Connection errors, timeouts, `408`, `429` (except `quota_exceeded`) and 5xx responses are retried twice with exponential backoff. When the API sends `Retry-After`, the client waits that long; if it is over 60 seconds, the error is returned at once instead.

A merged podcast, episode or transcript (`308`) is followed once to its canonical id, and only on the API's own host.

## Versioning

Semantic versioning: new API fields and endpoints are minor releases. See the [changelog](https://github.com/cambrixapi/podcast-data-go/blob/main/CHANGELOG.md).

## Contributing

This library is generated from the [PodcastDataAPI OpenAPI file](https://api.podcastdataapi.com/openapi.yaml), so changes are made in the generator rather than here. Report bugs and requests in [issues](https://github.com/cambrixapi/podcast-data-go/issues); see [CONTRIBUTING.md](https://github.com/cambrixapi/podcast-data-go/blob/main/CONTRIBUTING.md).

## Security

See [SECURITY.md](https://github.com/cambrixapi/podcast-data-go/blob/main/SECURITY.md).
