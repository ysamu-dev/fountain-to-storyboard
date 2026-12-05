package comfyui

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"testing"

	"github.com/gorilla/websocket"
)

func TestFindCharacterSheet(t *testing.T) {
	tmpDir := t.TempDir()
	leoPath := filepath.Join(tmpDir, "leo.png")
	if err := os.WriteFile(leoPath, []byte("fake-img"), 0644); err != nil {
		t.Fatal(err)
	}

	// Doit trouver leo.png même avec accent et majuscules ("LÉO")
	found := FindCharacterSheet(tmpDir, []string{"INCONNU", "LÉO"})
	if found != leoPath {
		t.Errorf("FindCharacterSheet() = %q, attendu %q", found, leoPath)
	}

	// Doit retourner "" si aucun personnage n'a de fiche
	notFound := FindCharacterSheet(tmpDir, []string{"CLAIRE"})
	if notFound != "" {
		t.Errorf("FindCharacterSheet() = %q, attendu vide", notFound)
	}
}

func TestClient_GenerateImageWithCharacterSheet(t *testing.T) {
	tmpDir := t.TempDir()
	defaultWfPath := filepath.Join(tmpDir, "workflow_api.json")
	charWfPath := filepath.Join(tmpDir, "workflow_char_api.json")
	charSheetPath := filepath.Join(tmpDir, "leo.png")
	outputImagePath := filepath.Join(tmpDir, "out", "scene_001.png")

	sampleDefaultWf := `{
		"3": {"inputs": {"seed": 123}, "class_type": "KSampler"},
		"6": {"inputs": {"text": "default"}, "class_type": "CLIPTextEncode"}
	}`
	sampleCharWf := `{
		"3": {"inputs": {"seed": 123}, "class_type": "KSampler"},
		"6": {"inputs": {"text": "default"}, "class_type": "CLIPTextEncode"},
		"20": {"inputs": {"image": "placeholder.png"}, "class_type": "LoadImage"}
	}`

	_ = os.WriteFile(defaultWfPath, []byte(sampleDefaultWf), 0644)
	_ = os.WriteFile(charWfPath, []byte(sampleCharWf), 0644)
	_ = os.WriteFile(charSheetPath, []byte("CHARACTER_SHEET_BYTES"), 0644)

	upgrader := websocket.Upgrader{}
	wsDone := make(chan struct{})
	fakePNGBytes := []byte("FINAL_STORYBOARD_PNG")

	mockComfy := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/upload/image":
			w.Header().Set("Content-Type", "application/json")
			_ = json.NewEncoder(w).Encode(uploadResponse{
				Name: "uploaded_leo.png",
				Type: "input",
			})

		case "/ws":
			conn, err := upgrader.Upgrade(w, r, nil)
			if err != nil {
				return
			}
			defer conn.Close()
			<-wsDone
			_ = conn.WriteMessage(websocket.TextMessage, []byte(`{"type":"executing","data":{"node":null,"prompt_id":"test-prompt-456"}}`))

		case "/prompt":
			var req promptPayload
			_ = json.NewDecoder(r.Body).Decode(&req)

			// Vérifie que le nœud LoadImage ("20") a bien reçu le nom du fichier uploadé
			node20, ok := req.Prompt["20"].(map[string]any)
			if !ok {
				t.Fatalf("Le workflow personnage n'a pas été utilisé")
			}
			imgInput := node20["inputs"].(map[string]any)["image"]
			if imgInput != "uploaded_leo.png" {
				t.Errorf("Image injectée = %v, attendu 'uploaded_leo.png'", imgInput)
			}

			w.Header().Set("Content-Type", "application/json")
			_ = json.NewEncoder(w).Encode(promptResponse{PromptID: "test-prompt-456"})
			close(wsDone)

		case "/history/test-prompt-456":
			resp := map[string]historyEntry{
				"test-prompt-456": {
					Outputs: map[string]struct {
						Images []historyImage `json:"images"`
					}{
						"9": {
							Images: []historyImage{
								{Filename: "render_001.png", Type: "output"},
							},
						},
					},
				},
			}
			w.Header().Set("Content-Type", "application/json")
			_ = json.NewEncoder(w).Encode(resp)

		case "/view":
			_, _ = w.Write(fakePNGBytes)
		}
	}))
	defer mockComfy.Close()

	client := NewClient(Config{
		BaseURL:              mockComfy.URL,
		WorkflowPath:         defaultWfPath,
		CharacterWorkflow:    charWfPath,
		PromptNodeID:         "6",
		SamplerNodeID:        "3",
		CharacterImageNodeID: "20",
	})

	err := client.GenerateImage("anime cafe scene", charSheetPath, outputImagePath)
	if err != nil {
		t.Fatalf("GenerateImage() a échoué : %v", err)
	}

	savedData, err := os.ReadFile(outputImagePath)
	if err != nil {
		t.Fatal(err)
	}
	if string(savedData) != string(fakePNGBytes) {
		t.Errorf("Contenu image = %q, attendu %q", string(savedData), string(fakePNGBytes))
	}
}
