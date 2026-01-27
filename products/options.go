package products

import (
	"context"
	"time"

	"encore.dev/beta/auth"
	"encore.dev/beta/errs"
	"encore.dev/storage/sqldb"
	"github.com/google/uuid"
)

type CreateOptionValueParams struct {
	Value    string   `json:"value"`
	ImageIDs []string `json:"image_ids"`
}

type CreateOptionParams struct {
	ProductID string                    `json:"product_id"`
	Name      string                    `json:"name"`
	Position  int                       `json:"position"`
	Values    []CreateOptionValueParams `json:"values"`
}

type CreateOptionResponse struct {
	Option *ProductOption `json:"option"`
}

// CreateOption creates a new option for a product (e.g., Size, Color).
//
//encore:api auth method=POST path=/products/:productID/options
func (s *Service) CreateOption(ctx context.Context, productID string, params *CreateOptionParams) (*CreateOptionResponse, error) {
	if _, ok := auth.UserID(); !ok {
		return nil, &errs.Error{Code: errs.Unauthenticated, Message: "user not authenticated"}
	}

	_, err := s.getProductByID(ctx, productID)
	if err != nil {
		return nil, err
	}

	optionID, err := uuid.NewV7()
	if err != nil {
		return nil, errs.WrapCode(err, errs.Internal, "failed to generate option id")
	}

	tx, err := s.db.Begin(ctx)
	if err != nil {
		return nil, errs.WrapCode(err, errs.Internal, "failed to begin transaction")
	}
	defer tx.Rollback()

	now := time.Now()
	option := &ProductOption{
		ID:        optionID.String(),
		ProductID: productID,
		Name:      params.Name,
		Position:  params.Position,
		CreatedAt: now,
	}

	_, err = tx.Exec(ctx, `
		INSERT INTO product_options (id, product_id, name, position, created_at)
		VALUES ($1, $2, $3, $4, $5)
	`, option.ID, option.ProductID, option.Name, option.Position, option.CreatedAt)

	if err != nil {
		return nil, errs.WrapCode(err, errs.Internal, "failed to insert option")
	}

	for i, vParam := range params.Values {
		valueID, err := uuid.NewV7()
		if err != nil {
			return nil, errs.WrapCode(err, errs.Internal, "failed to generate option value id")
		}

		optionValue := ProductOptionValue{
			ID:       valueID.String(),
			OptionID: option.ID,
			Value:    vParam.Value,
			Position: i,
		}

		_, err = tx.Exec(ctx, `
			INSERT INTO product_option_values (id, option_id, value, position, created_at)
			VALUES ($1, $2, $3, $4, $5)
		`, optionValue.ID, optionValue.OptionID, optionValue.Value, optionValue.Position, now)

		if err != nil {
			return nil, errs.WrapCode(err, errs.Internal, "failed to insert option value")
		}

		for j, mediaID := range vParam.ImageIDs {
			_, err = tx.Exec(ctx, `
				INSERT INTO option_value_media (option_value_id, media_id, position)
				VALUES ($1, $2, $3)
			`, optionValue.ID, mediaID, j)
			if err != nil {
				return nil, errs.WrapCode(err, errs.Internal, "failed to insert option value media")
			}
		}
		optionValue.ImageIDs = vParam.ImageIDs

		option.Values = append(option.Values, optionValue)
	}

	if err := tx.Commit(); err != nil {
		return nil, errs.WrapCode(err, errs.Internal, "failed to commit transaction")
	}

	return &CreateOptionResponse{Option: option}, nil
}

type UpdateOptionParams struct {
	Name     *string                   `json:"name"`
	Position *int                      `json:"position"`
	Values   []CreateOptionValueParams `json:"values"`
}

// UpdateOption updates an existing product option.
//
//encore:api auth method=PUT path=/options/:optionID
func (s *Service) UpdateOption(ctx context.Context, optionID string, params *UpdateOptionParams) (*ProductOption, error) {
	if _, ok := auth.UserID(); !ok {
		return nil, &errs.Error{Code: errs.Unauthenticated, Message: "user not authenticated"}
	}

	var option ProductOption
	err := s.db.QueryRow(ctx, `
		SELECT id, product_id, name, position, created_at
		FROM product_options WHERE id = $1
	`, optionID).Scan(&option.ID, &option.ProductID, &option.Name, &option.Position, &option.CreatedAt)

	if err == sqldb.ErrNoRows {
		return nil, &errs.Error{Code: errs.NotFound, Message: "option not found"}
	} else if err != nil {
		return nil, errs.WrapCode(err, errs.Internal, "failed to query option")
	}

	tx, err := s.db.Begin(ctx)
	if err != nil {
		return nil, errs.WrapCode(err, errs.Internal, "failed to begin transaction")
	}
	defer tx.Rollback()

	if params.Name != nil {
		option.Name = *params.Name
	}
	if params.Position != nil {
		option.Position = *params.Position
	}

	_, err = tx.Exec(ctx, `
		UPDATE product_options SET name = $2, position = $3 WHERE id = $1
	`, option.ID, option.Name, option.Position)

	if err != nil {
		return nil, errs.WrapCode(err, errs.Internal, "failed to update option")
	}

	if params.Values != nil {
		// Get existing values
		rows, err := tx.Query(ctx, `SELECT id, value FROM product_option_values WHERE option_id = $1`, option.ID)
		if err != nil {
			return nil, errs.WrapCode(err, errs.Internal, "failed to query existing option values")
		}
		defer rows.Close()

		existingValues := make(map[string]string) // value -> id
		for rows.Next() {
			var id, val string
			if err := rows.Scan(&id, &val); err != nil {
				return nil, errs.WrapCode(err, errs.Internal, "failed to scan option value")
			}
			existingValues[val] = id
		}

		// Keep track of which IDs we are keeping
		keepIDs := make(map[string]bool)
		var newOptionValues []ProductOptionValue

		for i, vParam := range params.Values {
			var valueID string
			if id, ok := existingValues[vParam.Value]; ok {
				// Value exists, reuse ID and update position/images
				valueID = id
				_, err = tx.Exec(ctx, `
					UPDATE product_option_values 
					SET position = $2 
					WHERE id = $1
				`, valueID, i)
			} else {
				// Value is new, create new ID
				idObj, err := uuid.NewV7()
				if err != nil {
					return nil, errs.WrapCode(err, errs.Internal, "failed to generate option value id")
				}
				valueID = idObj.String()
				_, err = tx.Exec(ctx, `
					INSERT INTO product_option_values (id, option_id, value, position, created_at)
					VALUES ($1, $2, $3, $4, NOW())
				`, valueID, option.ID, vParam.Value, i)
			}

			if err != nil {
				return nil, errs.WrapCode(err, errs.Internal, "failed to update/insert option value")
			}

			keepIDs[valueID] = true

			// Update media links
			_, err = tx.Exec(ctx, `DELETE FROM option_value_media WHERE option_value_id = $1`, valueID)
			if err != nil {
				return nil, errs.WrapCode(err, errs.Internal, "failed to clear option value media")
			}

			for j, mediaID := range vParam.ImageIDs {
				_, err = tx.Exec(ctx, `
					INSERT INTO option_value_media (option_value_id, media_id, position)
					VALUES ($1, $2, $3)
				`, valueID, mediaID, j)
				if err != nil {
					return nil, errs.WrapCode(err, errs.Internal, "failed to insert option value media")
				}
			}

			newOptionValues = append(newOptionValues, ProductOptionValue{
				ID:       valueID,
				OptionID: option.ID,
				Value:    vParam.Value,
				Position: i,
				ImageIDs: vParam.ImageIDs,
			})
		}

		// Delete values that were not in the update request
		for _, id := range existingValues {
			if !keepIDs[id] {
				_, err = tx.Exec(ctx, `DELETE FROM product_option_values WHERE id = $1`, id)
				if err != nil {
					// This might fail if variants are still using this value
					return nil, errs.WrapCode(err, errs.FailedPrecondition, "cannot delete option value because it is used by variants")
				}
			}
		}

		option.Values = newOptionValues
	}

	if err := tx.Commit(); err != nil {
		return nil, errs.WrapCode(err, errs.Internal, "failed to commit transaction")
	}

	return &option, nil
}

// DeleteOption deletes an option and its values.
//
//encore:api auth method=DELETE path=/options/:optionID
func (s *Service) DeleteOption(ctx context.Context, optionID string) error {
	if _, ok := auth.UserID(); !ok {
		return &errs.Error{Code: errs.Unauthenticated, Message: "user not authenticated"}
	}

	result, err := s.db.Exec(ctx, `DELETE FROM product_options WHERE id = $1`, optionID)
	if err != nil {
		return errs.WrapCode(err, errs.Internal, "failed to delete option")
	}

	if result.RowsAffected() == 0 {
		return &errs.Error{Code: errs.NotFound, Message: "option not found"}
	}

	return nil
}

func (s *Service) getProductOptions(ctx context.Context, productID string) ([]ProductOption, error) {
	rows, err := s.db.Query(ctx, `
		SELECT id, product_id, name, position, created_at
		FROM product_options
		WHERE product_id = $1
		ORDER BY position
	`, productID)
	if err != nil {
		return nil, errs.WrapCode(err, errs.Internal, "failed to query options")
	}
	defer rows.Close()

	var options []ProductOption
	for rows.Next() {
		var o ProductOption
		err := rows.Scan(&o.ID, &o.ProductID, &o.Name, &o.Position, &o.CreatedAt)
		if err != nil {
			return nil, errs.WrapCode(err, errs.Internal, "failed to scan option")
		}

		o.Values, err = s.getOptionValues(ctx, o.ID)
		if err != nil {
			return nil, err
		}

		options = append(options, o)
	}

	return options, nil
}

func (s *Service) getOptionValues(ctx context.Context, optionID string) ([]ProductOptionValue, error) {
	rows, err := s.db.Query(ctx, `
		SELECT id, option_id, value, position
		FROM product_option_values
		WHERE option_id = $1
		ORDER BY position
	`, optionID)
	if err != nil {
		return nil, errs.WrapCode(err, errs.Internal, "failed to query option values")
	}
	defer rows.Close()

	var values []ProductOptionValue
	for rows.Next() {
		var v ProductOptionValue
		err := rows.Scan(&v.ID, &v.OptionID, &v.Value, &v.Position)
		if err != nil {
			return nil, errs.WrapCode(err, errs.Internal, "failed to scan option value")
		}

		v.ImageIDs, err = s.getOptionValueImageIDs(ctx, v.ID)
		if err != nil {
			return nil, err
		}

		values = append(values, v)
	}

	return values, nil
}
