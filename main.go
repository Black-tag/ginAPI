package main

import (
	"github.com/gin-gonic/gin"
	
	"net/http"
)

type Books struct {
	ID string `json:"id"`
	Title string `json:"title"`
	Author string `json:"author"`
}

var books = []Books{
	{ID: "1",Title: "i dont know", Author: "Anand"},
	{ID: "2", Title: "i do know", Author: "Unni"},
	{ID: "3", Title: "may be i dont know", Author: "Anand Unni"},
}



func main() {
	r := gin.New()

	r.GET("/books", listBooksHandler)
	r.POST("/update",CreateBookHandler)
	r.DELETE("/books/:id", DeleteBooksHandler)
	
	r.Run()
}


func listBooksHandler(c *gin.Context) {
	c.JSON(http.StatusOK, books)
}



func CreateBookHandler(c *gin.Context) {
	var book Books

		if err := c.ShouldBindJSON(&book); err != nil {
				c.JSON(http.StatusBadRequest, gin.H{
					"error": err.Error(),
				})
				return
		}
		books = append(books, book)
		c.JSON(http.StatusCreated, book)
}

func DeleteBooksHandler(c *gin.Context) {
	id := c.Param("id")

		for i, a := range books {
			if a.ID == id {
				books = append(books[:i], books[i+1:]...)
				break
			}
		}
		c.Status(http.StatusNoContent)
}