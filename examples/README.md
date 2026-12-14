# Example

`quickstart/main.go` searches for episodes with transcript text, takes the first one whose transcript is available, then prints its podcast, that podcast's five latest episodes and the first lines of the transcript. It takes a search query as its only argument (default `history`).

## Run it

You need Go 1.21 or newer and an API key from [podcastdataapi.com](https://podcastdataapi.com).

From a clone of this repository:

```sh
export PODCASTDATA_API_KEY=your_key
go run ./examples/quickstart "gardening"
```

In your own module, `go get github.com/cambrixapi/podcast-data-go` and copy `main.go`.

The output looks like this (the episode and text depend on the query and today's catalog):

```text
Podcast: <podcast title> (pod_…)
Latest episodes:
  2026-12-11  <episode title>
  …
Transcript of "<episode title>":
  [00:00] <first line of the transcript>
  …
```

When no episode matching the query has transcript text yet, it prints `No episode with transcript text found for "<query>".`

An error from the API prints `API error <status> <code>: <message>` and exits with status 1, for example with status 401 when the key is wrong.
