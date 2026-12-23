package handlers

import (
	"fmt"
	"strings"
	"time"
	"uuid"
)

type CreateListingRequest struct {
	Title       string   `json:"title"`
	Description string   `json:"description"`
	Price       int      `json:"price"`
	City        string   `json:"city"`
	ImageUrls   []string `json:"image_urls"`
}

type CreateListingResponse struct {
	Id        uuid.UUID `json:"id"`
	Title     string    `json:"title"`
	Status    string    `json:"status"`
	CreatedAt time.Time `json:"created_at"`
}

type ValidatorError struct {
	Field   string
	Message string
}

func (err ValidatorError) Error() string {
	return fmt.Sprintf("%s: %s", err.Field, err.Message)
}

func (re CreateListingRequest) Validator() error {
	if strings.TrimSpace(re.Title) == "" {
		return ValidatorError{
			Field:   "Title",
			Message: "Please provide field value",
		}
	} else if strings.TrimSpace(re.Description) == "" {
		return ValidatorError{
			Field:   "Description",
			Message: "Please provide field value",
		}
	} else if (re.Price) == 0 {
		return ValidatorError{
			Field:   "Price",
			Message: "Please provide field value",
		}
	} else if strings.TrimSpace(re.City) == "" {
		return ValidatorError{
			Field:   "City",
			Message: "Please provide field value",
		}
	}

	return nil
}
