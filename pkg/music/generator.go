package music

import (
	"context"
	"fmt"
	"net/http"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"time"
)

// GenerateParams is a generation request plus where to put the result.
type GenerateParams struct {
	Request
	Model        string // empty selects the default model
	ImagePaths   []string
	OutputFolder string
	Filename     string // optional base name; the extension follows the audio format
}

type entry struct {
	model    Model
	provider Provider
}

// Generator routes requests to the provider that owns the model.
type Generator struct {
	entries      map[string]entry // keyed by model ID
	models       []Model          // in registration order, for the tool schema
	defaultModel string
}

// NewGenerator registers the given providers. The default model is
// defaultModel if a provider serves it, otherwise the first model registered.
func NewGenerator(defaultModel string, providers ...Provider) (*Generator, error) {
	g := &Generator{entries: map[string]entry{}}
	for _, p := range providers {
		for _, m := range p.Models() {
			if _, dup := g.entries[m.ID]; dup {
				return nil, fmt.Errorf("model %s is registered by more than one provider", m.ID)
			}
			g.entries[m.ID] = entry{model: m, provider: p}
			g.models = append(g.models, m)
		}
	}
	if len(g.models) == 0 {
		return nil, fmt.Errorf("no music generation provider is configured")
	}
	g.defaultModel = g.models[0].ID
	if _, ok := g.entries[defaultModel]; ok {
		g.defaultModel = defaultModel
	}
	return g, nil
}

// Models lists every available model in registration order.
func (g *Generator) Models() []Model { return g.models }

// DefaultModel is the model used when a request names none.
func (g *Generator) DefaultModel() string { return g.defaultModel }

func (g *Generator) model(id string) (Model, Provider, error) {
	e, ok := g.entries[id]
	if !ok {
		ids := make([]string, len(g.models))
		for i, m := range g.models {
			ids[i] = m.ID
		}
		return Model{}, nil, fmt.Errorf("unknown model %q. Available: %s", id, strings.Join(ids, ", "))
	}
	return e.model, e.provider, nil
}

// Generate validates the request, runs it and saves the audio (and lyrics,
// when there are any) into the output folder.
func (g *Generator) Generate(ctx context.Context, params GenerateParams) (*Result, error) {
	if strings.TrimSpace(params.Prompt) == "" {
		return nil, fmt.Errorf("prompt is required: describe genre, mood, instruments and vocals")
	}
	if params.OutputFolder == "" {
		return nil, fmt.Errorf("output_folder is required")
	}
	if params.Model == "" {
		params.Model = g.defaultModel
	}
	model, provider, err := g.model(params.Model)
	if err != nil {
		return nil, err
	}
	if err := validate(model, params); err != nil {
		return nil, err
	}

	req := params.Request
	for _, path := range params.ImagePaths {
		img, err := loadImage(path)
		if err != nil {
			return nil, err
		}
		req.Images = append(req.Images, img)
	}

	if err := os.MkdirAll(params.OutputFolder, 0o755); err != nil {
		return nil, fmt.Errorf("cannot create output folder %s: %w", params.OutputFolder, err)
	}

	start := time.Now()
	audio, err := provider.Generate(ctx, model.ID, req)
	if err != nil {
		return nil, err
	}
	elapsed := time.Since(start).Round(time.Second)

	base := params.Filename
	if base == "" {
		base = slug(params.Prompt) + "-" + time.Now().Format("20060102-150405")
	}
	base = strings.TrimSuffix(filepath.Base(base), filepath.Ext(base))
	path := uniquePath(filepath.Join(params.OutputFolder, base), extension(audio.MIMEType))
	if err := os.WriteFile(path, audio.Data, 0o644); err != nil {
		return nil, fmt.Errorf("failed to save audio to %s: %w", path, err)
	}

	result := &Result{
		Model:     model.ID,
		Provider:  provider.Name(),
		Path:      path,
		Lyrics:    audio.Lyrics,
		MIMEType:  audio.MIMEType,
		SizeBytes: len(audio.Data),
		Elapsed:   elapsed,
		CostUSD:   model.PriceUSD,
	}
	if audio.Lyrics != "" {
		lyricsPath := strings.TrimSuffix(path, filepath.Ext(path)) + ".lyrics.txt"
		if err := os.WriteFile(lyricsPath, []byte(audio.Lyrics+"\n"), 0o644); err != nil {
			return nil, fmt.Errorf("audio saved to %s, but saving lyrics failed: %w", path, err)
		}
		result.LyricsPath = lyricsPath
	}
	return result, nil
}

func validate(m Model, p GenerateParams) error {
	if p.Instrumental && strings.TrimSpace(p.Lyrics) != "" {
		return fmt.Errorf("lyrics and instrumental=true conflict: drop one of them")
	}
	if p.DurationSeconds < 0 {
		return fmt.Errorf("duration_seconds must be positive")
	}
	if p.DurationSeconds > 0 && m.FixedDurationSeconds > 0 && p.DurationSeconds != m.FixedDurationSeconds {
		return fmt.Errorf("%s always makes %d-second clips; omit duration_seconds or pick a full-song model",
			m.ID, m.FixedDurationSeconds)
	}
	if len(p.ImagePaths) > m.MaxImages {
		if m.MaxImages == 0 {
			return fmt.Errorf("%s does not accept reference images", m.ID)
		}
		return fmt.Errorf("%s accepts at most %d reference images, got %d", m.ID, m.MaxImages, len(p.ImagePaths))
	}
	return nil
}

var supportedImageTypes = map[string]bool{
	"image/png": true, "image/jpeg": true, "image/webp": true,
}

func loadImage(path string) (Image, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return Image{}, fmt.Errorf("cannot read image %s: %w", path, err)
	}
	mimeType := http.DetectContentType(data)
	if !supportedImageTypes[mimeType] {
		return Image{}, fmt.Errorf("image %s is %s; use PNG, JPEG or WebP", path, mimeType)
	}
	return Image{Data: data, MIMEType: mimeType}, nil
}

func extension(mimeType string) string {
	switch strings.ToLower(strings.TrimSpace(strings.Split(mimeType, ";")[0])) {
	case "audio/mpeg", "audio/mp3":
		return ".mp3"
	case "audio/wav", "audio/x-wav", "audio/wave":
		return ".wav"
	case "audio/ogg", "audio/opus":
		return ".ogg"
	case "audio/flac":
		return ".flac"
	case "audio/aac":
		return ".aac"
	case "audio/mp4":
		return ".m4a"
	default:
		return ".audio"
	}
}

// uniquePath appends -2, -3, ... rather than overwrite an earlier generation.
func uniquePath(base, ext string) string {
	path := base + ext
	for i := 2; ; i++ {
		if _, err := os.Stat(path); os.IsNotExist(err) {
			return path
		}
		path = fmt.Sprintf("%s-%d%s", base, i, ext)
	}
}

var nonSlug = regexp.MustCompile(`[^a-z0-9]+`)

// slug turns the first few words of the prompt into a file-name stem.
func slug(prompt string) string {
	words := strings.Fields(strings.ToLower(prompt))
	if len(words) > 5 {
		words = words[:5]
	}
	s := strings.Trim(nonSlug.ReplaceAllString(strings.Join(words, "-"), "-"), "-")
	if len(s) > 40 {
		s = strings.TrimRight(s[:40], "-")
	}
	if s == "" {
		return "music"
	}
	return s
}
