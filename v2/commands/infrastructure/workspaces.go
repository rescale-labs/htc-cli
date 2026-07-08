package infrastructure

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"os"
	"time"

	"github.com/spf13/cobra"

	oapi "github.com/rescale-labs/htc-cli/v2/api/_oas"
	"github.com/rescale-labs/htc-cli/v2/common"
)

func getAssociatedWorkspaces(ctx context.Context, c oapi.InfrastructureInvoker, cloudAccountId string) ([]oapi.HTCRescaleWorkspace, error) {
	res, err := c.GetAssociatedWorkspaces(ctx, oapi.GetAssociatedWorkspacesParams{
		CloudAccountId: cloudAccountId,
	})
	if err != nil {
		return nil, err
	}
	switch res := res.(type) {
	case *oapi.GetAssociatedWorkspacesOKApplicationJSON:
		return []oapi.HTCRescaleWorkspace(*res), nil
	case *oapi.GetAssociatedWorkspacesForbidden,
		*oapi.GetAssociatedWorkspacesUnauthorized:
		return nil, fmt.Errorf("forbidden: %s", res)
	}
	return nil, fmt.Errorf("unknown response type: %s", res)
}

func getAssociatedWorkspace(ctx context.Context, c oapi.InfrastructureInvoker, cloudAccountId, workspaceId string) (*oapi.HTCRescaleWorkspace, error) {
	res, err := c.GetAssociatedWorkspace(ctx, oapi.GetAssociatedWorkspaceParams{
		CloudAccountId: cloudAccountId,
		WorkspaceId:    workspaceId,
	})
	if err != nil {
		return nil, err
	}
	switch res := res.(type) {
	case *oapi.HTCRescaleWorkspace:
		return res, nil
	case *oapi.GetAssociatedWorkspaceForbidden,
		*oapi.GetAssociatedWorkspaceUnauthorized:
		return nil, fmt.Errorf("forbidden: %s", res)
	}
	return nil, fmt.Errorf("unknown response type: %s", res)
}

func listWorkspaces(cmd *cobra.Command, args []string) error {
	runner, err := common.NewRunnerWithToken(cmd, time.Now())
	if err != nil {
		return err
	}

	if len(args) < 1 {
		return fmt.Errorf("cloud account ID is required")
	}
	cloudAccountId := args[0]

	ctx := context.Background()
	workspaces, err := getAssociatedWorkspaces(ctx, runner.Client, cloudAccountId)
	if err != nil {
		return err
	}

	return writeWorkspacesOutput(workspaces, runner.Config.OutputFormat, os.Stdout)
}

func getWorkspace(cmd *cobra.Command, args []string) error {
	runner, err := common.NewRunnerWithToken(cmd, time.Now())
	if err != nil {
		return err
	}

	if len(args) < 2 {
		return fmt.Errorf("cloud account ID and workspace ID are required")
	}
	cloudAccountId := args[0]
	workspaceId := args[1]

	ctx := context.Background()
	workspace, err := getAssociatedWorkspace(ctx, runner.Client, cloudAccountId, workspaceId)
	if err != nil {
		return err
	}

	return writeWorkspaceOutput(*workspace, runner.Config.OutputFormat, os.Stdout)
}

func writeWorkspacesOutput(workspaces []oapi.HTCRescaleWorkspace, format string, w io.Writer) error {
	if format == "json" {
		// Marshal to JSON first, then unmarshal to generic map to remove nulls
		data, err := json.Marshal(workspaces)
		if err != nil {
			return err
		}

		var generic interface{}
		if err := json.Unmarshal(data, &generic); err != nil {
			return err
		}

		// Remove null fields
		cleaned := removeNullFields(generic)

		// Encode the cleaned result
		encoder := json.NewEncoder(w)
		encoder.SetIndent("", "  ")
		return encoder.Encode(cleaned)
	}

	// Text format
	if _, err := fmt.Fprintf(w, "%-48s %-24s %-48s\n",
		"WORKSPACE ID", "ORG CODE", "CLOUD ACCOUNT IDS"); err != nil {
		return err
	}

	for _, workspace := range workspaces {
		cloudAccountIds := ""
		if len(workspace.CloudAccountIds) > 0 {
			for i, caId := range workspace.CloudAccountIds {
				if i > 0 {
					cloudAccountIds += ", "
				}
				cloudAccountIds += caId
			}
		}

		if _, err := fmt.Fprintf(w, "%-48s %-24s %-48s\n",
			workspace.WorkspaceId,
			workspace.OrgCode,
			cloudAccountIds,
		); err != nil {
			return err
		}
	}
	return nil
}

func writeWorkspaceOutput(workspace oapi.HTCRescaleWorkspace, format string, w io.Writer) error {
	if format == "json" {
		// Marshal to JSON first, then unmarshal to generic map to remove nulls
		data, err := json.Marshal(workspace)
		if err != nil {
			return err
		}

		var generic interface{}
		if err := json.Unmarshal(data, &generic); err != nil {
			return err
		}

		// Remove null fields
		cleaned := removeNullFields(generic)

		// Encode the cleaned result
		encoder := json.NewEncoder(w)
		encoder.SetIndent("", "  ")
		return encoder.Encode(cleaned)
	}

	// Text format
	if _, err := fmt.Fprintf(w, "Workspace ID: %s\n", workspace.WorkspaceId); err != nil {
		return err
	}
	if _, err := fmt.Fprintf(w, "Organization: %s\n", workspace.OrgCode); err != nil {
		return err
	}
	if _, err := fmt.Fprintf(w, "Cloud Account IDs: %v\n", workspace.CloudAccountIds); err != nil {
		return err
	}

	return nil
}

func associateWorkspace(cmd *cobra.Command, args []string) error {
	runner, err := common.NewRunnerWithToken(cmd, time.Now())
	if err != nil {
		return err
	}

	if len(args) < 2 {
		return fmt.Errorf("cloud account ID and JSON file path are required")
	}
	cloudAccountId := args[0]
	filePath := args[1]

	var workspaceSettings oapi.HTCRescaleWorkspace
	if err := common.DecodeFile(&workspaceSettings, filePath); err != nil {
		return err
	}

	ctx := context.Background()
	res, err := runner.Client.AssociateWorkspace(ctx, oapi.NewOptHTCRescaleWorkspace(workspaceSettings), oapi.AssociateWorkspaceParams{
		CloudAccountId: cloudAccountId,
	})
	if err != nil {
		return err
	}

	switch res := res.(type) {
	case *oapi.HTCRescaleWorkspace:
		return writeWorkspaceOutput(*res, runner.Config.OutputFormat, os.Stdout)
	case *oapi.AssociateWorkspaceForbidden,
		*oapi.AssociateWorkspaceUnauthorized:
		return fmt.Errorf("forbidden: %s", res)
	}
	return fmt.Errorf("unknown response type: %s", res)
}

var WorkspacesCmd = &cobra.Command{
	Use:   "workspaces",
	Short: "Manage associated workspaces",
}

var ListWorkspacesCmd = &cobra.Command{
	Use:   "list [cloudAccountId]",
	Short: "List all workspaces associated with a cloud account",
	Run:   common.WrapRunE(listWorkspaces),
	Args:  cobra.ExactArgs(1),
}

var GetWorkspaceCmd = &cobra.Command{
	Use:   "get [cloudAccountId] [workspaceId]",
	Short: "Get details of a specific associated workspace",
	Run:   common.WrapRunE(getWorkspace),
	Args:  cobra.ExactArgs(2),
}

var AssociateWorkspaceCmd = &cobra.Command{
	Use:   "associate [cloudAccountId] [JSON_FILE]",
	Short: "Associate a workspace with a cloud account",
	Long: `Associate a workspace with a cloud account using a JSON file.

Example JSON file:
{
  "workspaceId": "04-123456789",
  "orgCode": "my-org",
  "cloudAccountIds": []
}`,
	Run:  common.WrapRunE(associateWorkspace),
	Args: cobra.ExactArgs(2),
}

func init() {
	WorkspacesCmd.AddCommand(ListWorkspacesCmd)
	WorkspacesCmd.AddCommand(GetWorkspaceCmd)
	WorkspacesCmd.AddCommand(AssociateWorkspaceCmd)
	CloudAccountsCmd.AddCommand(WorkspacesCmd)
}
