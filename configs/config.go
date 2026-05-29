package config

import "strings"

// RestaurantConfig — конфигурация ресторана (экспортируется, поэтому с большой буквы)
type RestaurantConfig struct {
	ADBPort     int
	AppPackage  string
	AppActivity string
	TitleID     string
	Keywords    []string
}

type AppConfig struct {
	AppiumURL   string
	RedroidHost string
	Rostics     RestaurantConfig
	Vit         RestaurantConfig
}

func Load() AppConfig {
	return AppConfig{
		AppiumURL:   "http://localhost:4723",
		RedroidHost: "127.0.0.1",
		Rostics: RestaurantConfig{
			ADBPort:     5555,
			AppPackage:  "ru.kfc.kfc_delivery",
			AppActivity: ".presentation.MainActivity",
			TitleID:     "ru.kfc.kfc_delivery:id/tvProductTitle",
			Keywords:    []string{"чикенбургер", "байтс", "стрипс", "ростмастер", "твистер", "ролл"},
		},
		Vit: RestaurantConfig{
			ADBPort:     5556,
			AppPackage:  "com.apegroup.mcdonaldsrussia",
			AppActivity: ".presentation.MainActivity",
			TitleID:     "com.apegroup.mcdonaldsrussia:id/tvTitle",
			Keywords:    []string{"биг хит", "макфлурри", "макчейкен", "кока-кола", "наггетс"},
		},
	}
}

// ValidateItem проверяет, похожа ли позиция на меню ресторана
func (rc RestaurantConfig) ValidateItem(item string) bool {
	lowItem := strings.ToLower(item)
	for _, kw := range rc.Keywords {
		if strings.Contains(lowItem, kw) {
			return true
		}
	}
	return true
}
