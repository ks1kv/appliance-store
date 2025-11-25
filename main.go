package main

import (
	"appliance-store/handlers"
	"database/sql"
	"fmt"
	"log"

	"github.com/gin-gonic/gin"
	_ "github.com/lib/pq"
)

const (
	host     = "localhost"
	port     = 5432
	user     = "myuser"
	password = "mypassword"
	dbname   = "appliance_store"
)

func main() {
	// Подключение к базе данных
	psqlInfo := fmt.Sprintf("host=%s port=%d user=%s password=%s dbname=%s sslmode=disable client_encoding=UTF8",
		host, port, user, password, dbname)

	db, err := sql.Open("postgres", psqlInfo)
	if err != nil {
		log.Fatal("Ошибка подключения к БД:", err)
	}
	defer db.Close()

	err = db.Ping()
	if err != nil {
		log.Fatal("Не удалось установить соединение с БД:", err)
	}

	fmt.Println("✅ Успешное подключение к PostgreSQL!")

	// Настройка Gin
	router := gin.Default()
	router.LoadHTMLGlob("templates/*")

	// Инициализация обработчиков
	h := handlers.NewHandler(db)

	// Маршруты
	router.GET("/", h.IndexHandler)
	router.GET("/api/products", h.GetProductsHandler)
	router.GET("/api/search", h.SearchProductsHandler)
	router.GET("/api/manufacturers", h.GetManufacturersHandler)
	router.GET("/api/product-names", h.GetProductNamesHandler)

	// Запуск сервера
	fmt.Println("🚀 Сервер запущен на http://localhost:8080")
	if err := router.Run(":8080"); err != nil {
		log.Fatal("Ошибка запуска сервера:", err)
	}
}
