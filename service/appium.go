package service

import (
	"fmt"
	"log"
	"os/exec"
	"strings"
	"time"

	config "github.com/notshtrikhcode/ordering-microservice/configs"
	"github.com/tebeka/selenium"
)

type AppiumService struct {
	cfg config.AppConfig
}

func New(cfg config.AppConfig) *AppiumService {
	return &AppiumService{cfg: cfg}
}

func (s *AppiumService) GetConfig(restaurant string) (config.RestaurantConfig, error) {
	switch strings.ToLower(restaurant) {
	case "rostics":
		return s.cfg.Rostics, nil
	case "vit":
		return s.cfg.Vit, nil
	default:
		return config.RestaurantConfig{}, fmt.Errorf("неизвестный ресторан: %s", restaurant)
	}
}

// ConnectADB подключается к Redroid-контейнеру по TCP
func (s *AppiumService) ConnectADB(port int) (string, error) {
	addr := fmt.Sprintf("%s:%d", s.cfg.RedroidHost, port)
	cmd := exec.Command("adb", "connect", addr)
	_, err := cmd.CombinedOutput()
	if err != nil {
		return "", fmt.Errorf("adb connect failed: %w", err)
	}
	return addr, nil
}

// StartSession создаёт сессию Appium для конкретного устройства
// ВАЖНО: возвращаем selenium.WebDriver (интерфейс), а не *selenium.WebDriver
func (s *AppiumService) StartSession(udid, pkg, activity string) (selenium.WebDriver, error) {
	caps := selenium.Capabilities{
		"platformName":              "Android",
		"appium:automationName":     "UiAutomator2",
		"appium:deviceName":         "Redroid",
		"appium:udid":               udid,
		"appium:appPackage":         pkg,
		"appium:appActivity":        activity,
		"appium:noReset":            true,
		"appium:newCommandTimeout":  120,
		"appium:waitForIdleTimeout": 0,
	}
	return selenium.NewRemote(caps, s.cfg.AppiumURL+"/wd/hub")
}

// FindAndClickItem ищет товар в меню и кликает по нему
func (s *AppiumService) FindAndClickItem(driver selenium.WebDriver, item string, titleID string) error {
	xpath := fmt.Sprintf(`//android.widget.TextView[@resource-id="%s" and contains(@text, "%s")]`, titleID, item)

	for i := 0; i < 12; i++ {
		elem, err := driver.FindElement(selenium.ByXPATH, xpath)
		if err == nil {
			displayed, _ := elem.IsDisplayed()
			if displayed {
				log.Printf("✅ Найдено '%s' на экране", item)
				return s.ClickElement(driver, elem)
			}
		}

		log.Printf("🔍 Скроллим... (%d/12)", i+1)
		if err := s.ScrollDown(driver); err != nil {
			log.Printf("⚠️ Ошибка скролла: %v", err)
		}
		time.Sleep(400 * time.Millisecond)
	}
	return fmt.Errorf("позиция '%s' не найдена после скролла", item)
}

// ScrollDown использует нативный жест Appium
func (s *AppiumService) ScrollDown(driver selenium.WebDriver) error {
	_, err := driver.ExecuteScript("mobile: scrollGesture", []interface{}{
		map[string]interface{}{
			"left": 0, "top": 800, "width": 1080, "height": 1200,
			"direction": "down", "percent": 3.0, "speed": 5000,
		},
	})
	return err
}

// ClickElement кликает в центр элемента
func (s *AppiumService) ClickElement(driver selenium.WebDriver, elem selenium.WebElement) error {
	loc, _ := elem.Location()
	sz, _ := elem.Size()
	x := loc.X + sz.Width/2
	y := loc.Y + sz.Height/2

	_, err := driver.ExecuteScript("mobile: clickGesture", []interface{}{
		map[string]interface{}{"x": x, "y": y},
	})
	if err != nil {
		log.Println("⚠️ Gesture click failed, fallback to standard click")
		return elem.Click()
	}
	return nil
}

// CloseSession завершает сессию
func (s *AppiumService) CloseSession(driver selenium.WebDriver) {
	if driver != nil {
		driver.Quit()
	}
}
