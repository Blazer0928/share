package config

type Config struct {
	Port int

	ChunkSize int

	DeviceName string
}

func New() *Config {

	return &Config{

		Port: 38491,

		ChunkSize: 4 * 1024 * 1024,

		DeviceName: "Share Device",
	}
}
