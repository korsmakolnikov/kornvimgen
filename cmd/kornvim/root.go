package main

import (
	"fmt"
	"os"

	"github.com/korsmakolnikov/kornvimgen/internal/configuration"
	"github.com/korsmakolnikov/kornvimgen/internal/path"
	"github.com/korsmakolnikov/kornvimgen/internal/smartio"
	"github.com/spf13/cobra"
	"github.com/spf13/viper"
)

var settingFilePath string

var config configuration.PersistentConfig

var rootCmd = &cobra.Command{
	Use:   "kornvim",
	Short: "A handy cli tool for running Neovim with custom configurations",
	Long: `
kornvim handle a Neovim configuration database for you. You can set one "build" 
as the current configuration and kornvim will run it as the default, or you can 
try or run different instances of Neovim pointing to different configurations.
`,
}

func Execute() error {
	if err := rootCmd.Execute(); err != nil {
		fmt.Println(err)
		return err
	}
	return nil
}

func init() {
	defaultSettingFilePath, err := configuration.NewDefaultConfigFileIoManager()
	if err != nil {
		fmt.Println(err)
		os.Exit(1)
	}

	cobra.OnInitialize(initConfig)
	rootCmd.PersistentFlags().
		StringVar(
			&settingFilePath,
			"setting",
			defaultSettingFilePath.String(),
			fmt.Sprintf("setting file (default is %s)", defaultSettingFilePath),
		)
	viper.BindPFlag("setting", rootCmd.PersistentFlags().Lookup("setting"))
}

// TODO turn this into a configuration behavior that returns the correct configuration (existing one or a new one) and use it to instantiate the spies in the tests
func initConfig() {
	settingFilePath := viper.GetString("setting")
	smartPath, err := path.NewFromFilePath(settingFilePath)
	if err != nil {
		fmt.Println(err)
		os.Exit(1)
	}

	smartIO := smartio.NewIoManager(smartPath, smartio.NewDisc())

	// TODO abstract viper interactions
	// TODO these next two are likely already executed bu defaultCfg.Store()
	viper.SetConfigFile(smartIO.String())
	viper.AddConfigPath(smartIO.ComputeFolder())

	defaultCfg := configuration.NewPersistentConfig(configuration.Default(), smartIO)
	if !defaultCfg.IsExisting() {
		err = defaultCfg.InitConfigurationFile()
		if err != nil {
			fmt.Println(fmt.Errorf("[error] failing creating the configuration file %v", err))
			os.Exit(1)
		}

		err = defaultCfg.Store()
		if err != nil {
			fmt.Println(fmt.Errorf("[error] configuration storing fails %v", err))
			os.Exit(1)
		}
	}

	// TODO to remove the global configuration (not really needed) let's put this before instantiating the execution function as a new variable
	if err := config.Load(); err != nil {
		fmt.Println(err)
		os.Exit(1)
	}
}
