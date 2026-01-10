package ports

import "context"

type PermissionService interface {
	GrantChannelPermission(ctx context.Context, req GrantRevokePermissionCommand) error
	GrantCategoryPermission(ctx context.Context, req GrantRevokePermissionCommand) error
	RevokeChannelPermission(ctx context.Context, req GrantRevokePermissionCommand) error
	RevokeCategoryPermission(ctx context.Context, req GrantRevokePermissionCommand) error
}
