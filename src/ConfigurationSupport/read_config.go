package ConfigurationSupport

import (
	"crypto/aes"
	"crypto/cipher"
	"crypto/rand"
	"encoding/base64"
	"errors"
	"fmt"
	"github.com/spf13/viper"
	"io"
	"os"
	"path/filepath"
	"strings"
	// Import using new name as package conflicts with crypto/rand
)

var (
	part1        = []byte("'^#z'RX`Zt~o1wRnGw#;O({A]$t'<9&*")
	part2        = []byte("W0?}X-xYh7he¬I201RVs@£nn¬]b~{{1k")
	configPrefix string
)

// GetKey returns the encryption key
func GetKey() []byte {
	dest := []byte("00000000000000000000000000000000")
	for i := range part1 {
		dest[i] = part1[i] ^ part2[i]
	}
	return dest
}

var filename = "/config.json"
var environment string

func InitialRead(caller, override string) error {
	_, executableFileName := filepath.Split(caller)
	// if the file is called debug or debug_test, then we are running within go so replace the exe name.
	if executableFileName == "debug" || executableFileName == "debug.test" {
		executableFileName = override
	}

	configPrefix = override
	executableFileName = executableFileName + ".json"

	//If no enviromental vairables are set then look in executable root for config file
	viper.SetDefault(RootConfigLocation, "./config")
	viper.SetDefault(EnvironmentConfigLocation, "./config")

	err := viper.BindEnv(EnvironmentConfigLocation)
	err = viper.BindEnv(RootConfigLocation)

	configLocation := viper.GetString(EnvironmentConfigLocation)
	viper.SetConfigFile(filepath.Join(configLocation, EnvironmentConfigFile))
	if err = viper.ReadInConfig(); err != nil {
		return errors.New("Could not find environmental config file: " + err.Error())
	}

	viper.SetConfigFile(filepath.Join(viper.GetString(RootConfigLocation), executableFileName))
	if err = viper.MergeInConfig(); err != nil {
		return errors.New("Could not find service-specific config file: " + err.Error())
	}

	configSpecific := filepath.Join(os.Getenv(RootConfigLocation), configPrefix+executableFileName)
	if configPrefix != "" && fileExists(configSpecific) {
		viper.SetConfigFile(configSpecific)
		if err = viper.MergeInConfig(); err != nil {
			return errors.New("Could not find service-specific config file: " + err.Error())
		}
	}

	//Handle encrypted values
	for _, key := range viper.AllKeys() {
		if strings.HasPrefix(key, ConfigEncryptionPrefix) {
			actualKey := strings.TrimLeft(key, ConfigEncryptionPrefix)
			if !viper.IsSet(actualKey) {
				decryptedvalue := strings.Replace(Decrypt(GetKey(), viper.GetString(key)), "\r\n", "", -1)
				viper.Set(actualKey, decryptedvalue)
			}
		}
	}

	return err
}

func fileExists(path string) bool {
	if _, err := os.Stat(path); os.IsNotExist(err) {
		return false
	}
	return true
}

// Encrypt - encrypt string to base64 crypto using AES
func Encrypt(key []byte, text string) string {
	// key := []byte(keyText)
	plaintext := []byte(text)

	block, err := aes.NewCipher(key)
	if err != nil {
		panic(err)
	}

	// The IV needs to be unique, but not secure. Therefore, it's common to
	// include it at the beginning of the ciphertext.
	ciphertext := make([]byte, aes.BlockSize+len(plaintext))
	iv := ciphertext[:aes.BlockSize]
	if _, err := io.ReadFull(rand.Reader, iv); err != nil {
		panic(err)
	}

	stream := cipher.NewCFBEncrypter(block, iv)
	stream.XORKeyStream(ciphertext[aes.BlockSize:], plaintext)

	// convert to base64
	return base64.URLEncoding.EncodeToString(ciphertext)
}

// Decrypt - decrypt from base64 to decrypted string
func Decrypt(key []byte, cryptoText string) string {
	ciphertext, _ := base64.URLEncoding.DecodeString(cryptoText)

	block, err := aes.NewCipher(key)
	if err != nil {
		panic(err)
	}

	// The IV needs to be unique, but not secure. Therefore it's common to
	// include it at the beginning of the ciphertext.
	if len(ciphertext) < aes.BlockSize {
		panic("ciphertext too short")
	}
	iv := ciphertext[:aes.BlockSize]
	ciphertext = ciphertext[aes.BlockSize:]

	stream := cipher.NewCFBDecrypter(block, iv)

	// XORKeyStream can work in-place if the two arguments are the same.
	stream.XORKeyStream(ciphertext, ciphertext)

	return fmt.Sprintf("%s", ciphertext)
}

func GenerateRandomBytes(n int) ([]byte, error) {
	b := make([]byte, n)
	_, err := rand.Read(b)
	// Note that err == nil only if we read len(b) bytes.
	if err != nil {
		return nil, err
	}

	return b, nil
}

// GenerateKey returns a URL-safe, base64 encoded
// securely generated random string.
func GenerateKey(s int) ([]byte, error) {
	b, err := GenerateRandomBytes(s)
	return b, err
}

func GetStringIfSet(key string) (string, bool) {
	if viper.IsSet(configPrefix + key) {
		return viper.GetString(configPrefix + key), true
	}
	if !viper.IsSet(key) {
		return "", false
	}
	return viper.GetString(key), true
}

func GetIntIfSet(key string) (int, bool) {
	if viper.IsSet(configPrefix + key) {
		return viper.GetInt(configPrefix + key), true
	}
	if !viper.IsSet(key) {
		return -1, false
	}
	return viper.GetInt(key), true
}

func GetIfSet(key string) (interface{}, bool) {
	if viper.IsSet(configPrefix + key) {
		return viper.Get(configPrefix + key), true
	}
	if !viper.IsSet(key) {
		return nil, false
	}
	return viper.Get(key), true
}

func GetBoolIfSet(key string) (bool, bool) {
	if viper.IsSet(configPrefix + key) {
		return viper.GetBool(configPrefix + key), true
	}
	if !viper.IsSet(key) {
		return false, false
	}
	return viper.GetBool(key), true
}

func GetString(key string, defaultValue string) string {
	if viper.IsSet(configPrefix + key) {
		return viper.GetString(configPrefix + key)
	}
	if !viper.IsSet(key) {
		return defaultValue
	}
	return viper.GetString(key)
}

func GetInt(key string, defaultValue int) int {
	if viper.IsSet(configPrefix + key) {
		return viper.GetInt(configPrefix + key)
	}
	if !viper.IsSet(key) {
		return defaultValue
	}
	return viper.GetInt(key)
}

func Get(key string, defaultValue interface{}) interface{} {
	if viper.IsSet(configPrefix + key) {
		return viper.Get(configPrefix + key)
	}
	if !viper.IsSet(key) {
		return defaultValue
	}
	return viper.Get(key)
}

func GetBool(key string, defaultValue bool) bool {
	if viper.IsSet(configPrefix + key) {
		return viper.GetBool(configPrefix + key)
	}
	if !viper.IsSet(key) {
		return defaultValue
	}
	return viper.GetBool(key)
}

func GetApplicationName(defaultApplicationName string) string {
	return GetString("ApplicationName", defaultApplicationName)
}

func PrintEnvironment() string {
	return environment
}
