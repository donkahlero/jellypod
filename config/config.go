package config

import (
	"errors"
	"os"
	"path/filepath"

	"github.com/spf13/viper"
)

const (
	KeyJellyfinURL  = "jellyfin_url"
	KeyJellyfinUser = "jellyfin_user"
	KeyJellyfinPass = "jellyfin_pass"

	dirName  = ".jellypod"
	fileName = "config"
	fileType = "yaml"
)

func Load() error {
	dir, err := dir()
	if err != nil {
		return err
	}

	viper.AddConfigPath(dir)
	viper.SetConfigName(fileName)
	viper.SetConfigType(fileType)
	viper.SetConfigPermissions(0o600)

	if err := viper.ReadInConfig(); err != nil {
		if errors.As(err, &viper.ConfigFileNotFoundError{}) {
			return nil
		}

		return err
	}

	return nil
}

func Complete() bool {
	for _, key := range []string{
		KeyJellyfinURL,
		KeyJellyfinUser,
		KeyJellyfinPass,
	} {
		if viper.GetString(key) == "" {
			return false
		}
	}

	return true
}

func SaveJellyfin(url, user, pass string) error {
	dir, err := dir()
	if err != nil {
		return err
	}

	if err := os.MkdirAll(dir, 0o700); err != nil {
		return err
	}

	viper.Set(KeyJellyfinURL, url)
	viper.Set(KeyJellyfinUser, user)
	viper.Set(KeyJellyfinPass, pass)

	return viper.WriteConfigAs(filepath.Join(dir, fileName))
}

func dir() (string, error) {
	home, err := os.UserHomeDir()
	if err != nil {
		return "", err
	}

	return filepath.Join(home, dirName), nil
}
