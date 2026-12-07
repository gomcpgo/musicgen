package handler

import (
	"context"
	"encoding/json"
	"fmt"
	"strings"

	"github.com/gomcpgo/mcp/pkg/protocol"
)

func (h *Handler) ListTools(ctx context.Context) (*protocol.ListToolsResponse, error) {
	schema, err := h.generateSchema()
	if err != nil {
		return nil, err
	}
	return &protocol.ListToolsResponse{
		Tools: []protocol.Tool{
			{
				Name: "generate_music",
				Description: "Generate a piece of music (song with vocals, or instrumental) from a text description, and save it as an audio file. " +
					"Blocks until done (about 15-40 seconds) and returns the file path plus the lyrics as sung. " +
					"Describe genre, mood, tempo, instruments, vocal style and structure in the prompt. " +
					"Pass your own lyrics via 'lyrics', or omit them and the model writes lyrics that fit the prompt. " +
					"Requests to imitate a named artist's voice or to use copyrighted lyrics are refused; describe the style instead. " +
					"Each call is billed, so do not generate variations unless asked.",
				InputSchema: schema,
			},
		},
	}, nil
}

func (h *Handler) generateSchema() (json.RawMessage, error) {
	models := h.generator.Models()
	ids := make([]string, len(models))
	var modelDesc strings.Builder
	fmt.Fprintf(&modelDesc, "Music model. Leave unset to use the default, %s.", h.generator.DefaultModel())
	for i, m := range models {
		ids[i] = m.ID
		fmt.Fprintf(&modelDesc, " %s: %s $%.2f per %s.", m.ID, m.Description, m.PriceUSD, m.PriceUnit)
	}

	schema := map[string]any{
		"type": "object",
		"properties": map[string]any{
			"prompt": map[string]any{
				"type": "string",
				"description": "Description of the music: genre, mood, tempo/BPM, key, instruments, vocal style, structure and purpose " +
					"(e.g. 'Upbeat 1980s synth-pop, 120 BPM, bright analog synths, punchy drums, female vocals, about a summer road trip'). " +
					"Timestamps can steer structure in full-song models (e.g. '[0:00-0:15] soft piano intro, [0:15-1:00] full band').",
			},
			"output_folder": map[string]any{
				"type":        "string",
				"description": "Folder where the audio (and a .lyrics.txt file for songs with vocals) is saved. Created if missing.",
			},
			"lyrics": map[string]any{
				"type": "string",
				"description": "Optional lyrics to sing, with section tags on their own lines: [Intro], [Verse], [Pre-Chorus], [Chorus], [Bridge], [Outro]. " +
					"Omit to let the model write lyrics. Cannot be combined with instrumental=true.",
			},
			"instrumental": map[string]any{
				"type":        "boolean",
				"description": "true for music with no vocals. Default false.",
			},
			"duration_seconds": map[string]any{
				"type":        "integer",
				"minimum":     10,
				"maximum":     240,
				"description": "Target length in seconds for full-song models. Approximate: the model may run noticeably longer or shorter. Omit for clip models, which have a fixed length.",
			},
			"image_paths": map[string]any{
				"type":        "array",
				"items":       map[string]any{"type": "string"},
				"description": "Optional reference images (PNG, JPEG or WebP) whose mood or scene the music should match, e.g. a video frame or artwork.",
			},
			"model": map[string]any{
				"type":        "string",
				"enum":        ids,
				"description": modelDesc.String(),
			},
			"filename": map[string]any{
				"type":        "string",
				"description": "Optional file name without extension (e.g. 'intro-theme'). The extension follows the audio format. Default: derived from the prompt plus a timestamp. Existing files are never overwritten.",
			},
		},
		"required": []string{"prompt", "output_folder"},
	}
	raw, err := json.Marshal(schema)
	if err != nil {
		return nil, fmt.Errorf("failed to build tool schema: %w", err)
	}
	return raw, nil
}
