package music

import (
	"context"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

type fakeProvider struct {
	models []Model
	got    Request
	audio  *Audio
}

func (f *fakeProvider) Name() string    { return "Fake" }
func (f *fakeProvider) Models() []Model { return f.models }
func (f *fakeProvider) Generate(_ context.Context, _ string, req Request) (*Audio, error) {
	f.got = req
	return f.audio, nil
}

func newFake() *fakeProvider {
	return &fakeProvider{
		models: []Model{
			{ID: "song", PriceUSD: 0.08, MaxImages: 2},
			{ID: "clip", PriceUSD: 0.04, FixedDurationSeconds: 30},
		},
		audio: &Audio{Data: []byte("ID3"), MIMEType: "audio/mpeg", Lyrics: "la la"},
	}
}

func TestGenerateSavesAudioAndLyrics(t *testing.T) {
	dir := t.TempDir()
	g, err := NewGenerator("song", newFake())
	if err != nil {
		t.Fatal(err)
	}
	params := GenerateParams{Request: Request{Prompt: "Happy song!"}, OutputFolder: dir, Filename: "theme.wav"}
	res, err := g.Generate(context.Background(), params)
	if err != nil {
		t.Fatal(err)
	}
	if res.Path != filepath.Join(dir, "theme.mp3") {
		t.Errorf("path = %s; the extension should follow the audio format", res.Path)
	}
	if b, _ := os.ReadFile(res.LyricsPath); string(b) != "la la\n" {
		t.Errorf("lyrics file = %q", b)
	}
	if res.CostUSD != 0.08 || res.Model != "song" {
		t.Errorf("result = %+v", res)
	}

	// A second run with the same name must not overwrite the first.
	res2, err := g.Generate(context.Background(), params)
	if err != nil {
		t.Fatal(err)
	}
	if res2.Path != filepath.Join(dir, "theme-2.mp3") {
		t.Errorf("second path = %s", res2.Path)
	}
}

func TestGenerateDefaultName(t *testing.T) {
	g, _ := NewGenerator("", newFake())
	res, err := g.Generate(context.Background(), GenerateParams{
		Request:      Request{Prompt: "Lo-fi hip hop beats for studying, rainy"},
		OutputFolder: t.TempDir(),
	})
	if err != nil {
		t.Fatal(err)
	}
	if base := filepath.Base(res.Path); !strings.HasPrefix(base, "lo-fi-hip-hop-beats-for-") || !strings.HasSuffix(base, ".mp3") {
		t.Errorf("file name = %s", base)
	}
}

func TestGenerateValidation(t *testing.T) {
	g, _ := NewGenerator("song", newFake())
	cases := map[string]GenerateParams{
		"unknown model":  {Model: "nope"},
		"lyrics+instr":   {Request: Request{Lyrics: "x", Instrumental: true}},
		"fixed duration": {Model: "clip", Request: Request{DurationSeconds: 60}},
		"no images":      {Model: "clip", ImagePaths: []string{"a.png"}},
		"too many":       {ImagePaths: []string{"a", "b", "c"}},
	}
	for name, p := range cases {
		if p.Prompt == "" {
			p.Prompt = "song"
		}
		p.OutputFolder = t.TempDir()
		if _, err := g.Generate(context.Background(), p); err == nil {
			t.Errorf("%s: expected an error", name)
		}
	}
}

func TestDuplicateModel(t *testing.T) {
	if _, err := NewGenerator("", newFake(), newFake()); err == nil {
		t.Error("expected duplicate model error")
	}
}
