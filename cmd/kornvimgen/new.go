package main

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"

	"github.com/korsmakolnikov/kornvimgen/pkg/configuration"
	"github.com/korsmakolnikov/kornvimgen/pkg/folder_manager"
	"github.com/korsmakolnikov/kornvimgen/pkg/templates"
	"github.com/spf13/cobra"
	"github.com/spf13/viper"
)

var newCmd = &cobra.Command{
	Use:   "new [path of the custom nvim configuration folder]",
	Short: "generates a basic nvim configuration in a custom directory, installing lazy and a plugin of your choice with your custom configuration",
	Args:  cobra.MinimumNArgs(1),
	Run: func(cmd *cobra.Command, args []string) {
		executeNew(cmd, args)
	},
}

func init() {
	rootCmd.AddCommand(newCmd)
}

func executeNew(_ *cobra.Command, args []string) {
	buildName := guessBuildName(args)

	basePath, err := configuration.DefaultSettingPath()
	if err != nil {
		fmt.Printf("[error] recovering the default setting path %s", err)
		os.Exit(1)
	}
	buildsPath := filepath.Join(basePath, "builds/")
	buildPath := filepath.Join(buildsPath, buildName)

	if err := config.AddBuild(buildName, buildPath); err != nil {
		fmt.Printf("[error] updating the configuration build list %s", err)
		os.Exit(1)
	}

	fmInit := folder_manager.NewFolderManager(basePath)
	initTemplatable, err := templates.NewInit(fmInit)
	if err != nil {
		fmt.Println(err)
		os.Exit(1)
	}

	if err := executeTemplatable(initTemplatable); err != nil {
		fmt.Println(err)
		os.Exit(1)
	}

	fmPackage := folder_manager.NewFolderManager(basePath)
	packageLuaTemplatable, err := templates.NewPackage(fmPackage)
	packageLuaTemplatable.WithDefaultPlugin(viper.GetString("custom_plugin"))
	if err != nil {
		fmt.Println(err)
		os.Exit(1)
	}

	if err := executeTemplatable(packageLuaTemplatable); err != nil {
		fmt.Println(err)
		os.Exit(1)
	}

	if err := config.Store(); err != nil {
		fmt.Printf("[error] storing the configuration %s", err)
		os.Exit(1)
	}
	fmt.Println("[info] file created at path")
}

func executeTemplatable(tmpl templates.Templetable) error {
	err := tmpl.Parse()
	if err != nil {
		return errors.Join(errors.New("[error] parsing template"), err)
	}
	ioManager, err := tmpl.Prepare()
	if err != nil {
		return errors.Join(errors.New("[error], preparing template"), err)
	}

	if err := tmpl.Execute(ioManager); err != nil {
		return errors.Join(errors.New("[error] executing template"), err)
	}

	return nil
}
