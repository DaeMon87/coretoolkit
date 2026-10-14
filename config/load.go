package config

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/spf13/viper"

	"github.com/DaeMon87/coretoolkit/utils"
)

// Load reads and merges configuration files, decrypts prefixed values,
// and returns a Store instance. It does not mutate package-level state.
func Load(caller, override string) (*Store, error) {
	_, executableFileName := filepath.Split(caller)
	// if the file is called debug or debug_test, then we are running within go so replace the exe name.
	if executableFileName == "debug" || executableFileName == "debug.test" {
		executableFileName = override
	}

	executableFileName = executableFileName + ".json"

	v := viper.New()
	v.SetDefault(RootConfigLocation, "./config")
	v.SetDefault(EnvironmentConfigLocation, "./config")

	if err := v.BindEnv(EnvironmentConfigLocation); err != nil {
		return nil, fmt.Errorf("bind env %s: %w", EnvironmentConfigLocation, err)
	}
	if err := v.BindEnv(RootConfigLocation); err != nil {
		return nil, fmt.Errorf("bind env %s: %w", RootConfigLocation, err)
	}

	configLocation := v.GetString(EnvironmentConfigLocation)
	v.SetConfigFile(filepath.Join(configLocation, EnvironmentConfigFile))
	if err := v.ReadInConfig(); err != nil {
		return nil, fmt.Errorf("could not find environmental config file: %w", err)
	}

	v.SetConfigFile(filepath.Join(v.GetString(RootConfigLocation), executableFileName))
	if err := v.MergeInConfig(); err != nil {
		return nil, fmt.Errorf("could not find service-specific config file: %w", err)
	}

	configSpecific := filepath.Join(os.Getenv(RootConfigLocation), override+executableFileName)
	if override != "" && fileExists(configSpecific) {
		v.SetConfigFile(configSpecific)
		if err := v.MergeInConfig(); err != nil {
			return nil, fmt.Errorf("could not find service-specific config file: %w", err)
		}
	}

	for _, key := range v.AllKeys() {
		if after, ok := strings.CutPrefix(key, EncryptionPrefix); ok {
			actualKey := after
			if !v.IsSet(actualKey) {
				decryptedValue, decryptErr := utils.Decrypt(utils.GetKey(), v.GetString(key))
				if decryptErr != nil {
					return nil, fmt.Errorf("could not decrypt config value: %w", decryptErr)
				}
				decryptedValue = strings.ReplaceAll(decryptedValue, "\r\n", "")
				v.Set(actualKey, decryptedValue)
			}
		}
	}

	return &Store{
		prefix: override,
		v:      v,
	}, nil
}

func fileExists(path string) bool {
	if _, err := os.Stat(path); os.IsNotExist(err) {
		return false
	}
	return true
}
