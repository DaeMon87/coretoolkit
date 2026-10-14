package config

const (
	RootConfigLocation        = "CToolConfigRoot"
	EnvironmentConfigLocation = "CToolEnvironmentConfig"
	EnvironmentConfigFile     = "EnvironmentalConfig.json"
	EncryptionPrefix          = "enc_"
)

// CoreSettings is the JSON representation of core config fields.
type CoreSettings struct {
	ApplicationName string `json:"ApplicationName"`
	ListeningPort   string `json:"Port"`
	LogLevel        int    `json:"LogLevel"`
}
