package venuemodels

import (
	"encoding/json"
	"fmt"
	"net/url"
	"strings"
	"time"

	v "github.com/go-ozzo/ozzo-validation/v4"
	"github.com/google/uuid"
)

type VenueDTO struct {
	ID          uuid.UUID       `json:"id"`
	OrgID       uuid.UUID       `json:"org_id"`
	Name        string          `json:"name"`
	Description *string         `json:"description,omitempty"`
	Meta        json.RawMessage `json:"meta,omitempty"`
	IsHidden    bool            `json:"is_hidden"`
	CreatedAt   time.Time       `json:"created_at"`
	UpdatedAt   time.Time       `json:"updated_at"`
}

type ListVenuesResponse struct {
	Venues []VenueDTO `json:"venues"`
}

// ParseVenueID validates a path :id UUID.
func ParseVenueID(raw string) (uuid.UUID, error) {
	id, err := uuid.Parse(strings.TrimSpace(raw))
	if err != nil {
		return uuid.Nil, fmt.Errorf("invalid venue id")
	}
	return id, nil
}

type ListVenuesQuery struct {
	OrgID         *uuid.UUID
	IncludeHidden bool
}

func ParseListVenuesQuery(q url.Values) (ListVenuesQuery, error) {
	out := ListVenuesQuery{
		IncludeHidden: q.Get("include_hidden") == "true",
	}
	raw := strings.TrimSpace(q.Get("org_id"))
	if raw == "" {
		return out, nil
	}
	id, err := uuid.Parse(raw)
	if err != nil {
		return out, fmt.Errorf("invalid org_id")
	}
	out.OrgID = &id
	return out, nil
}

type CreateVenueRequest struct {
	OrgID       uuid.UUID       `json:"org_id"`
	Name        string          `json:"name"`
	Description *string         `json:"description"`
	Meta        json.RawMessage `json:"meta"`
	IsHidden    *bool           `json:"is_hidden"`
}

func (r *CreateVenueRequest) Validate() error {
	return v.ValidateStruct(
		r,
		v.Field(&r.OrgID, v.Required.Error("org_id is required")),
		v.Field(&r.Name, v.Required.Error("name is required"), v.Length(1, 200)),
	)
}

type UpdateVenueRequest struct {
	Name        *string          `json:"name"`
	Description *string          `json:"description"`
	Meta        *json.RawMessage `json:"meta"`
	IsHidden    *bool            `json:"is_hidden"`
}

func (r *UpdateVenueRequest) Validate() error {
	if r.Name == nil && r.Description == nil && r.Meta == nil && r.IsHidden == nil {
		return fmt.Errorf("at least one field is required")
	}
	if r.Name != nil {
		if err := v.Validate(r.Name, v.Required.Error("name is required"), v.Length(1, 200)); err != nil {
			return err
		}
	}
	return nil
}

// FoodMenuMeta is the only validated meta shape (org slug = food).
type FoodMenuMeta struct {
	Menu []FoodMenuDay `json:"menu"`
}

type FoodMenuDay struct {
	Date  string         `json:"date"`
	Meals []FoodMenuMeal `json:"meals"`
}

type FoodMenuMeal struct {
	Meal  string         `json:"meal"`
	Items []FoodMenuItem `json:"items"`
}

type FoodMenuItem struct {
	Name        string  `json:"name"`
	Description *string `json:"description,omitempty"`
	Stall       *string `json:"stall,omitempty"`
}

var allowedMeals = map[string]struct{}{
	"BREAKFAST": {},
	"LUNCH":     {},
	"DINNER":    {},
	"SNACKS":    {},
}

func ValidateFoodMeta(raw json.RawMessage) error {
	if len(raw) == 0 || string(raw) == "null" {
		return nil
	}
	var meta FoodMenuMeta
	if err := json.Unmarshal(raw, &meta); err != nil {
		return fmt.Errorf("food meta must be valid JSON: %w", err)
	}
	for i, day := range meta.Menu {
		if strings.TrimSpace(day.Date) == "" {
			return fmt.Errorf("menu[%d].date is required", i)
		}
		if _, err := time.Parse("2006-01-02", day.Date); err != nil {
			return fmt.Errorf("menu[%d].date must be YYYY-MM-DD", i)
		}
		for j, meal := range day.Meals {
			if _, ok := allowedMeals[meal.Meal]; !ok {
				return fmt.Errorf("menu[%d].meals[%d].meal must be BREAKFAST|LUNCH|DINNER|SNACKS", i, j)
			}
			for k, item := range meal.Items {
				if strings.TrimSpace(item.Name) == "" {
					return fmt.Errorf("menu[%d].meals[%d].items[%d].name is required", i, j, k)
				}
			}
		}
	}
	return nil
}
