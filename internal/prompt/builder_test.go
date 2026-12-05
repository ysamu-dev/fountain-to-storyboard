package prompt

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"fountain-to-storyboard/internal/fountain"
)

func TestBuilder_BuildDirect(t *testing.T) {
	tests := []struct {
		name  string
		style string
		scene fountain.Scene
		want  string
	}{
		{
			name:  "Scène standard avec INT. et actions",
			style: "storyboard sketch, 16:9",
			scene: fountain.Scene{
				Number:     1,
				Heading:    "INT. CAFÉ PARISIEN - MATIN",
				Actions:    []string{"La pluie bat contre les vitres.", "Léo entre."},
				Characters: []string{"LÉO"},
			},
			want: "Interior, CAFÉ PARISIEN - MATIN. La pluie bat contre les vitres. Léo entre., storyboard sketch, 16:9",
		},
		{
			name:  "Scène EXT. sans description d'action (fallback personnages)",
			style: "cinematic",
			scene: fountain.Scene{
				Number:     2,
				Heading:    "EXT. RUE PAVÉE - NUIT",
				Actions:    []string{},
				Characters: []string{"ALICE", "BOB"},
			},
			want: "Exterior, RUE PAVÉE - NUIT. Characters present: ALICE, BOB, cinematic",
		},
		{
			name:  "Sans style défini",
			style: "",
			scene: fountain.Scene{
				Number:  3,
				Heading: "INT./EXT. VOITURE - JOUR",
				Actions: []string{"La voiture roule vite."},
			},
			want: "Interior and exterior, VOITURE - JOUR. La voiture roule vite.",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			builder := NewBuilder(Config{
				StylePrompt: tt.style,
				UseLLM:      false,
			})

			got, err := builder.Build(tt.scene)
			if err != nil {
				t.Fatalf("Build() erreur inattendue : %v", err)
			}
			if got != tt.want {
				t.Errorf("Build() =\n%q\nattendu =\n%q", got, tt.want)
			}
		})
	}
}

func TestBuilder_BuildWithLLM(t *testing.T) {
	// Simulation d'un serveur llama-server (/v1/chat/completions)
	mockServer := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/v1/chat/completions" {
			t.Errorf("Chemin URL inattendu : %s", r.URL.Path)
		}
		resp := chatCompletionResponse{
			Choices: []struct {
				Message chatMessage `json:"message"`
			}{
				{
					Message: chatMessage{
						Role:    "assistant",
						Content: "Wide shot of a rainy Parisian cafe interior, a wet man shaking his umbrella",
					},
				},
			},
		}
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(resp)
	}))
	defer mockServer.Close()

	builder := NewBuilder(Config{
		StylePrompt: "storyboard ink style",
		UseLLM:      true,
		LLMURL:      mockServer.URL,
		LLMModel:    "local-model",
	})

	scene := fountain.Scene{
		Number:     1,
		Heading:    "INT. CAFÉ - MATIN",
		Actions:    []string{"Léo secoue son parapluie trempé."},
		Characters: []string{"LÉO"},
	}

	got, err := builder.Build(scene)
	if err != nil {
		t.Fatalf("Build() avec llama-server erreur : %v", err)
	}

	want := "Wide shot of a rainy Parisian cafe interior, a wet man shaking his umbrella, storyboard ink style"
	if got != want {
		t.Errorf("Build() =\n%q\nattendu =\n%q", got, want)
	}
}
