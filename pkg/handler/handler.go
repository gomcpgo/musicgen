package handler

import (
	"context"
	"fmt"
	"strings"

	"github.com/gomcpgo/mcp/pkg/protocol"
	"github.com/gomcpgo/musicgen/pkg/music"
)

type Handler struct {
	generator *music.Generator
}

func NewHandler(generator *music.Generator) *Handler {
	return &Handler{generator: generator}
}

func (h *Handler) CallTool(ctx context.Context, req *protocol.CallToolRequest) (*protocol.CallToolResponse, error) {
	switch req.Name {
	case "generate_music":
		return h.handleGenerateMusic(ctx, req.Arguments)
	default:
		return nil, fmt.Errorf("unknown tool: %s", req.Name)
	}
}

func (h *Handler) handleGenerateMusic(ctx context.Context, args map[string]interface{}) (*protocol.CallToolResponse, error) {
	params, err := extractGenerateParams(args)
	if err != nil {
		return nil, err
	}
	result, err := h.generator.Generate(ctx, params)
	if err != nil {
		return nil, err
	}
	return textResponse(formatResult(result)), nil
}

func extractGenerateParams(args map[string]interface{}) (music.GenerateParams, error) {
	prompt, err := getString(args, "prompt")
	if err != nil {
		return music.GenerateParams{}, err
	}
	outputFolder, err := getString(args, "output_folder")
	if err != nil {
		return music.GenerateParams{}, err
	}
	params := music.GenerateParams{
		Request: music.Request{
			Prompt: prompt,
			Lyrics: getOptionalString(args, "lyrics"),
		},
		Model:        getOptionalString(args, "model"),
		ImagePaths:   getOptionalStringSlice(args, "image_paths"),
		OutputFolder: outputFolder,
		Filename:     getOptionalString(args, "filename"),
	}
	params.Instrumental, _ = args["instrumental"].(bool)
	if d, ok := args["duration_seconds"].(float64); ok {
		params.DurationSeconds = int(d)
	}
	return params, nil
}

func formatResult(r *music.Result) string {
	var b strings.Builder
	fmt.Fprintf(&b, "Music generated with %s (%s) in %s. Estimated cost $%.2f.\n", r.Model, r.Provider, r.Elapsed, r.CostUSD)
	fmt.Fprintf(&b, "Saved to: %s (%s, %.1f MB)\n", r.Path, r.MIMEType, float64(r.SizeBytes)/1e6)
	if r.Lyrics == "" {
		b.WriteString("No vocals/lyrics returned (instrumental).\n")
		return b.String()
	}
	fmt.Fprintf(&b, "Lyrics saved to: %s\n\nLyrics as sung:\n%s\n", r.LyricsPath, r.Lyrics)
	return b.String()
}

// --- parameter extraction helpers ---

func getString(args map[string]interface{}, key string) (string, error) {
	val, ok := args[key].(string)
	if !ok || strings.TrimSpace(val) == "" {
		return "", fmt.Errorf("%s parameter is required and must be a string", key)
	}
	return val, nil
}

func getOptionalString(args map[string]interface{}, key string) string {
	val, _ := args[key].(string)
	return val
}

// getOptionalStringSlice reads a JSON array of strings, which arrives as []interface{}.
func getOptionalStringSlice(args map[string]interface{}, key string) []string {
	raw, ok := args[key].([]interface{})
	if !ok {
		return nil
	}
	vals := make([]string, 0, len(raw))
	for _, item := range raw {
		if str, ok := item.(string); ok && str != "" {
			vals = append(vals, str)
		}
	}
	return vals
}

func textResponse(text string) *protocol.CallToolResponse {
	return &protocol.CallToolResponse{
		Content: []protocol.ToolContent{{Type: "text", Text: text}},
	}
}
