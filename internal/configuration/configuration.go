// Package configuration is responsible for maintaining the configuration yaml file
// that contains the available build database and the options
package configuration

// TODO rimpiazza tutte le string con gli smarth path
// configuration ha troppe responsabilità. Va diviso in una classe che si occupa del FILE di configurazione
// e una classe che si occupa del registry delle builds.
// a SmartIO vanno date le responsabilità di cleanup e invece che storare stringhe qui vanno starete chiavi->SmartIO
// Si può astrarre viper e renderlo testabile

import (
	"errors"
	"fmt"
	"os"

	"github.com/korsmakolnikov/kornvimgen/internal/path"
	"github.com/korsmakolnikov/kornvimgen/internal/smartio"
	"github.com/spf13/viper"
)

const (
	DefaultConfigurationFolder   = ".config/kornvim"
	DefaultConfigurationFileName = "config"
)

type Configuration interface {
	AddBuild(Build) error
	Store() error
	GetBuildPath(string) (path.Path, error)
}

type Build struct {
	Name string
	Path path.Path
}

type ConfigFile struct {
	// TODO embed here the SmartIO
	CurrentBuild string `mapstructure:"current"`
}

type Config struct {
	ConfigFile
	Builds map[string]path.Path `mapstructure:"builds"`
}

func NewDefaultConfigFileIoManager() (smartio.SmartIO, error) {
	path, err := path.NewPathBuilder().
		FromHome().
		WithSubFolder(DefaultConfigurationFolder).
		WithFile(DefaultConfigurationFileName).
		Build()

	if err != nil {
		return nil, err
	}

	return smartio.NewIoManager(path, smartio.NewDisc()), nil
}

func NewConfigFileIoManager(dir string) (smartio.SmartIO, error) {
	path, err := path.NewFromFilePath(dir)
	if err != nil {
		return nil, err
	}

	return smartio.NewIoManager(path, smartio.NewDisc()), nil
}

func Default() Config {
	builds := make(map[string]path.Path)

	return Config{
		ConfigFile: ConfigFile{},
		Builds:     builds,
	}
}

func (cfg *Config) AddBuild(build Build) error {
	buildName := build.Name
	if _, ok := cfg.Builds[buildName]; ok {
		return errors.New("the build already exists")
	}
	cfg.Builds[buildName] = build.Path

	return nil
}

func (cfg *Config) DeleteBuild(buildName string) error {
	if cfg.CurrentBuild == buildName {
		return errors.New("the current build cannot be deleted")
	}

	delete(cfg.Builds, buildName)

	return nil
}

func (cfg Config) GetBuildPath(buildName string) (path path.Path, err error) {
	err = fmt.Errorf("cannot find the build name '%s' in %v", buildName, cfg.getBuildsList())

	for buildNameKey, pathValue := range cfg.Builds {
		if buildName == buildNameKey {
			path = pathValue
			err = nil
			break
		}
	}

	if nil == path {
		err = errors.New("the path for the build is not valid or nil")
		return
	}

	return
}

func (cfg Config) GetCurrentPath() (path.Path, error) {
	path, err := cfg.GetBuildPath(cfg.CurrentBuild)
	if err != nil {
		return nil, fmt.Errorf("current build not set: %v", err)
	}

	return path, nil
}

func (cfg Config) getBuildsList() (builds []string) {
	for k := range cfg.Builds {
		builds = append(builds, k)
	}

	return
}

type PersistentConfig struct {
	Config
	smartio.SmartIO
}

func NewPersistentConfig(config Config, ioManager smartio.SmartIO) *PersistentConfig {
	return &PersistentConfig{
		Config:  config,
		SmartIO: ioManager,
	}
}

func (cfg *PersistentConfig) InitConfigurationFile() error {
	err := cfg.Touch()
	if err != nil {
		return err
	}

	return nil
}

func (cfg *PersistentConfig) InitDefaultConfiguration() error {
	if !cfg.IsExisting() {

	}

	return nil
}

func (cfg *PersistentConfig) IsExisting() (isExisting bool) {
	if _, err := os.Stat(cfg.String()); err == nil {
		isExisting = true
	}

	return
}

func (cfg *PersistentConfig) Store() error {
	settingFilePath := viper.ConfigFileUsed()
	viper.Set("current", cfg.CurrentBuild)
	viper.Set("builds", cfg.Builds)
	if err := viper.WriteConfigAs(settingFilePath); err != nil {
		return fmt.Errorf("error while storing the kornvim configuration file: %v", err)
	}

	return nil
}

func (cfg *PersistentConfig) Load() error {
	settingFilePath := viper.GetString("setting")
	if err := viper.ReadInConfig(); err != nil {
		if _, ok := err.(viper.ConfigFileNotFoundError); ok {
			return fmt.Errorf("the configuration file you have provided doesn't exist at: %s, %v", settingFilePath, err)
		} else {
			return fmt.Errorf("the configuration file is corrupted at: %s, %v", settingFilePath, err)
		}
	}

	if err := viper.Unmarshal(cfg); err != nil {
		return fmt.Errorf("the configuration cannot be unmarshaled: %v", err)
	}

	if cfg.Builds == nil {
		cfg.Builds = make(map[string]path.Path)
	}

	return nil
}
