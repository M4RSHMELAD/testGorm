package main

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
)

const (
	baseURL = "http://localhost:8080/api/v1"
)

type User struct {
	UserID string `json:"user_id"`
	Email  string `json:"email"`
	Name   string `json:"name"`
	Age    int    `json:"age"`
	Number int    `json:"number"`
}

func main() {
	fmt.Println("🧪 Тестирование API (2 ручки)")
	fmt.Println("==============================")

	// 1. Сначала проверим, что сервер вообще жив
	testHealth()

	// 2. ТЕСТ 1: Создание пользователя (POST /users/create)
	fmt.Println("\n📝 ТЕСТ 1: Создание пользователя")
	testCreateUser()

	// 3. ТЕСТ 2: Получение всех пользователей (GET /users)
	fmt.Println("\n📋 ТЕСТ 2: Получение всех пользователей")
	testGetAllUsers()
}

// Проверка health endpoint
func testHealth() {
	resp, err := http.Get("http://localhost:8080/health")
	if err != nil {
		fmt.Printf("❌ Сервер не доступен: %v\n", err)
		return
	}
	defer resp.Body.Close()

	body, _ := io.ReadAll(resp.Body)
	fmt.Printf("✅ Сервер работает: %s\n", string(body))
}

// Тест создания пользователя
func testCreateUser() {
	// Создаем тестового пользователя
	newUser := map[string]interface{}{
		"email":  "test@mail.com",
		"name":   "Тестовый Пользователь",
		"age":    25,
		"number": 12345,
	}

	// Конвертируем в JSON
	jsonData, _ := json.Marshal(newUser)

	// Отправляем запрос
	resp, err := http.Post(
		baseURL+"/users/create",
		"application/json",
		bytes.NewBuffer(jsonData),
	)
	if err != nil {
		fmt.Printf("❌ Ошибка запроса: %v\n", err)
		return
	}
	defer resp.Body.Close()

	// Читаем ответ
	body, _ := io.ReadAll(resp.Body)

	fmt.Printf("   Статус: %d\n", resp.StatusCode)
	fmt.Printf("   Ответ: %s\n", string(body))

	if resp.StatusCode == 201 {
		fmt.Println("✅ Пользователь успешно создан!")

		// Парсим ответ, чтобы получить ID созданного пользователя
		var createdUser User
		json.Unmarshal(body, &createdUser)
		fmt.Printf("   ID созданного пользователя: %s\n", createdUser.UserID)
	} else {
		fmt.Println("❌ Ошибка при создании пользователя")
	}
}

// Тест получения всех пользователей
func testGetAllUsers() {
	resp, err := http.Get(baseURL + "/users/")
	if err != nil {
		fmt.Printf("❌ Ошибка запроса: %v\n", err)
		return
	}
	defer resp.Body.Close()

	body, _ := io.ReadAll(resp.Body)

	fmt.Printf("   Статус: %d\n", resp.StatusCode)

	// Парсим список пользователей
	var users []User
	err = json.Unmarshal(body, &users)

	if err != nil {
		// Если не получилось распарсить как массив, возможно это другая структура
		fmt.Printf("   Ответ: %s\n", string(body))
	} else {
		fmt.Printf("   Найдено пользователей: %d\n", len(users))
		for i, user := range users {
			fmt.Printf("   %d. %s | %s | Возраст: %d\n",
				i+1, user.Name, user.Email, user.Age)
		}
	}
}
