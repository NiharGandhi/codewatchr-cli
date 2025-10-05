package cmd

import (
	"log"
	"os"

	"codewatchr/internal/review"

	"github.com/spf13/cobra"
	"github.com/spf13/viper"
)

// reviewCmd represents the review command
var reviewCmd = &cobra.Command{
	Use:   "review",
	Short: "Let an AI review your codewatchr-project.txt",
	Long: `Let an AI review the codewatchr-project.txt you generated with the codewatchr bundle command.

This command requires a CODEWATCHR_API_KEY to be set as an environment variable or in your .codewatchr-config.yaml.
You can generate a CODEWATCHR_API_KEY on the codewatchr website. For more information see: https://codewatchr.com/docs`,
	Run: func(cmd *cobra.Command, args []string) {
		apiKey := viper.GetString("codewatchr_api_key")
		if apiKey == "" {
			log.Fatal(`Api key is required for review. Get yours on: https://codewatchr.com/api-key and set it as CODEWATCHR_API_KEY env var or specify it under 'codewatchr_api_key' key in your .codewatchr-config.yaml. For more information see: https://codewatchr.com/docs`)
		}
		dat, err := os.ReadFile("codewatchr-project.txt")
		if err != nil {
			log.Fatal("Could not find codewatchr-project.txt. Did you forget to run the \"codewatchr bundle\" command?")
		}
		review.Review(string(dat), apiKey)
	},
}

func init() {
	rootCmd.AddCommand(reviewCmd)
	reviewCmd.Flags().String("codewatchr_api_key", "", "Your Codewatchr API key ")
	err := viper.BindPFlag("codewatchr_api_key", reviewCmd.Flags().Lookup("codewatchr_api_key"))
	if err != nil {
		log.Fatal(err)
	}
}
