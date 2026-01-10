type PermissionService interface {
	GrantChannelPermission(ctx context.Context, req GrantPermissionCommand) error
	GrantCategoryPermission(ctx context.Context, req GrantPermissionCommand) error
	RevokeChannelPermission(ctx context.Context, req RevokePermissionCommand) error
	RevokeCategoryPermission(ctx context.Context, req RevokePermissionCommand) error
}