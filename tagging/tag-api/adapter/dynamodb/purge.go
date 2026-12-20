package dynamodb

import (
	"context"

	"github.com/mrflick72/onlyone-portal/core-services/golang-web-framework/purge"
)

// PurgeUser deletes every tag item owned by userName, regardless of scope,
// and returns the number of deleted items. Used by the e2e purge entry point.
func (r *TagDynamoDBRepository) PurgeUser(ctx context.Context, userName string) (int, error) {
	return purge.DeleteUserItems(ctx, r.Client, r.TableName, userName)
}
