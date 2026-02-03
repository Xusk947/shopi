package themes

import (
	"context"
	"encoding/json"
	"fmt"
	"time"

	"encore.app/themes/models"
	"encore.dev/beta/auth"
	"encore.dev/beta/errs"
	"github.com/google/uuid"
)

// AddBlockParams defines parameters for adding a block to a page component.
type AddBlockParams struct {
	BlockType string           `json:"block_type"`
	Settings  *json.RawMessage `json:"settings,omitempty"`
	SortOrder int              `json:"sort_order"`
}

// UpdateBlockParams defines parameters for updating a block.
type UpdateBlockParams struct {
	BlockType *string          `json:"block_type,omitempty"`
	Settings  *json.RawMessage `json:"settings,omitempty"`
	SortOrder *int             `json:"sort_order,omitempty"`
	IsActive  *bool            `json:"is_active,omitempty"`
}

// ListBlocksResponse contains a list of blocks.
type ListBlocksResponse struct {
	Blocks []*models.ComponentBlock `json:"blocks"`
}

// AddBlockToComponent adds a new block to a page component.
//
//encore:api auth method=POST path=/page-components/:pageComponentID/blocks
func (s *Service) AddBlockToComponent(ctx context.Context, pageComponentID string, params *AddBlockParams) (*models.ComponentBlock, error) {
	_, ok := auth.UserID()
	if !ok {
		return nil, &errs.Error{Code: errs.Unauthenticated, Message: "user not authenticated"}
	}

	blockID := uuid.New().String()
	now := time.Now()

	settings := json.RawMessage("{}")
	if params.Settings != nil {
		settings = *params.Settings
	}

	block := &models.ComponentBlock{
		ID:              blockID,
		PageComponentID: pageComponentID,
		BlockType:       params.BlockType,
		Settings:        settings,
		SortOrder:       params.SortOrder,
		IsActive:        true,
		CreatedAt:       now,
		UpdatedAt:       now,
	}

	_, err := s.db.Exec(ctx, `
		INSERT INTO component_blocks (id, page_component_id, block_type, settings, sort_order, is_active, created_at, updated_at)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8)
	`, block.ID, block.PageComponentID, block.BlockType, block.Settings, block.SortOrder, block.IsActive, block.CreatedAt, block.UpdatedAt)

	if err != nil {
		return nil, errs.WrapCode(err, errs.Internal, "failed to add block")
	}

	return block, nil
}

// GetBlock retrieves a specific block by ID.
//
//encore:api public method=GET path=/blocks/:blockID
func (s *Service) GetBlock(ctx context.Context, blockID string) (*models.ComponentBlock, error) {
	var block models.ComponentBlock
	err := s.db.QueryRow(ctx, `
		SELECT id, page_component_id, block_type, settings, sort_order, is_active, created_at, updated_at
		FROM component_blocks
		WHERE id = $1
	`, blockID).Scan(
		&block.ID, &block.PageComponentID, &block.BlockType, &block.Settings,
		&block.SortOrder, &block.IsActive, &block.CreatedAt, &block.UpdatedAt,
	)
	if err != nil {
		return nil, errs.WrapCode(err, errs.NotFound, "block not found")
	}
	return &block, nil
}

// ListBlocks returns all blocks for a page component.
//
//encore:api public method=GET path=/page-components/:pageComponentID/blocks
func (s *Service) ListBlocks(ctx context.Context, pageComponentID string) (*ListBlocksResponse, error) {
	rows, err := s.db.Query(ctx, `
		SELECT id, page_component_id, block_type, settings, sort_order, is_active, created_at, updated_at
		FROM component_blocks
		WHERE page_component_id = $1 AND is_active = true
		ORDER BY sort_order ASC
	`, pageComponentID)
	if err != nil {
		return nil, errs.WrapCode(err, errs.Internal, "failed to list blocks")
	}
	defer rows.Close()

	blocks := []*models.ComponentBlock{}
	for rows.Next() {
		var block models.ComponentBlock
		if err := rows.Scan(
			&block.ID, &block.PageComponentID, &block.BlockType, &block.Settings,
			&block.SortOrder, &block.IsActive, &block.CreatedAt, &block.UpdatedAt,
		); err != nil {
			return nil, errs.WrapCode(err, errs.Internal, "failed to scan block")
		}
		blocks = append(blocks, &block)
	}

	return &ListBlocksResponse{Blocks: blocks}, nil
}

// UpdateBlock updates an existing block.
//
//encore:api auth method=PATCH path=/blocks/:blockID
func (s *Service) UpdateBlock(ctx context.Context, blockID string, params *UpdateBlockParams) (*models.ComponentBlock, error) {
	_, ok := auth.UserID()
	if !ok {
		return nil, &errs.Error{Code: errs.Unauthenticated, Message: "user not authenticated"}
	}

	query := `UPDATE component_blocks SET updated_at = NOW()`
	args := []interface{}{}
	argCount := 0

	if params.BlockType != nil {
		argCount++
		query += fmt.Sprintf(", block_type = $%d", argCount)
		args = append(args, *params.BlockType)
	}
	if params.Settings != nil && len(*params.Settings) > 0 {
		argCount++
		query += fmt.Sprintf(", settings = $%d", argCount)
		args = append(args, *params.Settings)
	}
	if params.SortOrder != nil {
		argCount++
		query += fmt.Sprintf(", sort_order = $%d", argCount)
		args = append(args, *params.SortOrder)
	}
	if params.IsActive != nil {
		argCount++
		query += fmt.Sprintf(", is_active = $%d", argCount)
		args = append(args, *params.IsActive)
	}

	query += fmt.Sprintf(" WHERE id = $%d", argCount+1)
	args = append(args, blockID)

	query += ` RETURNING id, page_component_id, block_type, settings, sort_order, is_active, created_at, updated_at`

	var block models.ComponentBlock
	err := s.db.QueryRow(ctx, query, args...).Scan(
		&block.ID, &block.PageComponentID, &block.BlockType, &block.Settings,
		&block.SortOrder, &block.IsActive, &block.CreatedAt, &block.UpdatedAt,
	)
	if err != nil {
		return nil, errs.WrapCode(err, errs.Internal, "failed to update block")
	}

	return &block, nil
}

// DeleteBlock removes a block from a page component.
//
//encore:api auth method=DELETE path=/blocks/:blockID
func (s *Service) DeleteBlock(ctx context.Context, blockID string) error {
	_, ok := auth.UserID()
	if !ok {
		return &errs.Error{Code: errs.Unauthenticated, Message: "user not authenticated"}
	}

	result, err := s.db.Exec(ctx, `DELETE FROM component_blocks WHERE id = $1`, blockID)
	if err != nil {
		return errs.WrapCode(err, errs.Internal, "failed to delete block")
	}

	rowsAffected := result.RowsAffected()
	if rowsAffected == 0 {
		return &errs.Error{Code: errs.NotFound, Message: "block not found"}
	}

	return nil
}
