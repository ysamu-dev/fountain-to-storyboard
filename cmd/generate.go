package cmd

import (
	"fmt"
	"log"
	"os"
	"path/filepath"
	"strings"

	"fountain-to-storyboard/internal/comfyui"
	"fountain-to-storyboard/internal/fountain"
	"fountain-to-storyboard/internal/prompt"

	"github.com/spf13/cobra"
	"github.com/spf13/viper"
)

var (
	inputFile string
	dryRun    bool
)

var generateCmd = &cobra.Command{
	Use:   "generate",
	Short: "Découpe un script .fountain et génère les images du storyboard",
	Run: func(cmd *cobra.Command, args []string) {
		if _, err := os.Stat(inputFile); os.IsNotExist(err) {
			log.Fatalf("❌ Le fichier spécifié n'existe pas : %s", inputFile)
		}

		outputDir := viper.GetString("storyboard.output_dir")
		charsDir := viper.GetString("storyboard.characters_dir")

		fmt.Printf("📖 Analyse du script     : %s\n", inputFile)
		fmt.Printf("🔗 Cible ComfyUI        : %s\n", viper.GetString("comfyui.url"))
		fmt.Printf("📁 Dossier sortie       : %s\n", outputDir)
		fmt.Printf("🧑‍🎨 Fiches personnages   : %s\n", charsDir)
		fmt.Printf("🤖 Mode LLM             : %v (%s)\n\n", viper.GetBool("llm.enabled"), viper.GetString("llm.url"))

		script, err := fountain.ParseFile(inputFile)
		if err != nil {
			log.Fatalf("❌ Erreur lors du parsing : %v", err)
		}

		promptBuilder := prompt.NewBuilder(prompt.Config{
			StylePrompt: viper.GetString("storyboard.style_prompt"),
			UseLLM:      viper.GetBool("llm.enabled"),
			LLMURL:      viper.GetString("llm.url"),
			LLMModel:    viper.GetString("llm.model"),
		})

		comfyClient := comfyui.NewClient(comfyui.Config{
			BaseURL:              viper.GetString("comfyui.url"),
			WorkflowPath:         viper.GetString("comfyui.workflow"),
			CharacterWorkflow:    viper.GetString("comfyui.character_workflow"),
			PromptNodeID:         viper.GetString("comfyui.prompt_node_id"),
			SamplerNodeID:        viper.GetString("comfyui.sampler_node_id"),
			CharacterImageNodeID: viper.GetString("comfyui.character_image_node_id"),
		})

		fmt.Printf("=== %d SCÈNE(S) DÉTECTÉE(S) ===\n\n", len(script.Scenes))
		for _, scene := range script.Scenes {
			fmt.Printf("🎬 SCÈNE %d : %s\n", scene.Number, scene.Heading)
			if len(scene.Characters) > 0 {
				fmt.Printf("   👤 Personnages : %s\n", strings.Join(scene.Characters, ", "))
			}

			charSheet := comfyui.FindCharacterSheet(charsDir, scene.Characters)
			if charSheet != "" {
				fmt.Printf("   🖼️  Fiche trouvée : %s\n", charSheet)
			}

			visualPrompt, err := promptBuilder.Build(scene)
			if err != nil {
				log.Printf("   ⚠️  Erreur génération prompt (scène %d) : %v\n", scene.Number, err)
				continue
			}
			fmt.Printf("   🎨 Prompt      : %s\n", visualPrompt)

			if dryRun {
				fmt.Println("   ⏭️  [Dry-Run] Génération ComfyUI ignorée.")
			} else {
				outFile := filepath.Join(outputDir, fmt.Sprintf("scene_%03d.png", scene.Number))
				fmt.Printf("   ⏳ Génération ComfyUI en cours -> %s ...\n", outFile)

				if err := comfyClient.GenerateImage(visualPrompt, charSheet, outFile); err != nil {
					log.Printf("   ❌ Échec génération scène %d : %v\n", scene.Number, err)
				} else {
					fmt.Printf("   ✅ Image sauvegardée : %s\n", outFile)
				}
			}
			fmt.Println(strings.Repeat("-", 50))
		}
	},
}

func init() {
	rootCmd.AddCommand(generateCmd)

	// Flags spécifiques à la commande generate
	generateCmd.Flags().StringVarP(&inputFile, "input", "i", "assets/exemple.fountain", "Chemin vers le fichier .fountain")
	generateCmd.Flags().BoolVar(&dryRun, "dry-run", false, "Analyse le script sans appeler ComfyUI")

	// Flags liés directement à la configuration Viper (surchargent config.yml)
	generateCmd.Flags().String("comfy-url", "http://127.0.0.1:8188", "URL de l'API ComfyUI")
	generateCmd.Flags().StringP("out", "o", "output", "Dossier de destination des images")
	generateCmd.Flags().StringP("characters", "c", "assets/characters", "Dossier contenant les fiches personnages")
	generateCmd.Flags().Bool("use-llm", false, "Utiliser llama-server pour traduire/améliorer les prompts")
	generateCmd.Flags().String("llm-url", "http://127.0.0.1:8080", "URL du serveur llama-server")

	_ = viper.BindPFlag("comfyui.url", generateCmd.Flags().Lookup("comfy-url"))
	_ = viper.BindPFlag("storyboard.output_dir", generateCmd.Flags().Lookup("out"))
	_ = viper.BindPFlag("storyboard.characters_dir", generateCmd.Flags().Lookup("characters"))
	_ = viper.BindPFlag("llm.enabled", generateCmd.Flags().Lookup("use-llm"))
	_ = viper.BindPFlag("llm.url", generateCmd.Flags().Lookup("llm-url"))
}
