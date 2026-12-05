package comfyui

import (
	"os"
	"path/filepath"
	"strings"
	"unicode"

	"golang.org/x/text/runes"
	"golang.org/x/text/transform"
	"golang.org/x/text/unicode/norm"
)

var supportedImageExts = []string{".png", ".jpg", ".jpeg", ".webp"}

// FindCharacterSheet cherche une image correspondant à l'un des personnages de la scène dans charDir.
func FindCharacterSheet(charDir string, characters []string) string {
	if charDir == "" || len(characters) == 0 {
		return ""
	}

	info, err := os.Stat(charDir)
	if err != nil || !info.IsDir() {
		return ""
	}

	for _, charName := range characters {
		normalized := normalizeName(charName)
		if normalized == "" {
			continue
		}

		for _, ext := range supportedImageExts {
			candidate := filepath.Join(charDir, normalized+ext)
			if _, err := os.Stat(candidate); err == nil {
				return candidate
			}
		}
	}

	return ""
}

// normalizeName transforme "LÉO DUPONT" en "leo_dupont".
func normalizeName(name string) string {
	t := transform.Chain(norm.NFD, runes.Remove(runes.In(unicode.Mn)), norm.NFC)
	clean, _, err := transform.String(t, name)
	if err != nil {
		clean = name
	}
	clean = strings.ToLower(strings.TrimSpace(clean))
	clean = strings.ReplaceAll(clean, " ", "_")
	return clean
}
