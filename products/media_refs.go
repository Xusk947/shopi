package products

import (
	"context"
	"errors"

	"encore.dev/beta/errs"
	"encore.dev/storage/sqldb"
)

func (s *Service) getProductImageIDs(ctx context.Context, productID string) ([]string, error) {
	rows, err := s.db.Query(ctx, `
		SELECT media_id
		FROM product_media
		WHERE product_id = $1
		ORDER BY position
	`, productID)
	if err != nil {
		return nil, errs.WrapCode(err, errs.Internal, "failed to query product media")
	}
	defer rows.Close()

	var ids []string
	for rows.Next() {
		var id string
		if err := rows.Scan(&id); err != nil {
			return nil, errs.WrapCode(err, errs.Internal, "failed to scan media id")
		}
		ids = append(ids, id)
	}

	return ids, nil
}

func (s *Service) getVariantImageID(ctx context.Context, variantID string) (*string, error) {
	var mediaID string
	err := s.db.QueryRow(ctx, `
		SELECT media_id
		FROM variant_media
		WHERE variant_id = $1
	`, variantID).Scan(&mediaID)

	if errors.Is(err, sqldb.ErrNoRows) {
		return nil, nil
	} else if err != nil {
		return nil, errs.WrapCode(err, errs.Internal, "failed to query variant media")
	}

	return &mediaID, nil
}
