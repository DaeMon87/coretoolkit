package config

import "github.com/spf13/viper"

// Store holds a loaded configuration instance.
type Store struct {
	prefix string
	v      *viper.Viper
	env    string
}

func (s *Store) GetStringIfSet(key string) (string, bool) {
	if s.v.IsSet(s.prefix + key) {
		return s.v.GetString(s.prefix + key), true
	}
	if !s.v.IsSet(key) {
		return "", false
	}
	return s.v.GetString(key), true
}

func (s *Store) GetIntIfSet(key string) (int, bool) {
	if s.v.IsSet(s.prefix + key) {
		return s.v.GetInt(s.prefix + key), true
	}
	if !s.v.IsSet(key) {
		return -1, false
	}
	return s.v.GetInt(key), true
}

func (s *Store) GetIfSet(key string) (any, bool) {
	if s.v.IsSet(s.prefix + key) {
		return s.v.Get(s.prefix + key), true
	}
	if !s.v.IsSet(key) {
		return nil, false
	}
	return s.v.Get(key), true
}

func (s *Store) GetBoolIfSet(key string) (bool, bool) {
	if s.v.IsSet(s.prefix + key) {
		return s.v.GetBool(s.prefix + key), true
	}
	if !s.v.IsSet(key) {
		return false, false
	}
	return s.v.GetBool(key), true
}

func (s *Store) GetString(key string, defaultValue string) string {
	if s.v.IsSet(s.prefix + key) {
		return s.v.GetString(s.prefix + key)
	}
	if !s.v.IsSet(key) {
		return defaultValue
	}
	return s.v.GetString(key)
}

func (s *Store) GetInt(key string, defaultValue int) int {
	if s.v.IsSet(s.prefix + key) {
		return s.v.GetInt(s.prefix + key)
	}
	if !s.v.IsSet(key) {
		return defaultValue
	}
	return s.v.GetInt(key)
}

func (s *Store) Get(key string, defaultValue any) any {
	if s.v.IsSet(s.prefix + key) {
		return s.v.Get(s.prefix + key)
	}
	if !s.v.IsSet(key) {
		return defaultValue
	}
	return s.v.Get(key)
}

func (s *Store) GetBool(key string, defaultValue bool) bool {
	if s.v.IsSet(s.prefix + key) {
		return s.v.GetBool(s.prefix + key)
	}
	if !s.v.IsSet(key) {
		return defaultValue
	}
	return s.v.GetBool(key)
}

func (s *Store) ApplicationName(defaultApplicationName string) string {
	return s.GetString("ApplicationName", defaultApplicationName)
}

// ParseCoreSettings populates CoreSettings from the store, using the provided
// defaults when keys are not set.
func (s *Store) ParseCoreSettings(defaultApplicationName, defaultListeningPort string, defaultLogLevel int) CoreSettings {
	return CoreSettings{
		ApplicationName: s.GetString("ApplicationName", defaultApplicationName),
		ListeningPort:   s.GetString("Port", defaultListeningPort),
		LogLevel:        s.GetInt("LogLevel", defaultLogLevel),
	}
}

func (s *Store) Environment() string {
	return s.env
}
