package ConfigurationSupport

const (
	RootConfigLocation        string = "CToolConfigRoot"
	EnvironmentConfigLocation string = "CToolEnvironmentConfig"
	EnvironmentConfigFile     string = "EnvironmentalConfig.json"
	ConfigEncryptionPrefix    string = "enc_"
)

// ConfigSettingsCore : JSON representation of the config file.
type ConfigSettingsCore struct {
	ApplicationName string `json:"ApplicationName"`
	ListeningPort   string `json:"Port"`
	LogLevel        int    `json:"LogLevel"`
}

type LogLevel int32
