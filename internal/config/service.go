package config

type Service interface {
	GetOrDefault(key string, defaultValue any) (string, bool)

	Set(key string, value any) error
}

func NewConfigService() (Service, error) {
	return newVaultService("", "")
}
