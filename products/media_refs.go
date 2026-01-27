package products

import (
	"context"

	"encore.dev/beta/errs"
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

func (s *Service) getVariantImageIDs(ctx context.Context, variantID string) ([]string, error) {
	rows, err := s.db.Query(ctx, `
		SELECT media_id
		FROM variant_media
		WHERE variant_id = $1
		ORDER BY position
	`, variantID)
	if err != nil {
		return nil, errs.WrapCode(err, errs.Internal, "failed to query variant media")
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

func (s *Service) getOptionValueImageIDs(ctx context.Context, optionValueID string) ([]string, error) {
	rows, err := s.db.Query(ctx, `
		SELECT media_id
		FROM option_value_media
		WHERE option_value_id = $1
		ORDER BY position
	`, optionValueID)
	if err != nil {
		return nil, errs.WrapCode(err, errs.Internal, "failed to query option value media")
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
