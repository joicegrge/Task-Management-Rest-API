package main

import (
	"task-management-api/internal/middleware"
	"task-management-api/internal/task"

	"github.com/gin-gonic/gin"
)

func main() {
	// gin.Default creates a router with Gin's built-in Logger and Recovery middleware.
	router := gin.Default()

	// Middleware runs for requests before their matched route handlers.
	// Use registers the custom logger for every route added to this router.
	// Register it before the routes so it is included in each route's request chain.
	router.Use(middleware.RequestLogger())

	// Group version 1 API routes under the shared /api/v1 URL prefix.
	apiV1 := router.Group("/api/v1")
	// Register the GET route that returns every task.
	apiV1.GET("/tasks", task.GetTasks)
	// Register the GET route that returns one task selected by its ID.
	apiV1.GET("/tasks/:id", task.GetTaskByID)
	// Register the POST route that creates a task from the request body.
	apiV1.POST("/tasks", task.CreateTask)
	// Register the PUT route that updates an existing task selected by its ID.
	apiV1.PUT("/tasks/:id", task.UpdateTask)
	// Register the DELETE route that removes an existing task selected by its ID.
	apiV1.DELETE("/tasks/:id", task.DeleteTask)

	// Start the server and listen for HTTP requests on port 8080.
	if err := router.Run(":8080"); err != nil {
		panic(err)
	}
}
