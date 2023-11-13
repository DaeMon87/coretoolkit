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
	AccessPort      string `json:"Port"`
}

type LogLevel int32
