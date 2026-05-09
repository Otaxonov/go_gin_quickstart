package main

import (
	"fmt"
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"
)

type Student struct {
	ID        int    `json:"id"`
	FirstName string `json:"first_name"`
	LastName  string `json:"last_name"`
	Group     string `json:"group"`
}

var students = []Student{
	{ID: 1, FirstName: "Ali", LastName: "Karimov", Group: "Golang-101"},
	{ID: 2, FirstName: "John", LastName: "Smith", Group: "Backend-A"},
	{ID: 3, FirstName: "Sara", LastName: "Lee", Group: "Frontend-B"},
}

var nextID = 4

func main() {
	router := gin.Default()

	router.GET("/students", func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{
			"students": students,
		})
	})

	router.GET("/students/:id", func(c *gin.Context) {

		// Convert string to int
		// id, _ := strconv.Atoi(c.Param("id"))
		// if student.ID == id

		id := c.Param("id")

		for _, student := range students {
			if fmt.Sprint(student.ID) == id {
				c.JSON(http.StatusOK, gin.H{
					"student": student,
				})
				return
			}
		}

		c.JSON(http.StatusNotFound, gin.H{
			"message": "student not found",
		})
	})

	router.POST("students/create", func(c *gin.Context) {
		var newStudent Student

		if err := c.ShouldBindJSON(&newStudent); err != nil {
			c.JSON(http.StatusBadRequest, gin.H{
				"message": err.Error(),
			})
			return
		}

		newStudent.ID = nextID

		nextID++

		students = append(students, newStudent)

		c.JSON(http.StatusCreated, gin.H{
			"message": "student created",
			"student": newStudent,
		})

	})

	router.PUT("students/:id", func(c *gin.Context) {
		idParam := c.Param("id")
		id, err := strconv.Atoi(idParam)
		if err != nil {
			c.JSON(http.StatusBadRequest, gin.H{
				"message": err.Error(),
			})
			return
		}

		var updateStudent Student
		if err := c.ShouldBindJSON(&updateStudent); err != nil {
			c.JSON(http.StatusBadRequest, gin.H{
				"message": err.Error(),
			})
			return
		}

		found := false
		for i := range students {
			if students[i].ID == id {
				students[i].FirstName = updateStudent.FirstName
				students[i].LastName = updateStudent.LastName
				students[i].Group = updateStudent.Group

				found = true

				c.JSON(http.StatusOK, gin.H{
					"message": "student updated",
				})
				break
			}
		}

		if !found {
			c.JSON(http.StatusNotFound, gin.H{
				"message": "student not found",
			})
		}

	})

	router.GET("/ping", func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{
			"message": "pong",
		})
	})

	router.GET("/user/:name", func(c *gin.Context) {
		name := c.Param("name")

		c.JSON(http.StatusOK, gin.H{
			"name": name,
		})
	})

	router.GET("/welcome", func(c *gin.Context) {
		firstname := c.DefaultQuery("firstname", "Guest")
		lastname := c.Query("lastname")

		welcome := fmt.Sprintf("Hello %s %s", firstname, lastname)

		c.JSON(http.StatusOK, gin.H{
			"message": welcome,
		})
	})

	router.POST("user/create/", func(c *gin.Context) {
		name := c.PostForm("name")

		c.JSON(http.StatusOK, gin.H{
			"name": name,
		})
	})

	err := router.Run()
	if err != nil {
		return
	}
}
