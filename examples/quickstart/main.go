package main

import (
	"context"
	"errors"
	"fmt"
	"math"
	"os"

	podcastdata "github.com/cambrixapi/podcast-data-go"
)

func orUntitled(title *string) string {
	if title == nil {
		return "(untitled)"
	}
	return *title
}

func clock(seconds *float64) string {
	if seconds == nil {
		return "--:--"
	}
	whole := int64(math.Floor(*seconds))
	return fmt.Sprintf("%02d:%02d", whole/60, whole%60)
}

func run(ctx context.Context, client *podcastdata.Client, query string) error {
	results, err := client.Search(ctx, podcastdata.SearchParams{
		Q:             query,
		Type:          podcastdata.Ptr(podcastdata.SearchTypeEpisode),
		HasTranscript: podcastdata.Bool(true),
		Limit:         podcastdata.Int(10),
	})
	if err != nil {
		return err
	}
	for _, result := range results.Data {
		if result.Episode == nil {
			continue
		}
		episode, err := client.Episodes.Get(ctx, result.Episode.ID)
		if err != nil {
			return err
		}
		for _, item := range episode.Transcripts {
			if item.Status != podcastdata.TranscriptSummaryStatusAvailable {
				continue
			}

			podcast, err := client.Podcasts.Get(ctx, episode.PodcastID)
			if err != nil {
				return err
			}
			fmt.Printf("Podcast: %s (%s)\n", orUntitled(podcast.Title), podcast.ID)
			latest, err := client.Podcasts.ListEpisodes(ctx, podcast.ID, podcastdata.ListPodcastEpisodesParams{Limit: podcastdata.Int(5)})
			if err != nil {
				return err
			}
			fmt.Println("Latest episodes:")
			for _, recent := range latest.Data {
				published := "undated"
				if recent.PublishedAt != nil {
					published = (*recent.PublishedAt)[:10]
				}
				fmt.Printf("  %s  %s\n", published, orUntitled(recent.Title))
			}

			transcript, err := client.Transcripts.Get(ctx, item.ID, podcastdata.GetTranscriptParams{Include: podcastdata.String("segments")})
			if err != nil {
				return err
			}
			fmt.Printf("Transcript of \"%s\":\n", orUntitled(episode.Title))
			segments := transcript.Segments
			if len(segments) > 5 {
				segments = segments[:5]
			}
			for _, segment := range segments {
				fmt.Printf("  [%s] %s\n", clock(segment.StartSeconds), segment.Text)
			}
			return nil
		}
	}
	fmt.Printf("No episode with transcript text found for \"%s\".\n", query)
	return nil
}

func main() {
	query := "history"
	if len(os.Args) > 1 {
		query = os.Args[1]
	}
	client, err := podcastdata.NewClient()
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
	err = run(context.Background(), client, query)
	var apiErr *podcastdata.Error
	if errors.As(err, &apiErr) {
		fmt.Fprintf(os.Stderr, "API error %d %s: %s\n", apiErr.Status, apiErr.Code, apiErr.Message)
		os.Exit(1)
	}
	if err != nil {
		panic(err)
	}
}
