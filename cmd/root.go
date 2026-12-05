package cmd

import (
	"fmt"
	"os"

	"github.com/spf13/cobra"
	"github.com/spf13/viper"
)

var cfgFile string

var rootCmd = &cobra.Command{
	Use:   "fountain-to-storyboard",
	Short: "Génère un storyboard visuel à partir d'un script .fountain via ComfyUI",
	Long: `Fountain to Storyboard analyse un scénario au format .fountain,
le découpe en scènes, et pilote ComfyUI pour générer les visuels correspondants.`,
}

// Execute lance la commande racine.
func Execute() {
	if err := rootCmd.Execute(); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}

func init() {
	cobra.OnInitialize(initConfig)

	// Flag global pour spécifier un fichier de config personnalisé
	rootCmd.PersistentFlags().StringVar(&cfgFile, "config", "", "fichier de configuration (défaut: ./config.yml)")
}

func initConfig() {
	if cfgFile != "" {
		viper.SetConfigFile(cfgFile)
	} else {
		viper.AddConfigPath(".")
		viper.SetConfigName("config")
		viper.SetConfigType("yaml")
	}

	// Permet de surcharger via variables d'environnement (ex: FTS_COMFYUI_URL)
	viper.SetEnvPrefix("FTS")
	viper.AutomaticEnv()

	if err := viper.ReadInConfig(); err == nil {
		fmt.Printf("⚙️  Configuration chargée : %s\n", viper.ConfigFileUsed())
	}
}
