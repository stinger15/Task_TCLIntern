package store

import "stability-test-task-api/models"

var Tasks = []models.Task{
	{ID: 1, Title: "Learn Go", Done: false},
	{ID: 2, Title: "Build API", Done: false},
}

// nextID tracks the next available ID
var nextID = 3

func GetAllTasks() []models.Task {
	return Tasks
}

// BUG FIX: return copy by index, not pointer to loop variable
func GetTaskByID(id int) *models.Task {
	for i := range Tasks {
		if Tasks[i].ID == id {
			return &Tasks[i]
		}
	}
	return nil
}

// BUG FIX: auto-generate ID instead of relying on client
func AddTask(title string) models.Task {
	task := models.Task{
		ID:    nextID,
		Title: title,
		Done:  false,
	}
	nextID++
	Tasks = append(Tasks, task)
	return task
}

func DeleteTask(id int) bool {
	for i, t := range Tasks {
		if t.ID == id {
			Tasks = append(Tasks[:i], Tasks[i+1:]...)
			return true
		}
	}
	return false
}

// IMPROVEMENT: update task title and/or done status
func UpdateTask(id int, title *string, done *bool) *models.Task {
	for i := range Tasks {
		if Tasks[i].ID == id {
			if title != nil {
				Tasks[i].Title = *title
			}
			if done != nil {
				Tasks[i].Done = *done
			}
			return &Tasks[i]
		}
	}
	return nil
}

// IMPROVEMENT: filter tasks by done status
func GetTasksByStatus(done bool) []models.Task {
	result := []models.Task{}
	for _, t := range Tasks {
		if t.Done == done {
			result = append(result, t)
		}
	}
	return result
}
