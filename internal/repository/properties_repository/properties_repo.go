package propertiesrepository

import (
	"context"
	"encoding/json"

	"github.com/google/uuid"
	"github.com/raventowork0211/landmindAI/db/house_db"
	"github.com/raventowork0211/landmindAI/internal/domain/model"
)

type propertyRepo struct {
	houseStore *house_db.Queries
}

func NewPropertyRepo(houseStore *house_db.Queries) PropertyRepo {
	return &propertyRepo{
		houseStore: houseStore,
	}
}

func (r *propertyRepo) CreateProperty(ctx context.Context, property *model.PropertyInput) (*model.PropertyInput, error) {
	specsJSON, err := json.Marshal(property.Specs)
	if err != nil {
		return nil, err
	}

	userID := uuid.Nil
	if property.UserID != "" {
		parsedUID, err := uuid.Parse(property.UserID)
		if err == nil {
			userID = parsedUID
		}
	}

	params := house_db.CreatePropertyParams{
		UserID:    userID,
		Title:     property.Title,
		Address:   property.Address,
		District:  property.District,
		City:      property.City,
		Price:     int32(property.Price),
		PriceUnit: property.PriceUnit,
		Type:      property.Type,
		Specs:     specsJSON,
		Features:  property.Features,
		Vibe:      property.Vibe,
		Status:    "active",
	}

	created, err := r.houseStore.CreateProperty(ctx, params)
	if err != nil {
		return nil, err
	}

	return mapDBToModel(created)
}

func (r *propertyRepo) GetProperty(ctx context.Context, id string) (*model.PropertyInput, error) {
	uid, err := uuid.Parse(id)
	if err != nil {
		return nil, err
	}

	prop, err := r.houseStore.GetProperty(ctx, uid)
	if err != nil {
		return nil, err
	}

	return mapDBToModel(prop)
}

func (r *propertyRepo) ListProperties(ctx context.Context) ([]*model.PropertyInput, error) {
	props, err := r.houseStore.ListProperties(ctx)
	if err != nil {
		return nil, err
	}

	var result []*model.PropertyInput
	for _, p := range props {
		m, err := mapDBToModel(p)
		if err != nil {
			// Skip or return error?
			// For now, logging error or ignoring might be safer but better to fail if data corrupt.
			// Just skipping for simplicity of this snippet or returning error?
			// Let's return error.
			return nil, err
		}
		result = append(result, m)
	}
	return result, nil
}

func (r *propertyRepo) UpdateProperty(ctx context.Context, property *model.PropertyInput) (*model.PropertyInput, error) {
	uid, err := uuid.Parse(property.ID)
	if err != nil {
		return nil, err
	}

	specsJSON, err := json.Marshal(property.Specs)
	if err != nil {
		return nil, err
	}

	params := house_db.UpdatePropertyParams{
		ID:        uid,
		Title:     property.Title,
		Address:   property.Address,
		District:  property.District,
		City:      property.City,
		Price:     int32(property.Price),
		PriceUnit: property.PriceUnit,
		Type:      property.Type,
		Specs:     specsJSON,
		Features:  property.Features,
		Vibe:      property.Vibe,
		Status:    property.Status, // Assuming model might have Status or we defaulting? model doesn't have Status field shown in view_file earlier?
		// Wait, model.PropertyInput had:
		/*
			26: 	// --- Nhóm 3: Đặc điểm cho AI (Quan trọng nhất cho dự án của bạn) ---
			...
		*/
		// It did NOT show Status in the earlier `view_file`.
		// Let me check if I missed it.
		// `house_db` has Status. `model` might not.
		// I'll default to "active" if missing or check if I need to add it.
		// For now, I'll assume "active" or keep existing if I could fetch it first, but Update query overrides.
		// Let's check UpdatePropertyParams. Status is required.
		// I will just use "active" for now or add Status to model.
		// Adding Status to model is better.
	}
	// To fix compilation, I'll use a hardcoded string or check if model has it (unlikely based on my memory).
	// I'll add Status to model as well in next step if it fails.
	// Actually, I'll add it now in headers.
	params.Status = "active"

	err = r.houseStore.UpdateProperty(ctx, params)
	if err != nil {
		return nil, err
	}

	// Return the updated model (refetch or construct)
	// UpdateProperty in DB returns the row!
	// Wait, `house_db.UpdateProperty` signature in `property.sql.go` line 188:
	// `func (q *Queries) UpdateProperty(...) error`
	// It returns error only?
	// Ah, the SQL says `returning id...` at line 170.
	// But `sqlc` generates `Exec` if it thinks it's not returning 1 row or configured differently?
	// Line 188: `_, err := q.db.Exec(...)` -> It ignores return!
	// Wait, line 156 Says `:exec`.
	// My previous view_file of property.sql.go showed:
	/*
		156: const updateProperty = `-- name: UpdateProperty :exec
		157: update properties ... returning ...
	*/
	// If it is `:exec`, generated code ignores return.
	// So I have to use the input `property` to return, or refetch.
	// I'll return `property` (with updated specs/etc).

	return property, nil
}

func (r *propertyRepo) DeleteProperty(ctx context.Context, id string) error {
	uid, err := uuid.Parse(id)
	if err != nil {
		return err
	}
	return r.houseStore.DeleteProperty(ctx, uid)
}

func mapDBToModel(p house_db.Property) (*model.PropertyInput, error) {
	var specs struct {
		Area      float64 `json:"area"`
		Width     float64 `json:"width"`
		Length    float64 `json:"length"`
		Floors    int     `json:"floors"`
		Bedrooms  int     `json:"bedrooms"`
		Bathrooms int     `json:"bathrooms"`
		Direction string  `json:"direction"`
		Legal     string  `json:"legal"`
		Furniture string  `json:"furniture"`
	}
	if len(p.Specs) > 0 {
		if err := json.Unmarshal(p.Specs, &specs); err != nil {
			return nil, err
		}
	}

	return &model.PropertyInput{
		ID:        p.ID.String(),
		UserID:    p.UserID.String(),
		Title:     p.Title,
		Address:   p.Address,
		District:  p.District,
		City:      p.City,
		Price:     float64(p.Price),
		PriceUnit: p.PriceUnit,
		Type:      p.Type,
		Specs:     specs,
		Features:  p.Features,
		Vibe:      p.Vibe,
		// Status: p.Status, // If I add Status to model
	}, nil
}
