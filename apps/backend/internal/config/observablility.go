package config

type ObeservabilityConfig struct {
	ServiceName string `koanf:"serviceName" validate:"required"`
	Enviroment  string `koanf:"enviroment" validate:"required"`

}

type LoggingConfig struct {
	 
}
