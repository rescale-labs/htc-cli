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

// removeNullFields recursively removes null fields from a value
func removeNullFields(v interface{}) interface{} {
	switch val := v.(type) {
	case map[string]interface{}:
		result := make(map[string]interface{})
		for k, v := range val {
			if v != nil {
				result[k] = removeNullFields(v)
			}
		}
		return result
	case []interface{}:
		result := make([]interface{}, 0, len(val))
		for _, item := range val {
			result = append(result, removeNullFields(item))
		}
		return result
	default:
		return v
	}
}

func getCloudAccounts(ctx context.Context, c oapi.InfrastructureInvoker) ([]oapi.HTCCloudAccount, error) {
	res, err := c.GetCloudAccounts(ctx)
	if err != nil {
		return nil, err
	}
	switch res := res.(type) {
	case *oapi.GetCloudAccountsOKApplicationJSON:
		return []oapi.HTCCloudAccount(*res), nil
	case *oapi.GetCloudAccountsForbidden,
		*oapi.GetCloudAccountsUnauthorized:
		return nil, fmt.Errorf("forbidden: %s", res)
	}
	return nil, fmt.Errorf("unknown response type: %s", res)
}

func getCloudAccount(ctx context.Context, c oapi.InfrastructureInvoker, cloudAccountId string) (*oapi.HTCCloudAccount, error) {
	res, err := c.GetCloudAccount(ctx, oapi.GetCloudAccountParams{
		CloudAccountId: cloudAccountId,
	})
	if err != nil {
		return nil, err
	}
	switch res := res.(type) {
	case *oapi.HTCCloudAccount:
		return res, nil
	case *oapi.GetCloudAccountForbidden,
		*oapi.GetCloudAccountUnauthorized:
		return nil, fmt.Errorf("forbidden: %s", res)
	}
	return nil, fmt.Errorf("unknown response type: %s", res)
}

func listCloudAccounts(cmd *cobra.Command, args []string) error {
	runner, err := common.NewRunnerWithToken(cmd, time.Now())
	if err != nil {
		return err
	}

	ctx := context.Background()
	accounts, err := getCloudAccounts(ctx, runner.Client)
	if err != nil {
		return err
	}

	return writeCloudAccountsOutput(accounts, runner.Config.OutputFormat, os.Stdout)
}

func getCloudAccountCmd(cmd *cobra.Command, args []string) error {
	runner, err := common.NewRunnerWithToken(cmd, time.Now())
	if err != nil {
		return err
	}

	if len(args) < 1 {
		return fmt.Errorf("cloud account ID is required")
	}
	cloudAccountId := args[0]

	ctx := context.Background()
	account, err := getCloudAccount(ctx, runner.Client, cloudAccountId)
	if err != nil {
		return err
	}

	return writeCloudAccountOutput(*account, runner.Config.OutputFormat, os.Stdout)
}

func writeCloudAccountsOutput(accounts []oapi.HTCCloudAccount, format string, w io.Writer) error {
	if format == "json" {
		// Marshal to JSON first, then unmarshal to generic map to remove nulls
		data, err := json.Marshal(accounts)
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
	if _, err := fmt.Fprintf(w, "%-24s %-16s %-12s %-48s\n",
		"CLOUD ACCOUNT ID", "CSP", "SCE", "WORKSPACE IDS"); err != nil {
		return err
	}

	for _, account := range accounts {
		workspaceIds := ""
		if len(account.WorkspaceIds) > 0 {
			for i, wsId := range account.WorkspaceIds {
				if i > 0 {
					workspaceIds += ", "
				}
				workspaceIds += wsId
			}
		}

		sceEnabled := account.Sce != nil
		if _, err := fmt.Fprintf(w, "%-24s %-16s %-12t %-48s\n",
			account.CloudAccountId,
			account.Csp,
			sceEnabled,
			workspaceIds,
		); err != nil {
			return err
		}
	}
	return nil
}

func writeCloudAccountOutput(account oapi.HTCCloudAccount, format string, w io.Writer) error {
	if format == "json" {
		// Marshal to JSON first, then unmarshal to generic map to remove nulls
		data, err := json.Marshal(account)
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
	if _, err := fmt.Fprintf(w, "Cloud Account ID: %s\n", account.CloudAccountId); err != nil {
		return err
	}
	if orgCode, ok := account.OrganizationCode.Get(); ok {
		if _, err := fmt.Fprintf(w, "Organization: %s\n", orgCode); err != nil {
			return err
		}
	}
	if _, err := fmt.Fprintf(w, "Cloud Provider: %s\n", account.Csp); err != nil {
		return err
	}
	sceEnabled := account.Sce != nil
	if _, err := fmt.Fprintf(w, "SCE: %t\n", sceEnabled); err != nil {
		return err
	}
	if _, err := fmt.Fprintf(w, "Workspace IDs: %v\n", account.WorkspaceIds); err != nil {
		return err
	}

	return nil
}

func registerCloudAccount(cmd *cobra.Command, args []string) error {
	runner, err := common.NewRunnerWithToken(cmd, time.Now())
	if err != nil {
		return err
	}

	if len(args) < 1 {
		return fmt.Errorf("JSON file path is required")
	}

	var cloudAccount oapi.HTCCloudAccount
	if err := common.DecodeFile(&cloudAccount, args[0]); err != nil {
		return err
	}

	orgCode, _ := cmd.Flags().GetString("organization-code")

	ctx := context.Background()
	params := oapi.RegisterCloudAccountParams{}
	if orgCode != "" {
		params.OrganizationCode = oapi.NewOptString(orgCode)
	}

	res, err := runner.Client.RegisterCloudAccount(ctx, oapi.NewOptHTCCloudAccount(cloudAccount), params)
	if err != nil {
		return err
	}

	switch res := res.(type) {
	case *oapi.HTCCloudAccount:
		return writeCloudAccountOutput(*res, runner.Config.OutputFormat, os.Stdout)
	case *oapi.RegisterCloudAccountConflict:
		return fmt.Errorf("cloud account already registered")
	case *oapi.RegisterCloudAccountForbidden,
		*oapi.RegisterCloudAccountUnauthorized:
		return fmt.Errorf("forbidden: %s", res)
	}
	return fmt.Errorf("unknown response type: %s", res)
}

var CloudAccountsCmd = &cobra.Command{
	Use:   "cloud-accounts",
	Short: "Manage cloud accounts",
}

var ListCloudAccountsCmd = &cobra.Command{
	Use:   "list",
	Short: "List all cloud accounts in organization",
	Run:   common.WrapRunE(listCloudAccounts),
	Args:  cobra.ExactArgs(0),
}

var GetCloudAccountCmd = &cobra.Command{
	Use:   "get [cloudAccountId]",
	Short: "Get details of a specific cloud account",
	Run:   common.WrapRunE(getCloudAccountCmd),
	Args:  cobra.ExactArgs(1),
}

var RegisterCloudAccountCmd = &cobra.Command{
	Use:   "register [JSON_FILE]",
	Short: "Register a new cloud account",
	Long: `Register a new cloud account using a JSON file.

Example JSON file:
{
  "cloudAccountId": "123456789012",
  "csp": "AWS",
  "sce": {},
  "workspaceIds": []
}`,
	Run:  common.WrapRunE(registerCloudAccount),
	Args: cobra.ExactArgs(1),
}

func init() {
	RegisterCloudAccountCmd.Flags().String("organization-code", "", "Organization code (admin only)")

	CloudAccountsCmd.AddCommand(ListCloudAccountsCmd)
	CloudAccountsCmd.AddCommand(GetCloudAccountCmd)
	CloudAccountsCmd.AddCommand(RegisterCloudAccountCmd)
}
