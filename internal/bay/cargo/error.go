package cargo

// ConfigError is an invalid config, or files of main that the config cannot take: the CLI exits 2 on it. config.Error
// is the same type, for the callers outside cargo
type ConfigError struct{ Message string }

func (configErr ConfigError) Error() string { return configErr.Message }
