package main

import (
	"fmt"
	"path/filepath"

	"github.com/korsmakolnikov/kornvimgen/internal"
	"github.com/korsmakolnikov/kornvimgen/internal/configuration"
	"github.com/korsmakolnikov/kornvimgen/internal/path"
	"github.com/korsmakolnikov/kornvimgen/internal/smartio"
	"github.com/korsmakolnikov/kornvimgen/internal/templates"
	"github.com/spf13/cobra"
	"github.com/spf13/viper"
)

var newCmd = &cobra.Command{
	Use:   "new [path of the custom nvim configuration folder]",
	Short: "generates a basic nvim configuration in a custom directory, installing lazy and a plugin of your choice with your custom configuration",
	Args:  cobra.MinimumNArgs(1),
	Run: func(cmd *cobra.Command, args []string) {
		// TODO init the configuration
		executeNew(cmd, args, &config, &internal.CaseHandler{})
	},
}

func init() {
	rootCmd.AddCommand(newCmd)
}

func executeNew(_ *cobra.Command, args []string, cfg configuration.Configuration, resultHandler internal.ResultManager) {
	buildName := guessBuildName(args)

	// TODO use configuration internal ioManager that points to viper configuration path
	ioManager, err := configuration.NewDefaultConfigFileIoManager()
	if err != nil {
		resultHandler.HandleError("recovering the default setting path %v", err)
	}

	buildPath, err := path.NewPathBuilder().FromDir(filepath.Join(ioManager.ComputeFolder(), "builds")).WithSubFolder(buildName).Build()
	build := configuration.Build{
		Name: buildName,
		Path: buildPath,
	}
	if err != nil {
		resultHandler.HandleError("building the target path of the build %v", err)
	}

	if err := cfg.AddBuild(build); err != nil {
		resultHandler.HandleError("updating the configuration build list %v", err)
	}

	initTemplatable, err := templates.NewInit(map[string]string{
		templates.BUILD_NAME_KEY: buildName,
	})
	if err != nil {
		resultHandler.HandleError("template initialization", err)
	}

	initPath, err := path.NewPathBuilder().FromDir(buildPath.String()).WithFile("init.lua").Build()
	if err != nil {
		resultHandler.HandleError("error computing init file path %v", err)
	}

	if err := executeTemplatable(initTemplatable, smartio.NewIoManager(initPath, smartio.NewDisc())); err != nil {
		resultHandler.HandleError("template execution", err)
	}

	configurationPlugin := viper.GetString("custom_plugin")
	packageLuaTemplatable, err := templates.NewPackage(map[string]string{
		templates.BUILD_NAME_KEY:           buildName,
		templates.CONFIGURATION_PLUGIN_KEY: configurationPlugin,
	})
	if err != nil {
		resultHandler.HandleError("packages file template initialization", err)
	}

	packagesPath, err := path.NewPathBuilder().FromDir(buildPath.String()).WithSubFolder("lua").WithFile("packages.lua").Build()
	if err != nil {
		resultHandler.HandleError("error computing init file path %v", err)
	}

	if err := executeTemplatable(packageLuaTemplatable, smartio.NewIoManager(packagesPath, smartio.NewDisc())); err != nil {
		resultHandler.HandleError("template execution", err)
	}

	if err := cfg.Store(); err != nil {
		resultHandler.HandleError("storing configuration", err)
	}
	resultHandler.HandleSuccess(fmt.Sprintf("build created at path %s", build.Path))
}

func executeTemplatable(tmpl templates.Templetable, ioManager smartio.SmartIO) error {
	err := tmpl.Parse()
	if err != nil {
		return fmt.Errorf("parsing template: %v", err)
	}
	err = tmpl.Prepare(ioManager)
	if err != nil {
		return fmt.Errorf("preparing template in %s: %v", ioManager, err)
	}

	if err := tmpl.Execute(ioManager); err != nil {
		return fmt.Errorf("executing template in %s: %v", ioManager, err)
	}

	return nil
}
