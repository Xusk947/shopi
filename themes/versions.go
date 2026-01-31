package themes

import (
	"context"
	"encoding/json"
	"time"

	"encore.app/themes/models"
	"encore.dev/beta/auth"
	"encore.dev/beta/errs"
	"encore.dev/storage/sqldb"
	"github.com/google/uuid"
)

type CreateVersionParams struct {
	Version   string  `json:"version"`
	CreatedBy *string `json:"created_by,omitempty"`
}

//encore:api auth method=POST path=/themes/:themeID/versions
func (s *Service) CreateThemeVersion(ctx context.Context, themeID string, params *CreateVersionParams) (*models.ThemeVersion, error) {
	userID, ok := auth.UserID()
	if !ok {
		return nil, &errs.Error{Code: errs.Unauthenticated, Message: "user not authenticated"}
	}

	theme, err := s.GetTheme(ctx, themeID)
	if err != nil {
		return nil, err
	}

	globals, err := s.GetThemeGlobals(ctx, themeID)
	if err != nil {
		return nil, err
	}

	componentsResp, err := s.ListComponents(ctx, themeID)
	if err != nil {
		return nil, err
	}

	snapshot := models.ThemeSnapshot{
		Theme:      *theme,
		Globals:    *globals,
		Components: componentsResp.Components,
	}

	snapshotJSON, err := json.Marshal(snapshot)
	if err != nil {
		return nil, errs.WrapCode(err, errs.Internal, "failed to marshal snapshot")
	}

	versionID := uuid.New().String()
	createdBy := string(userID)
	if params.CreatedBy != nil {
		createdBy = *params.CreatedBy
	}

	version := &models.ThemeVersion{
		ID:        versionID,
		ThemeID:   themeID,
		Version:   params.Version,
		Snapshot:  snapshotJSON,
		CreatedBy: &createdBy,
		CreatedAt: time.Now(),
	}

	_, err = s.db.Exec(ctx, `
		INSERT INTO theme_versions (id, theme_id, version, snapshot, created_by, created_at)
		VALUES ($1, $2, $3, $4, $5, $6)
	`, version.ID, version.ThemeID, version.Version, version.Snapshot, version.CreatedBy, version.CreatedAt)

	if err != nil {
		return nil, errs.WrapCode(err, errs.Internal, "failed to create theme version")
	}

	return version, nil
}

//encore:api public method=GET path=/themes/:themeID/versions/:versionID
func (s *Service) GetThemeVersion(ctx context.Context, themeID string, versionID string) (*models.ThemeVersion, error) {
	var version models.ThemeVersion
	err := s.db.QueryRow(ctx, `
		SELECT id, theme_id, version, snapshot, created_by, created_at
		FROM theme_versions
		WHERE id = $1 AND theme_id = $2
	`, versionID, themeID).Scan(
		&version.ID, &version.ThemeID, &version.Version, &version.Snapshot, &version.CreatedBy, &version.CreatedAt,
	)

	if err == sqldb.ErrNoRows {
		return nil, &errs.Error{Code: errs.NotFound, Message: "version not found"}
	} else if err != nil {
		return nil, errs.WrapCode(err, errs.Internal, "failed to query version")
	}

	return &version, nil
}

type ListVersionsResponse struct {
	Versions []models.ThemeVersion `json:"versions"`
}

//encore:api public method=GET path=/themes/:themeID/versions
func (s *Service) ListThemeVersions(ctx context.Context, themeID string) (*ListVersionsResponse, error) {
	rows, err := s.db.Query(ctx, `
		SELECT id, theme_id, version, snapshot, created_by, created_at
		FROM theme_versions
		WHERE theme_id = $1
		ORDER BY created_at DESC
	`, themeID)
	if err != nil {
		return nil, errs.WrapCode(err, errs.Internal, "failed to query versions")
	}
	defer rows.Close()

	var versions []models.ThemeVersion
	for rows.Next() {
		var version models.ThemeVersion
		err := rows.Scan(
			&version.ID, &version.ThemeID, &version.Version, &version.Snapshot, &version.CreatedBy, &version.CreatedAt,
		)
		if err != nil {
			return nil, errs.WrapCode(err, errs.Internal, "failed to scan version")
		}
		versions = append(versions, version)
	}

	return &ListVersionsResponse{Versions: versions}, nil
}

//encore:api auth method=POST path=/themes/:themeID/versions/:versionID/restore
func (s *Service) RestoreThemeVersion(ctx context.Context, themeID string, versionID string) (*CreateThemeResponse, error) {
	_, ok := auth.UserID()
	if !ok {
		return nil, &errs.Error{Code: errs.Unauthenticated, Message: "user not authenticated"}
	}

	version, err := s.GetThemeVersion(ctx, themeID, versionID)
	if err != nil {
		return nil, err
	}

	var snapshot models.ThemeSnapshot
	if err := json.Unmarshal(version.Snapshot, &snapshot); err != nil {
		return nil, errs.WrapCode(err, errs.Internal, "failed to unmarshal snapshot")
	}

	tx, err := s.db.Begin(ctx)
	if err != nil {
		return nil, errs.WrapCode(err, errs.Internal, "failed to begin transaction")
	}
	defer tx.Rollback()

	_, err = tx.Exec(ctx, `
		UPDATE themes 
		SET name = $2, description = $3, version = $4, updated_at = NOW()
		WHERE id = $1
	`, themeID, snapshot.Theme.Name, snapshot.Theme.Description, snapshot.Theme.Version)
	if err != nil {
		return nil, errs.WrapCode(err, errs.Internal, "failed to restore theme")
	}

	_, err = tx.Exec(ctx, `
		UPDATE theme_globals 
		SET colors = $2, typography = $3, spacing = $4, borders = $5, shadows = $6, other_styles = $7, updated_at = NOW()
		WHERE theme_id = $1
	`, themeID, snapshot.Globals.Colors, snapshot.Globals.Typography, snapshot.Globals.Spacing,
		snapshot.Globals.Borders, snapshot.Globals.Shadows, snapshot.Globals.OtherStyles)
	if err != nil {
		return nil, errs.WrapCode(err, errs.Internal, "failed to restore globals")
	}

	_, err = tx.Exec(ctx, `DELETE FROM theme_components WHERE theme_id = $1`, themeID)
	if err != nil {
		return nil, errs.WrapCode(err, errs.Internal, "failed to delete old components")
	}

	for _, component := range snapshot.Components {
		_, err = tx.Exec(ctx, `
			INSERT INTO theme_components (id, theme_id, component_name, component_type, config, styles, variants, default_props, sort_order, is_active, created_at, updated_at)
			VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, NOW(), NOW())
		`, uuid.New().String(), themeID, component.ComponentName, component.ComponentType,
			component.Config, component.Styles, component.Variants, component.DefaultProps,
			component.SortOrder, component.IsActive)
		if err != nil {
			return nil, errs.WrapCode(err, errs.Internal, "failed to restore component")
		}
	}

	if err := tx.Commit(); err != nil {
		return nil, errs.WrapCode(err, errs.Internal, "failed to commit transaction")
	}

	theme, err := s.GetTheme(ctx, themeID)
	if err != nil {
		return nil, err
	}

	globals, err := s.GetThemeGlobals(ctx, themeID)
	if err != nil {
		return nil, err
	}

	return &CreateThemeResponse{
		Theme:   theme,
		Globals: globals,
	}, nil
}
