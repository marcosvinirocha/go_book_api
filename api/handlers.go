package api

import (
	"log"
	"net/http"
	"os"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/golang-jwt/jwt/v5"
	"github.com/joho/godotenv"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"
)

var DB *gorm.DB

type LoginRequest struct {
	Username string `json:"username"`
	Password string `json:"password"`
}

// testa a conexao do banco de dados
func InitDB() {
	err := godotenv.Load()
	if err != nil {
		log.Fatal("Error loading .env file:", err)
	}

	dsn := os.Getenv("DB_URL")
	// Use = to assign to the global DB variable, not :=
	DB, err = gorm.Open(postgres.Open(dsn), &gorm.Config{})
	if err != nil {
		log.Fatal("Failed to connect to database:", err)
	}

	if err := DB.AutoMigrate(&Book{}); err != nil {
		log.Fatal("Failed to migrate database:", err)
	}
}

// cria a tabela no banco de dados para postgres
func CreateBook(c *gin.Context) {
	var book Book

	if err := c.ShouldBindJSON(&book); err != nil {
		ResponseJson(c, http.StatusBadRequest, "Invalid request payload", nil)
		return
	}

	if result := DB.Create(&book); result.Error != nil {
		ResponseJson(c, http.StatusInternalServerError, "Failed to create book", result.Error.Error())
		return
	}

	ResponseJson(c, http.StatusCreated, "Book created successfully", book)

}

func GetBooks(c *gin.Context) {
	var books []Book
	DB.Find(&books)
	ResponseJson(c, http.StatusOK, "Books retrieved successfully", books)
}

func GetBook(c *gin.Context) {
	var book Book
	if err := DB.First(&book, c.Param("id")).Error; err != nil {
		ResponseJson(c, http.StatusNotFound, "Book not found", nil)
		return
	}
	ResponseJson(c, http.StatusOK, "Book retrieved successfully", book)

}

func UpdateBook(c *gin.Context) {
	var book Book

	if err := DB.First(&book, c.Param("id")).Error; err != nil {
		ResponseJson(c, http.StatusNotFound, "Book not found", nil)
		return
	}

	if err := c.ShouldBindJSON(&book); err != nil {
		ResponseJson(c, http.StatusBadRequest, "invalid input", nil)
		return
	}

	DB.Save(&book)
	ResponseJson(c, http.StatusOK, "Book updated successfully", book)
}

func DeleteBook(c *gin.Context) {
	var book Book
	if result := DB.Delete(&book, c.Param("id")); result.Error != nil || result.RowsAffected == 0 {
		ResponseJson(c, http.StatusNotFound, "Book not found", nil)
		return
	}

	ResponseJson(c, http.StatusOK, "Book deleted successfully", nil)
}

func GenerateJWT(c *gin.Context) {
	var loginRequest LoginRequest
	if err := c.ShouldBindJSON(&loginRequest); err != nil {
		ResponseJson(c, http.StatusBadRequest, "Invalid request payload", nil)
		return
	}
	if loginRequest.Username != "admin" || loginRequest.Password != "password" {
		ResponseJson(c, http.StatusUnauthorized, "Invalid credentials", nil)
		return
	}
	expirationTime := time.Now().Add(15 * time.Minute)
	token := jwt.NewWithClaims(jwt.SigningMethodHS256, jwt.MapClaims{
		"exp": expirationTime.Unix(),
	})
	// Sign the token
	tokenString, err := token.SignedString(jwtSecret)
	if err != nil {
		ResponseJson(c, http.StatusInternalServerError, "Could not generate token", nil)
		return
	}
	ResponseJson(c, http.StatusOK, "Token generated successfully", gin.H{"token": tokenString})
}
