package superheroapistatuscod

import (
	"fmt"
	"net/http"
	"testing"
)

const (
	baseURL   = "https://superheroapi.com/api/56c40ba62b771f8ea093bd3de67c98e1"
	validID   = "14"   // Действительный ID персонажа Alan Scott
	invalidID = "9999" // Недействительный ID персонажа
)

// Функция для проверки статус-кода
func checkStatusCode(t *testing.T, url string, expectedCode int) {
	resp, err := http.Get(url)
	if err != nil {
		t.Fatalf("Ошибка при выполнении запроса к URL %s: %v", url, err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != expectedCode {
		t.Errorf("Неверный статус-код для URL %s. Ожидалось: %d, получено: %d", url, expectedCode, resp.StatusCode)
	}
}

// Тест для проверки успешного запроса (200 OK)
func TestValidRequest(t *testing.T) {
	url := fmt.Sprintf("%s/%s", baseURL, validID)
	checkStatusCode(t, url, http.StatusOK)
}

// Тест для проверки несуществующего ID (404 Not Found)
func TestInvalidID(t *testing.T) {
	url := fmt.Sprintf("%s/%s", baseURL, invalidID)
	checkStatusCode(t, url, http.StatusNotFound)
}

// Тест для проверки поиска существующего персонажа
func TestHero(t *testing.T) {
	url := fmt.Sprintf("%s/search/Thor", baseURL)
	checkStatusCode(t, url, http.StatusOK)
}

// Тест для проверки поиска несуществующего персонажа
func TestNonHero(t *testing.T) {
	url := fmt.Sprintf("%s/search/NonExistingHero123", baseURL)
	checkStatusCode(t, url, http.StatusNotFound)
}

// Тест для проверки получения информации о силе
func TestPower(t *testing.T) {
	url := fmt.Sprintf("%s/%s/powerstats", baseURL, validID)
	checkStatusCode(t, url, http.StatusOK)
}

// Тест для проверки получения биографии
func TestBiography(t *testing.T) {
	url := fmt.Sprintf("%s/%s/biography", baseURL, validID)
	checkStatusCode(t, url, http.StatusOK)
}

// Тест для проверки получения внешнего вида
func TestAppearance(t *testing.T) {
	url := fmt.Sprintf("%s/%s/appearance", baseURL, validID)
	checkStatusCode(t, url, http.StatusOK)
}

// Запуск всех тестов
func TestAll(t *testing.T) {
	t.Run("TestValidRequest", TestValidRequest)
	t.Run("TestInvalidID", TestInvalidID)
	t.Run("TestHero", TestHero)
	t.Run("TestNonHero", TestNonHero)
	t.Run("TestPower", TestPower)
	t.Run("TestBiography", TestBiography)
	t.Run("TestAppearance", TestAppearance)
}
