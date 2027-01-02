package logFile

import (
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/twoscott/gobble-fm/lastfm"
)

// TestImportLogQuotedAlbum reproduces the issue where a `"` character inside an
// unquoted field (e.g. an album titled `"BBF" Hosted by DJ Escrow`) causes
// encoding/csv to treat every following newline as part of the same record
// until EOF, eventually panicking with an out-of-range access.
func TestImportLogQuotedAlbum(t *testing.T) {
	const logContent = "#AUDIOSCROBBLER/1.1\n" +
		"#TZ/UNKNOWN\n" +
		"Babyfather feat. Arca\t\"BBF\" Hosted by DJ Escrow\tMeditation\t3\t320\tL\t1798477048\n" +
		"Aphex Twin\tDrukqs\tGwely Mernans\t6\t307\tL\t1798477250\n"

	dir := t.TempDir()
	path := filepath.Join(dir, ".scrobbler.log")
	if err := os.WriteFile(path, []byte(logContent), 0o644); err != nil {
		t.Fatalf("failed to write test log: %v", err)
	}

	offset := 0.0
	colours := false

	tracks, err := ImportLog(&path, offset, &colours)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	expected := lastfm.ScrobbleMultiParams{
		{
			Artist:      "Babyfather feat. Arca",
			Album:       "\"BBF\" Hosted by DJ Escrow",
			Track:       "Meditation",
			TrackNumber: 3,
			Duration:    lastfm.DurationSeconds(320),
			Time:        time.Unix(1798477048, 0),
		},
		{
			Artist:      "Aphex Twin",
			Album:       "Drukqs",
			Track:       "Gwely Mernans",
			TrackNumber: 6,
			Duration:    lastfm.DurationSeconds(307),
			Time:        time.Unix(1798477250, 0),
		},
	}

	if len(tracks) != len(expected) {
		t.Fatalf("expected %d tracks, got %d: %#v", len(expected), len(tracks), tracks)
	}

	for i, want := range expected {
		got := tracks[i]
		if got.Artist != want.Artist ||
			got.Album != want.Album ||
			got.Track != want.Track ||
			got.TrackNumber != want.TrackNumber ||
			got.Duration != want.Duration ||
			!got.Time.Equal(want.Time) {
			t.Errorf("track %d mismatch:\n got:  %#v\n want: %#v", i, got, want)
		}
	}
}
