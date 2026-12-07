package lyria

import (
	"fmt"
	"regexp"
	"strings"

	"github.com/gomcpgo/musicgen/pkg/music"
)

// BuildPrompt folds the structured request into Lyria's single text input.
// Lyria has no fields for length, vocals or lyrics: it reads them from the
// prompt, and takes section tags such as [Verse] and [Chorus] in lyrics.
func BuildPrompt(req music.Request) string {
	var b strings.Builder
	b.WriteString(strings.TrimSpace(req.Prompt))
	if req.DurationSeconds > 0 {
		fmt.Fprintf(&b, "\n\nLength: about %d:%02d (%d seconds).",
			req.DurationSeconds/60, req.DurationSeconds%60, req.DurationSeconds)
	}
	if req.Instrumental {
		b.WriteString("\n\nInstrumental only, no vocals.")
	}
	if lyrics := strings.TrimSpace(req.Lyrics); lyrics != "" {
		b.WriteString("\n\nLyrics:\n")
		b.WriteString(lyrics)
	}
	return b.String()
}

var sectionMarker = regexp.MustCompile(`^\[\[[A-Za-z]+\d*\]\]$`)

// ParseText splits the text Lyria returns into sung lyrics and anything else.
//
// Lyria marks sections with lines like "[[B1]]" (the letter repeats when a
// section, such as a chorus, repeats) and prefixes each sung line with "[:]".
// An instrumental returns just "<instrumental>". Lyrics come back as plain
// stanzas separated by blank lines; other text is returned as description.
func ParseText(text string) (lyrics, description string) {
	var stanzas [][]string
	var current []string
	var other []string
	flush := func() {
		if len(current) > 0 {
			stanzas = append(stanzas, current)
			current = nil
		}
	}
	for _, line := range strings.Split(text, "\n") {
		line = strings.TrimSpace(line)
		switch {
		case line == "" || line == "<instrumental>":
		case sectionMarker.MatchString(line):
			flush()
		case strings.HasPrefix(line, "[:]"):
			if sung := strings.TrimSpace(strings.TrimPrefix(line, "[:]")); sung != "" {
				current = append(current, sung)
			}
		default:
			other = append(other, line)
		}
	}
	flush()

	parts := make([]string, len(stanzas))
	for i, s := range stanzas {
		parts[i] = strings.Join(s, "\n")
	}
	return strings.Join(parts, "\n\n"), strings.Join(other, "\n")
}
