package prompt

import (
	"bytes"
	"encoding/json"
	"fmt"
	"net/http"
	"strings"
	"time"

	"fountain-to-storyboard/internal/fountain"
)

// Config contient les paramètres pour la génération de prompts.
type Config struct {
	StylePrompt string // Ex: "storyboard sketch, cinematic lighting, 16:9"
	UseLLM      bool   // Active l'amélioration/traduction via un serveur LLM compatible OpenAI (llama-server)
	LLMURL      string // Ex: "http://127.0.0.1:8080"
	LLMModel    string // Ex: "local-model" (optionnel avec llama-server)
}

// Builder gère la transformation d'une scène en prompt visuel.
type Builder struct {
	cfg        Config
	httpClient *http.Client
}

// NewBuilder initialise un nouveau générateur de prompts.
func NewBuilder(cfg Config) *Builder {
	return &Builder{
		cfg: cfg,
		httpClient: &http.Client{
			Timeout: 60 * time.Second,
		},
	}
}

// Build génère le prompt final pour une scène donnée.
func (b *Builder) Build(scene fountain.Scene) (string, error) {
	if b.cfg.UseLLM {
		llmPrompt, err := b.buildWithLLM(scene)
		if err != nil {
			return "", fmt.Errorf("erreur serveur LLM : %w", err)
		}
		return b.appendStyle(llmPrompt), nil
	}

	return b.buildDirect(scene), nil
}

// buildDirect assemble un prompt structuré sans appel externe.
func (b *Builder) buildDirect(scene fountain.Scene) string {
	var parts []string

	// Nettoyage basique de l'en-tête de scène (INT./EXT.)
	heading := cleanHeading(scene.Heading)
	if heading != "" {
		parts = append(parts, heading)
	}

	// Ajout des descriptions visuelles (Actions)
	if len(scene.Actions) > 0 {
		actions := strings.Join(scene.Actions, " ")
		parts = append(parts, actions)
	} else if len(scene.Characters) > 0 {
		// Fallback si une scène ne contient que du dialogue sans action décrite
		parts = append(parts, fmt.Sprintf("Characters present: %s", strings.Join(scene.Characters, ", ")))
	}

	basePrompt := strings.Join(parts, ". ")
	return b.appendStyle(basePrompt)
}

func (b *Builder) appendStyle(base string) string {
	base = strings.TrimSpace(base)
	style := strings.TrimSpace(b.cfg.StylePrompt)

	if style == "" {
		return base
	}
	if base == "" {
		return style
	}
	return fmt.Sprintf("%s, %s", base, style)
}

func cleanHeading(heading string) string {
	h := strings.TrimSpace(heading)
	replacer := strings.NewReplacer(
		"INT./EXT.", "Interior and exterior,",
		"I/E", "Interior and exterior,",
		"INT.", "Interior,",
		"EXT.", "Exterior,",
		"EST.", "Establishing shot,",
	)
	return strings.TrimSpace(replacer.Replace(h))
}

// --- Intégration API Compatible OpenAI (llama-server / llama.cpp) ---

type chatMessage struct {
	Role    string `json:"role"`
	Content string `json:"content"`
}

type chatCompletionRequest struct {
	Model       string        `json:"model,omitempty"`
	Messages    []chatMessage `json:"messages"`
	Temperature float64       `json:"temperature"`
}

type chatCompletionResponse struct {
	Choices []struct {
		Message chatMessage `json:"message"`
	} `json:"choices"`
}

func (b *Builder) buildWithLLM(scene fountain.Scene) (string, error) {
	url := strings.TrimRight(b.cfg.LLMURL, "/") + "/v1/chat/completions"

	systemInstruction := `You are a storyboard artist assistant. Convert the following screenplay scene into a concise, purely visual image generation prompt in English (max 60 words). Describe only what is visible: setting, lighting, characters, poses, camera framing. Do not include dialogue, sound effects, or introductory text.`

	sceneText := fmt.Sprintf("Scene: %s\nCharacters: %s\nAction: %s",
		scene.Heading,
		strings.Join(scene.Characters, ", "),
		strings.Join(scene.Actions, " "),
	)

	reqBody := chatCompletionRequest{
		Model: b.cfg.LLMModel,
		Messages: []chatMessage{
			{Role: "system", Content: systemInstruction},
			{Role: "user", Content: sceneText},
		},
		Temperature: 0.3,
	}

	jsonData, err := json.Marshal(reqBody)
	if err != nil {
		return "", err
	}

	resp, err := b.httpClient.Post(url, "application/json", bytes.NewBuffer(jsonData))
	if err != nil {
		return "", err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return "", fmt.Errorf("statut HTTP inattendu du serveur LLM : %d", resp.StatusCode)
	}

	var chatResp chatCompletionResponse
	if err := json.NewDecoder(resp.Body).Decode(&chatResp); err != nil {
		return "", err
	}

	if len(chatResp.Choices) == 0 {
		return "", fmt.Errorf("aucune réponse générée par le serveur LLM")
	}

	return strings.TrimSpace(chatResp.Choices[0].Message.Content), nil
}
