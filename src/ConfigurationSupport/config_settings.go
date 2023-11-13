package ConfigurationSupport

import (
	"encoding/json"
	"fmt"
	"strings"
)

// these two private functions are only used for unit testing
//
// set the config file name, chnage from teh default
func (m *ConfigSettingsCore) SetTestConfigFileName(name string) {
	filename = name
}

// GetApplicationName : accessor for name
func (m *ConfigSettingsCore) GetApplicationName() string {
	if m != nil {
		return m.ApplicationName
	}
	return ""
}

// load the settings from a json string rather than the config file.
func (m *ConfigSettingsCore) readString(sampleJSON string) error {
	var err error
	jsonParser := json.NewDecoder(strings.NewReader(sampleJSON))
	if err = jsonParser.Decode(&m); err != nil {
		fmt.Printf("parsing test json string %s", err.Error())
	}
	return err
}

// PrintEnvironment : accessor for environment
func (m *ConfigSettingsCore) PrintEnvironment() string {
	return environment
}
