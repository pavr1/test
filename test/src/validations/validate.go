package validations

import "test/src/models"

func IsValidRequest(event models.Event) (bool, string) {
	if event.Title == "" {
		return false, "Title is required"
	}

	if len(event.Title) <= 100 {
		return false, "Title must be more than 100 characters"
	}

	if event.StartTime >= event.EndTime {
		return false, "StartTime must be before EndTime"
	}

	return true, ""
}
