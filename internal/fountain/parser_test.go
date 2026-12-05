package fountain

import (
	"reflect"
	"strings"
	"testing"
)

func TestParse(t *testing.T) {
	tests := []struct {
		name           string
		input          string
		wantMetadata   map[string]string
		wantSceneCount int
		wantScenes     []Scene
	}{
		{
			name: "Scénario complet avec métadonnées, dialogues et actions",
			input: `Title: LE CAFÉ DU MATIN
Author: Jean Dupont

INT. PETIT CAFÉ PARISIEN - MATIN

La pluie bat contre les vitres embuées.

LÉO
(essoufflé)
Un espresso serré, s'il vous plaît.

CLAIRE (O.S.)
Tout de suite !

EXT. RUE PAVÉE - JOUR

Léo ressort du café.`,
			wantMetadata: map[string]string{
				"Title":  "LE CAFÉ DU MATIN",
				"Author": "Jean Dupont",
			},
			wantSceneCount: 2,
			wantScenes: []Scene{
				{
					Number:     1,
					Heading:    "INT. PETIT CAFÉ PARISIEN - MATIN",
					Actions:    []string{"La pluie bat contre les vitres embuées."},
					Characters: []string{"LÉO", "CLAIRE"},
					Dialogues:  []string{"Un espresso serré, s'il vous plaît.", "Tout de suite !"},
				},
				{
					Number:     2,
					Heading:    "EXT. RUE PAVÉE - JOUR",
					Actions:    []string{"Léo ressort du café."},
					Characters: []string{},
					Dialogues:  []string{},
				},
			},
		},
		{
			name: "Éléments forcés (.scène, @personnage, !action) et notes ignorées",
			input: `[[Ceci est une note de l'auteur à ignorer]]

.DANS LE PASSÉ - NUIT

!FLASH DE LUMIÈRE AVEUGLANTE.

@McCLANE
Yippee-ki-yay.

COUPER VERS :`,
			wantMetadata:   map[string]string{},
			wantSceneCount: 1,
			wantScenes: []Scene{
				{
					Number:     1,
					Heading:    "DANS LE PASSÉ - NUIT",
					Actions:    []string{"FLASH DE LUMIÈRE AVEUGLANTE."},
					Characters: []string{"McCLANE"},
					Dialogues:  []string{"Yippee-ki-yay."},
				},
			},
		},
		{
			name: "Personnage apparaissant plusieurs fois dans la même scène (pas de doublon)",
			input: `INT. BUREAU - JOUR

ALICE
Bonjour Bob.

BOB
Salut Alice.

ALICE (CONT'D)
Tu as le dossier ?`,
			wantMetadata:   map[string]string{},
			wantSceneCount: 1,
			wantScenes: []Scene{
				{
					Number:     1,
					Heading:    "INT. BUREAU - JOUR",
					Actions:    []string{},
					Characters: []string{"ALICE", "BOB"},
					Dialogues:  []string{"Bonjour Bob.", "Salut Alice.", "Tu as le dossier ?"},
				},
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := Parse(strings.NewReader(tt.input))
			if err != nil {
				t.Fatalf("Parse() a retourné une erreur inattendue : %v", err)
			}

			// Vérification des métadonnées
			if !reflect.DeepEqual(got.Metadata, tt.wantMetadata) {
				t.Errorf("Metadata = %v, attendu %v", got.Metadata, tt.wantMetadata)
			}

			// Vérification du nombre de scènes
			if len(got.Scenes) != tt.wantSceneCount {
				t.Fatalf("Nombre de scènes = %d, attendu %d", len(got.Scenes), tt.wantSceneCount)
			}

			// Vérification détaillée de chaque scène
			for i, wantScene := range tt.wantScenes {
				gotScene := got.Scenes[i]
				if !reflect.DeepEqual(gotScene, wantScene) {
					t.Errorf("Scène %d =\n%+v\nattendu =\n%+v", i+1, gotScene, wantScene)
				}
			}
		})
	}
}

func TestParseFile_NotFound(t *testing.T) {
	_, err := ParseFile("fichier_inexistant_12345.fountain")
	if err == nil {
		t.Error("ParseFile() aurait dû retourner une erreur pour un fichier inexistant")
	}
}
