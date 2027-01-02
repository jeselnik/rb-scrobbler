package logFile

import (
	"os"
	"path/filepath"
	"strings"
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

// TestImportBasicLogFile exercises a realistic log (the data from
// .scrobbler.2.log): header lines, mixed "S"/"L" ratings, MBID-bearing rows and
// rows without an MBID.
func TestImportBasicLogFile(t *testing.T) {
	row := func(fields ...string) string {
		return strings.Join(fields, "\t")
	}

	lines := []string{
		"#AUDIOSCROBBLER/1.1",
		"#TZ/UNKNOWN",
		"#CLIENT/Rockbox ipod6g $Revision$",
		"#ARTIST #ALBUM #TITLE #TRACKNUM #LENGTH #RATING #TIMESTAMP #MUSICBRAINZ_TRACKID",
		row("Death Cab for Cutie", "We Have the Facts and We're Voting Yes", "Title Track", "1", "209", "S", "946694913", "ef7a2f86-9f6d-42f6-bfbb-906223dfecc6"),
		row("Death Cab for Cutie", "We Have the Facts and We're Voting Yes", "Title Track", "1", "209", "L", "946694995", "ef7a2f86-9f6d-42f6-bfbb-906223dfecc6"),
		row("Death Cab for Cutie", "We Have the Facts and We're Voting Yes", "The Employment Pages", "2", "244", "S", "946695204", "4f948b63-c244-4960-9c89-2e838d818588"),
		row("Ice Cube", "The Predator", "It Was a Good Day", "7", "259", "L", "946695224", "8eb77eca-2524-41e1-9282-a8615cd6ced5"),
		row("Jay-Z & Linkin Park", "Collision Course", "Numb / Encore", "4", "205", "L", "946695422", "daccb724-8023-432a-854c-e0accb6c8678"),
		row("Jay-Z & Linkin Park", "Collision Course", "Numb / Encore", "4", "205", "L", "946695550", "daccb724-8023-432a-854c-e0accb6c8678"),
		row("Massive Attack", "Mezzanine", "Teardrop", "3", "330", "L", "946695599", "f3bba4cd-8018-468b-902e-bc8f029593e5"),
		row("Paramore", "After Laughter", "Grudges", "8", "187", "L", "946695846", "243f1f2a-d226-4cf1-801a-0de48c49247e"),
		row("Paramore", "After Laughter", "Caught in the Middle", "9", "214", "S", "946696034", "c23d6bbf-15f4-42e0-986e-72fe7a711347"),
		row("2Pac", "Me Against the World", "Death Around the Corner", "14", "247", "L", "946696040"),
		row("50 Cent", "Power of the Dollar EP", "Your Life's on the Line", "4", "224", "L", "1759684219"),
		row("50 Cent", "Power of the Dollar EP", "How to Rob", "5", "264", "L", "1759684444"),
	}
	logContent := strings.Join(lines, "\n") + "\n"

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

	scrobble := func(artist, album, trackName string, num, dur int, ts int64, mbid string) lastfm.ScrobbleParams {
		return lastfm.ScrobbleParams{
			Artist:      artist,
			Album:       album,
			Track:       trackName,
			TrackNumber: num,
			Duration:    lastfm.DurationSeconds(dur),
			Time:        time.Unix(ts, 0),
			MBID:        mbid,
		}
	}

	expected := lastfm.ScrobbleMultiParams{
		scrobble("Death Cab for Cutie", "We Have the Facts and We're Voting Yes", "Title Track", 1, 209, 946694995, "ef7a2f86-9f6d-42f6-bfbb-906223dfecc6"),
		scrobble("Ice Cube", "The Predator", "It Was a Good Day", 7, 259, 946695224, "8eb77eca-2524-41e1-9282-a8615cd6ced5"),
		scrobble("Jay-Z & Linkin Park", "Collision Course", "Numb / Encore", 4, 205, 946695422, "daccb724-8023-432a-854c-e0accb6c8678"),
		scrobble("Jay-Z & Linkin Park", "Collision Course", "Numb / Encore", 4, 205, 946695550, "daccb724-8023-432a-854c-e0accb6c8678"),
		scrobble("Massive Attack", "Mezzanine", "Teardrop", 3, 330, 946695599, "f3bba4cd-8018-468b-902e-bc8f029593e5"),
		scrobble("Paramore", "After Laughter", "Grudges", 8, 187, 946695846, "243f1f2a-d226-4cf1-801a-0de48c49247e"),
		scrobble("2Pac", "Me Against the World", "Death Around the Corner", 14, 247, 946696040, ""),
		scrobble("50 Cent", "Power of the Dollar EP", "Your Life's on the Line", 4, 224, 1759684219, ""),
		scrobble("50 Cent", "Power of the Dollar EP", "How to Rob", 5, 264, 1759684444, ""),
	}

	if len(tracks) != len(expected) {
		t.Fatalf("expected %d tracks, got %d: %#v", len(expected), len(tracks), tracks)
	}

	for i := range expected {
		got, want := tracks[i], expected[i]
		if got.Artist != want.Artist ||
			got.Album != want.Album ||
			got.Track != want.Track ||
			got.TrackNumber != want.TrackNumber ||
			got.Duration != want.Duration ||
			!got.Time.Equal(want.Time) ||
			got.MBID != want.MBID ||
			got.AlbumArtist != want.AlbumArtist {
			t.Errorf("track %d mismatch:\n got:  %#v\n want: %#v", i, got, want)
		}
	}
}

// TestImportLogOptionalFields verifies that optional fields can be left blank
// (a `\t\t` pair) per the Audioscrobbler spec. Album and track position are
// both marked optional; when empty they should parse as an empty album and a
// zero track number rather than failing the whole line.
func TestImportLogOptionalFields(t *testing.T) {
	testCases := []struct {
		name     string
		fields   []string
		expected lastfm.ScrobbleParams
	}{
		{
			name:   "BlankAlbum",
			fields: []string{"The Knife", "", "Heartbeats", "3", "237", "L", "1700000000"},
			expected: lastfm.ScrobbleParams{
				Artist:      "The Knife",
				Album:       "",
				Track:       "Heartbeats",
				TrackNumber: 3,
				Duration:    lastfm.DurationSeconds(237),
				Time:        time.Unix(1700000000, 0),
			},
		},
		{
			name:   "BlankPosition",
			fields: []string{"The Knife", "Deep Cuts", "Heartbeats", "", "237", "L", "1700000000"},
			expected: lastfm.ScrobbleParams{
				Artist:      "The Knife",
				Album:       "Deep Cuts",
				Track:       "Heartbeats",
				TrackNumber: 0,
				Duration:    lastfm.DurationSeconds(237),
				Time:        time.Unix(1700000000, 0),
			},
		},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			logContent := strings.Join([]string{
				"#AUDIOSCROBBLER/1.1",
				"#TZ/UNKNOWN",
				strings.Join(tc.fields, "\t"),
			}, "\n") + "\n"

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

			if len(tracks) != 1 {
				t.Fatalf("expected 1 track, got %d: %#v", len(tracks), tracks)
			}

			got := tracks[0]
			if got.Artist != tc.expected.Artist ||
				got.Album != tc.expected.Album ||
				got.Track != tc.expected.Track ||
				got.TrackNumber != tc.expected.TrackNumber ||
				got.Duration != tc.expected.Duration ||
				!got.Time.Equal(tc.expected.Time) {
				t.Errorf("track mismatch:\n got:  %#v\n want: %#v", got, tc.expected)
			}
		})
	}
}
