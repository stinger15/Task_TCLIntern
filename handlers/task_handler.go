package handlers

import (
	"strings"

	"stability-test-task-api/store"

	"github.com/gofiber/fiber/v2"
)

func GetTasks(c *fiber.Ctx) error {
	// IMPROVEMENT: filter by ?done=true or ?done=false
	doneParam := c.Query("done")
	if doneParam != "" {
		if doneParam != "true" && doneParam != "false" {
			return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
				"error": "done must be true or false",
			})
		}
		return c.JSON(store.GetTasksByStatus(doneParam == "true"))
	}
	return c.JSON(store.GetAllTasks())
}

func GetTask(c *fiber.Ctx) error {
	id, err := c.ParamsInt("id")
	if err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"error": "invalid task id",
		})
	}

	task := store.GetTaskByID(id)

	// BUG FIX: was returning 200 instead of 404 when task not found
	if task == nil {
		return c.Status(fiber.StatusNotFound).JSON(fiber.Map{
			"error": "task not found",
		})
	}

	return c.JSON(task)
}

func CreateTask(c *fiber.Ctx) error {
	var body struct {
		Title string `json:"title"`
	}

	if err := c.BodyParser(&body); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"error": "invalid request body",
		})
	}

	// BUG FIX: validate title is not empty
	if strings.TrimSpace(body.Title) == "" {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"error": "title is required and cannot be empty",
		})
	}

	// BUG FIX: ID is now auto-generated in store, not taken from client
	task := store.AddTask(strings.TrimSpace(body.Title))

	// BUG FIX: was returning 200, should be 201 Created
	return c.Status(fiber.StatusCreated).JSON(task)
}

func DeleteTask(c *fiber.Ctx) error {
	id, err := c.ParamsInt("id")
	if err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"error": "invalid task id",
		})
	}

	// BUG FIX: check if task exists before deleting
	ok := store.DeleteTask(id)
	if !ok {
		return c.Status(fiber.StatusNotFound).JSON(fiber.Map{
			"error": "task not found",
		})
	}

	// BUG FIX: return 204 No Content instead of 200 with body
	return c.SendStatus(fiber.StatusNoContent)
}

// IMPROVEMENT: PUT /tasks/:id — update task title and/or done status
func UpdateTask(c *fiber.Ctx) error {
	id, err := c.ParamsInt("id")
	if err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"error": "invalid task id",
		})
	}

	var body struct {
		Title *string `json:"title"`
		Done  *bool   `json:"done"`
	}

	if err := c.BodyParser(&body); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"error": "invalid request body",
		})
	}

	// at least one field must be provided
	if body.Title == nil && body.Done == nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"error": "provide at least one field to update: title or done",
		})
	}

	// title must not be empty if provided
	if body.Title != nil && strings.TrimSpace(*body.Title) == "" {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"error": "title cannot be empty",
		})
	}

	if body.Title != nil {
		trimmed := strings.TrimSpace(*body.Title)
		body.Title = &trimmed
	}

	task := store.UpdateTask(id, body.Title, body.Done)
	if task == nil {
		return c.Status(fiber.StatusNotFound).JSON(fiber.Map{
			"error": "task not found",
		})
	}

	return c.JSON(task)
}
