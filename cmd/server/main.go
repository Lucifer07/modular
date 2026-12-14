package main

import (
	"log"

	"github.com/spf13/cobra"

	"github.com/Lucifer07/modular/internal/app"
	"github.com/Lucifer07/modular/internal/platform/config"
)

func main() {
	var params config.Params

	rootCmd := &cobra.Command{
		Use:   "serve",
		Short: "Run Modular Monolith",
		RunE: func(_ *cobra.Command, _ []string) error {
			cfg, err := config.Load(params)
			if err != nil {
				return err
			}
			app.New(cfg).Run()
			return nil
		},
	}

	rootCmd.Flags().StringVar(&params.EnvFile, "env", "", "Path to .env file")
	rootCmd.Flags().StringVar(&params.ConfigFile, "config", "", "Path to config.yml file")

	if err := rootCmd.Execute(); err != nil {
		log.Fatal(err)
	}
}
