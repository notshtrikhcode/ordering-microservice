package config

type AppConfig struct {
	AppiumURL   string
	RedroidHost string
	Rostics     DeviceConfig
	Vit         DeviceConfig
}

type DeviceConfig struct {
	ADBPort     int
	AppPackage  string
	AppActivity string
}

func Load() AppConfig {
	return AppConfig{
		AppiumURL:   "http://localhost:4723",
		RedroidHost: "127.0.0.1",
		Rostics: DeviceConfig{
			ADBPort:     5555,
			AppPackage:  "ru.kfc.kfc_delivery",
			AppActivity: ".presentation.MainActivity",
		},
		Vit: DeviceConfig{
			ADBPort:     5556,
			AppPackage:  "com.apegroup.mcdonaldsrussia",
			AppActivity: ".presentation.MainActivity",
		},
	}
}
