package main

import (
	"fmt"
	"os"

	"github.com/korsmakolnikov/kornvimgen/internal"
	"github.com/korsmakolnikov/kornvimgen/internal/configuration"
	"github.com/korsmakolnikov/kornvimgen/internal/path"
	"github.com/spf13/cobra"
)

var cleanCmd = &cobra.Command{
	Use:   "clean [build name]",
	Short: "cleanup the build directory",
	Args:  cobra.MinimumNArgs(1),
	Run: func(cmd *cobra.Command, args []string) {
		executeClean(cmd, args, &config, &internal.CaseHandler{})
	},
}

func executeClean(_ *cobra.Command, args []string, configuration configuration.Configuration, rm internal.ResultManager) {
	buildName := guessBuildName(args)
	buildPath, err := obtainBuildLocation(buildName, configuration)
	if err != nil {
		rm.HandleError("build path error", err)
	}

	if err := removeBuildFiles(buildPath); err != nil {
		rm.HandleError("cleaning up the build directory", err)
	}

	if err := cleanBuildFromConfig(buildName); err != nil {
		rm.HandleError("cleaning the build from the database", err)
	}
	rm.HandleSuccess(fmt.Sprintf("cleaned up the build directory %s", buildPath))
}

func obtainBuildLocation(buildName string, configuration configuration.Configuration) (path.Path, error) {
	buildPath, err := configuration.GetBuildPath(buildName)
	if err != nil {
		return nil, err
	}

	return buildPath, nil
}

func removeBuildFiles(buildPath path.Path) error {
	err := os.RemoveAll(buildPath.String())
	if err != nil {
		return err
	}

	return nil
}

func cleanBuildFromConfig(buildName string) error {
	err := config.DeleteBuild(buildName)
	if err != nil {
		return fmt.Errorf("cannot update the configuration: %s ", err)
	}
	if err := config.Store(); err != nil {
		return fmt.Errorf("while attempting to update the configuration file %s", err)
	}

	return nil
}

func init() {
	rootCmd.AddCommand(cleanCmd)
}
