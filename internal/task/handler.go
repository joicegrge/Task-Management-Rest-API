package task

import (
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"
)

// createTaskRequest contains only the fields clients may send when creating a task.
type createTaskRequest struct {
	// The json tag maps the JSON key to this field; binding tags require a title
	// and require its length to be at least three characters.
	Title       string `json:"title" binding:"required,min=3"`
	Description string `json:"description"`
	Completed   bool   `json:"completed"`
}

// GetTasks returns all tasks from the in-memory slice as a JSON array.
func GetTasks(c *gin.Context) {
	c.JSON(http.StatusOK, Tasks)
}

// GetTaskByID finds one task by the ID provided in the URL and returns it as JSON.
func GetTaskByID(c *gin.Context) {
	// c.Param reads the value captured by the :id part of the registered route.
	idString := c.Param("id")

	// strconv.Atoi converts the URL value from text to an integer for ID comparison.
	id, err := strconv.Atoi(idString)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid task ID"})
		// Return so this request does not continue after its error response is sent.
		return
	}

	// Search the in-memory slice one task at a time until the requested ID matches.
	for _, currentTask := range Tasks {
		if currentTask.ID == id {
			c.JSON(http.StatusOK, currentTask)
			return
		}
	}

	c.JSON(http.StatusNotFound, gin.H{"error": "Task not found"})
	// Return after sending the not-found response to finish handling this request.
	return
}

// CreateTask validates the JSON request, assigns an ID, stores the task, and returns it.
func CreateTask(c *gin.Context) {
	var request createTaskRequest

	// ShouldBindJSON decodes the request body and checks its binding validation tags.
	if err := c.ShouldBindJSON(&request); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		// Stop here so invalid input cannot be stored as a task.
		return
	}

	// Use a separate increasing counter instead of the slice length, so IDs stay unique
	// even if a task is removed from the slice in a later stage.
	newTask := Task{
		ID:          nextTaskID,
		Title:       request.Title,
		Description: request.Description,
		Completed:   request.Completed,
	}
	nextTaskID++

	// Append the new task to the existing in-memory collection.
	Tasks = append(Tasks, newTask)

	// 201 Created tells the client that its new task was successfully created.
	c.JSON(http.StatusCreated, newTask)
}

// UpdateTask validates new task details and replaces the editable fields of an existing task.
func UpdateTask(c *gin.Context) {
	// c.Param reads the ID captured from the :id part of this request's URL.
	idString := c.Param("id")

	// strconv.Atoi converts the URL text into an integer that can be compared with task IDs.
	id, err := strconv.Atoi(idString)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid task ID"})
		// Return so the handler does not continue after sending an error response.
		return
	}

	// Search by index so the matching element in the slice can be updated in place.
	for i := range Tasks {
		if Tasks[i].ID == id {
			var request createTaskRequest

			// Validate the JSON and title rules before changing the stored task.
			if err := c.ShouldBindJSON(&request); err != nil {
				c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
				// Return so invalid input cannot change the stored task.
				return
			}

			// Update only editable fields; leaving ID untouched preserves the original ID.
			Tasks[i].Title = request.Title
			Tasks[i].Description = request.Description
			Tasks[i].Completed = request.Completed

			// HTTP 200 OK indicates that the existing task was successfully updated.
			c.JSON(http.StatusOK, Tasks[i])
			return
		}
	}

	c.JSON(http.StatusNotFound, gin.H{"error": "Task not found"})
	// Return after the not-found response so this request is finished.
	return
}

// DeleteTask removes the task identified in the URL from the in-memory slice.
func DeleteTask(c *gin.Context) {
	// c.Param reads the value captured by :id in the registered route.
	idString := c.Param("id")

	// strconv.Atoi converts the URL value from text into an integer task ID.
	id, err := strconv.Atoi(idString)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid task ID"})
		// Return so no search or deletion happens after the error response.
		return
	}

	// Search the slice for the task ID and keep its index so that element can be removed.
	for i, currentTask := range Tasks {
		if currentTask.ID == id {
			// Tasks[:i] contains elements before the task, and Tasks[i+1:] contains
			// elements after it. Appending the latter to the former skips the task at i.
			Tasks = append(Tasks[:i], Tasks[i+1:]...)

			// A 204 No Content response confirms deletion and must not include a body.
			c.Status(http.StatusNoContent)
			return
		}
	}

	c.JSON(http.StatusNotFound, gin.H{"error": "Task not found"})
	// Return after the error response so the handler is finished.
	return
}
