// Package music holds the provider-neutral music generation API: the model
// catalogue, the request every provider accepts, and the Generator that routes
// a request to the provider owning the model and saves the result.
package music

import (
	"context"
	"time"
)

// Provider is one music generation service (Google Lyria, ElevenLabs, ...).
// Each provider maps the neutral Request onto its own API: a service with an
// explicit instrumental flag uses it, one without folds it into the prompt.
type Provider interface {
	// Name identifies the provider in messages, e.g. "Google Lyria".
	Name() string
	// Models lists the models this provider serves.
	Models() []Model
	// Generate produces one piece of music with the given model.
	Generate(ctx context.Context, model string, req Request) (*Audio, error)
}

// Model describes one generation model for the tool schema and for validation.
type Model struct {
	ID          string
	Description string // what it is for, shown to the LLM
	PriceUSD    float64
	PriceUnit   string // e.g. "song"
	// FixedDurationSeconds is set for models whose length cannot be chosen.
	FixedDurationSeconds int
	MaxImages            int // 0 means image input is not supported
}

// Image is a reference image sent along with the prompt.
type Image struct {
	Data     []byte
	MIMEType string
}

// Request is what the caller asks for, independent of provider.
type Request struct {
	Prompt       string
	Lyrics       string // optional; the provider writes its own when empty
	Instrumental bool
	// DurationSeconds is a target length; 0 lets the model decide.
	DurationSeconds int
	Images          []Image
}

// Audio is a provider's raw output.
type Audio struct {
	Data     []byte
	MIMEType string
	// Lyrics are the sung words as the model reports them; empty for
	// instrumentals or when the provider does not return them.
	Lyrics string
	// Description is any other text the model returned (e.g. structure notes).
	Description string
}

// Result is what Generate returns after saving the audio.
type Result struct {
	Model      string
	Provider   string
	Path       string
	LyricsPath string // empty when there are no lyrics
	Lyrics     string
	MIMEType   string
	SizeBytes  int
	Elapsed    time.Duration
	CostUSD    float64
}
