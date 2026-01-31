package main

import (
	"fmt"
	"log"
	"os"

	"github.com/korsmakolnikov/kornvimgen/internal/configuration"
	"github.com/korsmakolnikov/kornvimgen/internal/path"
	"github.com/korsmakolnikov/kornvimgen/internal/smartio"
	"github.com/spf13/cobra"
	"github.com/spf13/viper"
)

var (
	settingFilePath           string
	customConfigurationPlugin string
	config                    configuration.PersistentConfig
)

const defaultCustomPlugin = "korsmakolnikov/kornvim_configurator"

var rootCmd = &cobra.Command{
	Use:   "kornvimgen",
	Short: "A cli tool for generating neovim configurations",
	Long: `
kornvimgen is a tool to generate neovim configurations in a kornvim fashion
The new command generate a Neovim configuration folder (the build).`,
}

func Execute() error {
	if err := rootCmd.Execute(); err != nil {
		log.Println(err)
		return err
	}

	return nil
}

func init() {
	defaultIoManager, err := configuration.NewDefaultConfigFileIoManager()
	if err != nil {
		fmt.Println(err)
		os.Exit(1)
	}

	cobra.OnInitialize(initConfig)
	rootCmd.PersistentFlags().
		StringVar(
			&settingFilePath,
			"setting",
			defaultIoManager.String(),
			fmt.Sprintf("setting file (default is %s)", defaultIoManager),
		)
	rootCmd.PersistentFlags().
		StringVar(
			&customConfigurationPlugin,
			"plugin",
			defaultCustomPlugin,
			"your configuration code lazy-compatible plugin namespace",
		)
	viper.BindPFlag("setting", rootCmd.PersistentFlags().Lookup("setting"))
	viper.BindPFlag("custom_plugin", rootCmd.PersistentFlags().Lookup("plugin"))
}

func initConfig() {
	settingFilePath := viper.GetString("setting")
	smartPath, err := path.NewFromFilePath(settingFilePath)
	if err != nil {
		fmt.Println(err)
		os.Exit(1)
	}

	smartIO := smartio.NewIoManager(smartPath, smartio.NewDisc())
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

	if err := config.Load(); err != nil {
		fmt.Println(err)
		os.Exit(1)
	}
}

func guessBuildName(args []string) (buildName string) {
	if len(args) > 0 {
		buildName = args[0]
	}

	return
}
