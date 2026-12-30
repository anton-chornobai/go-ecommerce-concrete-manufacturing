package application

import (
	"context"
	"errors"
	"fmt"

	"github.com/google/uuid"
)

func (p *ProductService) DeleteByID(ctx context.Context, key uuid.UUID) error {
	strKey := key.String()

	if strKey == "" {
		return errors.New("image key is abcent")
	}
	
	//REPO

	//OUTBOX

	//CLOUD
	if err := p.imageStorage.Delete(ctx, strKey); err != nil {
		return fmt.Errorf("failed to delete image from s3: %w", err)
	}

	
 
	return nil
}
