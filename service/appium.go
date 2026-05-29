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

// ConnectADB подключается к Redroid-контейнеру по TCP
func (s *AppiumService) ConnectADB(port int) (string, error) {
	addr := fmt.Sprintf("%s:%d", s.cfg.RedroidHost, port)
	cmd := exec.Command("adb", "connect", addr)
	out, err := cmd.CombinedOutput()
	if err != nil {
		return "", fmt.Errorf("adb connect failed: %v | %s", err, out)
	}
	if !strings.Contains(strings.ToLower(string(out)), "connected") {
		return "", fmt.Errorf("adb connect unexpected output: %s", out)
	}
	// Для Redroid UDID обычно совпадает с адресом подключения
	return addr, nil
}

// StartSession создаёт сессию Appium для конкретного устройства и приложения
func (s *AppiumService) StartSession(udid, pkg, activity string) (*selenium.WebDriver, error) {
	caps := selenium.Capabilities{
		"platformName":              "Android",
		"appium:automationName":     "UiAutomator2",
		"appium:deviceName":         "Redroid",
		"appium:udid":               udid,
		"appium:appPackage":         pkg,
		"appium:appActivity":        activity,
		"appium:noReset":            true,
		"appium:newCommandTimeout":  120,
		"appium:waitForIdleTimeout": 0, // Отключаем ожидание анимаций для скорости
	}

	driver, err := selenium.NewRemote(caps, s.cfg.AppiumURL+"/wd/hub")
	if err != nil {
		return nil, fmt.Errorf("appium session failed: %w", err)
	}
	return driver, nil
}

// FindAndClickItem ищет товар и кликает по нему
func (s *AppiumService) FindAndClickItem(driver *selenium.WebDriver, itemName string) error {
	xpath := fmt.Sprintf(`//android.widget.TextView[contains(@text, '%s')]`, itemName)

	for i := 0; i < 10; i++ {
		elem, err := driver.FindElement(selenium.ByXPATH, xpath)
		if err == nil {
			displayed, _ := elem.IsDisplayed()
			if displayed {
				log.Printf("✅ Found '%s' on screen", itemName)
				return s.ClickElement(driver, elem)
			}
		}

		log.Printf("🔍 Scrolling... (%d/10)", i+1)
		if err := s.ScrollDown(driver); err != nil {
			log.Printf("⚠️ Scroll error: %v", err)
			break
		}
		time.Sleep(400 * time.Millisecond)
	}
	return fmt.Errorf("item '%s' not found after scrolling", itemName)
}

// ScrollDown использует нативный жест Appium
func (s *AppiumService) ScrollDown(driver *selenium.WebDriver) error {
	_, err := driver.ExecuteScript("mobile: scrollGesture", []interface{}{
		map[string]interface{}{
			"left": 0, "top": 1000, "width": 1080, "height": 1000,
			"direction": "down", "percent": 3.0, "speed": 5000,
		},
	})
	return err
}

// ClickElement кликает в центр элемента
func (s *AppiumService) ClickElement(driver *selenium.WebDriver, elem selenium.WebElement) error {
	loc, _ := elem.Location()
	sz, _ := elem.Size()
	x := loc.X + sz.Width/2
	y := loc.Y + sz.Height/2

	_, err := driver.ExecuteScript("mobile: clickGesture", []interface{}{
		map[string]interface{}{"x": x, "y": y},
	})
	if err != nil {
		return elem.Click()
	}
	return nil
}

func (s *AppiumService) CloseSession(driver *selenium.WebDriver) {
	if driver != nil {
		driver.Quit()
	}
}
