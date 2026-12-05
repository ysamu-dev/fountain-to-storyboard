package fountain

import (
	"bufio"
	"io"
	"os"
	"regexp"
	"slices"
	"strings"
)

var (
	// Détecte les en-têtes de scène standards (INT., EXT., EST., I/E) ou forcés avec un point '.'
	sceneHeadingRegex = regexp.MustCompile(`^(?i)(INT|EXT|EST|INT\.?/EXT|I/E)[\.\s].*|^\.[^\.].*`)
	// Détecte les noms de personnages (tout en majuscules, ou forcés avec '@')
	characterRegex = regexp.MustCompile(`^(@.*|[A-ZÀ-Ÿ0-9\s\(\)\.\-']+)$`)
	// Détecte les métadonnées en début de fichier (ex: Title: Mon Film)
	metadataRegex = regexp.MustCompile(`^([A-Za-z\s]+):\s*(.+)$`)
	// Détecte les transitions en majuscules (ex: CUT TO:, FADE TO:, COUPER VERS :, FONDU VERS:)
	transitionRegex = regexp.MustCompile(`^[A-ZÀ-Ÿ\s]+(TO|VERS)\s*:$`)
)

// ParseFile ouvre un fichier .fountain et le passe à Parse.
func ParseFile(filePath string) (*Script, error) {
	file, err := os.Open(filePath)
	if err != nil {
		return nil, err
	}
	defer file.Close()

	return Parse(file)
}

// Parse lit un flux io.Reader au format .fountain et retourne un Script structuré par scènes.
func Parse(r io.Reader) (*Script, error) {
	script := &Script{
		Metadata: make(map[string]string),
		Scenes:   []Scene{},
	}

	var currentScene *Scene
	prevLineEmpty := true
	inDialogue := false
	inTitlePage := true
	sceneCount := 0

	scanner := bufio.NewScanner(r)

	for scanner.Scan() {
		rawLine := scanner.Text()
		line := strings.TrimSpace(rawLine)

		// Ignorer les notes [[note]] ou commentaires boneyard /* */ sur une ligne
		if strings.HasPrefix(line, "[[") || strings.HasPrefix(line, "/*") {
			continue
		}

		// Gestion des lignes vides
		if line == "" {
			prevLineEmpty = true
			inDialogue = false
			continue
		}

		// 0. Gestion de la Title Page (tant qu'on n'a pas rencontré la première scène)
		if inTitlePage && !sceneHeadingRegex.MatchString(line) {
			if matches := metadataRegex.FindStringSubmatch(line); len(matches) == 3 {
				key := strings.TrimSpace(matches[1])
				val := strings.TrimSpace(matches[2])
				script.Metadata[key] = val
				prevLineEmpty = false
				continue
			}
		}

		// 1. Détection d'une nouvelle scène
		if prevLineEmpty && sceneHeadingRegex.MatchString(line) {
			inTitlePage = false
			if currentScene != nil {
				script.Scenes = append(script.Scenes, *currentScene)
			}
			sceneCount++
			cleanHeading := strings.TrimPrefix(line, ".")
			currentScene = &Scene{
				Number:     sceneCount,
				Heading:    strings.TrimSpace(cleanHeading),
				Actions:    []string{},
				Characters: []string{},
				Dialogues:  []string{},
			}
			prevLineEmpty = false
			inDialogue = false
			continue
		}

		// Sécurité : si du texte apparaît avant la première scène sans être une métadonnée
		if currentScene == nil {
			prevLineEmpty = false
			continue
		}

		// 2. Détection d'un personnage
		if prevLineEmpty && characterRegex.MatchString(line) && !transitionRegex.MatchString(line) && !strings.HasPrefix(line, ">") {
			charName := strings.TrimPrefix(line, "@")
			// Nettoyer les extensions comme (V.O.), (O.S.), (CONT'D)
			if idx := strings.Index(charName, "("); idx != -1 {
				charName = charName[:idx]
			}
			charName = strings.TrimSpace(charName)
			addUniqueCharacter(currentScene, charName)
			inDialogue = true
			prevLineEmpty = false
			continue
		}

		// 3. Bloc de dialogue (didascalies ou répliques)
		if inDialogue {
			// On ignore les didascalies entre parenthèses (ex: (essoufflé)) pour les répliques
			if !strings.HasPrefix(line, "(") {
				currentScene.Dialogues = append(currentScene.Dialogues, line)
			}
			prevLineEmpty = false
			continue
		}

		// 4. Ignorer les transitions (ex: COUPER VERS :, CUT TO: ou > FADE OUT)
		if (prevLineEmpty && transitionRegex.MatchString(line)) || strings.HasPrefix(line, ">") {
			prevLineEmpty = false
			continue
		}

		// 5. Par défaut : Action (description visuelle)
		cleanAction := strings.TrimPrefix(line, "!")
		currentScene.Actions = append(currentScene.Actions, cleanAction)
		prevLineEmpty = false
	}

	// Ajouter la dernière scène en cours
	if currentScene != nil {
		script.Scenes = append(script.Scenes, *currentScene)
	}

	if err := scanner.Err(); err != nil {
		return nil, err
	}

	return script, nil
}

func addUniqueCharacter(s *Scene, name string) {
	if slices.Contains(s.Characters, name) {
		return
	}
	s.Characters = append(s.Characters, name)
}
