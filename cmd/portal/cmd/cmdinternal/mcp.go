package cmdinternal

import (
	"fmt"

	"github.com/spf13/cobra"

	portalcmd "github.com/authgear/authgear-server/cmd/portal/cmd"
	"github.com/authgear/authgear-server/cmd/portal/internal"
	portalmcp "github.com/authgear/authgear-server/pkg/portal/mcp"
)

var cmdInternalMCP = &cobra.Command{
	Use:   "mcp",
	Short: "Portal MCP server commands.",
}

var cmdInternalMCPSetup = &cobra.Command{
	Use:   "setup",
	Short: "Register the portal MCP resource in the portal's Authgear project and enable CIMD. Safe to re-run.",
	RunE: func(cmd *cobra.Command, args []string) error {
		ctx := cmd.Context()

		binder := portalcmd.GetBinder()

		dbURL, err := binder.GetRequiredString(cmd, portalcmd.ArgDatabaseURL)
		if err != nil {
			return err
		}

		dbSchema, err := binder.GetRequiredString(cmd, portalcmd.ArgDatabaseSchema)
		if err != nil {
			return err
		}

		appCustomResourceDirectory := binder.GetString(cmd, portalcmd.ArgAppCustomResourceDirectory)
		configSourceType, err := binder.GetRequiredString(cmd, portalcmd.ArgConfigSourceType)
		if err != nil {
			return err
		}
		configSourceDirectory := binder.GetString(cmd, portalcmd.ArgConfigSourceDirectory)

		appID, err := binder.GetRequiredString(cmd, portalcmd.ArgPortalAuthgearAppID)
		if err != nil {
			return err
		}

		portalOrigin, err := cmd.Flags().GetString("portal-origin")
		if err != nil {
			return err
		}

		result, err := internal.SetupMCP(ctx, internal.SetupMCPOptions{
			DatabaseURL:                dbURL,
			DatabaseSchema:             dbSchema,
			AppCustomResourceDirectory: appCustomResourceDirectory,
			ConfigSourceType:           configSourceType,
			ConfigSourceDirectory:      configSourceDirectory,
			AppID:                      appID,
			PortalOrigin:               portalOrigin,
		})
		if err != nil {
			return err
		}

		fmt.Printf("resource %v: %v\n", result.ResourceURI, result.Resource)
		for i, scope := range portalmcp.AllScopes {
			fmt.Printf("scope %v: %v\n", scope, result.Scopes[i])
		}
		fmt.Printf("cimd: %v\n", result.CIMDEnabled)
		return nil
	},
}
