package globals

import (
	"os"
	"strings"
)

func ReadExternalSetting(envName string) string {
	if v := strings.TrimSpace(os.Getenv(envName)); v != "" {
		return v
	}
	path := strings.TrimSpace(os.Getenv("NN_FRIENDS_KEYS_FILE"))
	if path == "" {
		path = "/etc/openpak/nn-friends-access-key.env"
	}
	b, err := os.ReadFile(path)
	if err != nil {
		return ""
	}
	prefix := envName + "="
	for _, line := range strings.Split(string(b), "\n") {
		line = strings.TrimSpace(line)
		if strings.HasPrefix(line, prefix) {
			return strings.TrimSpace(strings.TrimPrefix(line, prefix))
		}
	}
	return ""
}
