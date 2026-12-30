package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func addPhotoURLToMedicalDirectoryProfiles(ctx context.Context) error {
	return schema.Alter(ctx, "medical_directory_profiles", func(table *schema.Blueprint) {
		table.String("photo_url").Nullable()
	})
}
