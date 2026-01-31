package main

import (
	"fmt"
	"os"

	"github.com/korsmakolnikov/kornvimgen/internal/configuration"
	"github.com/spf13/cobra"
)

func init() {
	rootCmd.AddCommand(currentCmd)
}

var currentCmd = &cobra.Command{
	Use:   "current [build name]",
	Short: "set the current build name",
	Args:  cobra.MinimumNArgs(1),
	Run: func(cmd *cobra.Command, args []string) {
		executeCurrent(cmd, args)
	},
}

// TODO Use resultHandler
func executeCurrent(_ *cobra.Command, args []string) {
	targetBuildName := args[0]
	if !anyBuildName(targetBuildName, &config) {
		fmt.Println("[error] the build you are trying to set as the current build does not exist")
		os.Exit(1)
	}

	config.CurrentBuild = args[0]
	config.Store()
	fmt.Printf("[info] configuration set to '%s'", args[0])
}

// TODO move into configuration
func anyBuildName(targetBuildName string, config *configuration.PersistentConfig) (res bool) {
	for buildName := range config.Builds {
		if buildName == targetBuildName {
			res = true
		}
	}
	return
}
