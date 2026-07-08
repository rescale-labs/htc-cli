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

func getConfiguredRegions(ctx context.Context, c oapi.InfrastructureInvoker, cloudAccountId, workspaceId string) ([]oapi.HTCRegionConfiguration, error) {
	res, err := c.GetConfiguredRegions(ctx, oapi.GetConfiguredRegionsParams{
		CloudAccountId: cloudAccountId,
		WorkspaceId:    workspaceId,
	})
	if err != nil {
		return nil, err
	}
	switch res := res.(type) {
	case *oapi.GetConfiguredRegionsOKApplicationJSON:
		return []oapi.HTCRegionConfiguration(*res), nil
	case *oapi.GetConfiguredRegionsForbidden,
		*oapi.GetConfiguredRegionsUnauthorized:
		return nil, fmt.Errorf("forbidden: %s", res)
	}
	return nil, fmt.Errorf("unknown response type: %s", res)
}

func getConfiguredRegion(ctx context.Context, c oapi.InfrastructureInvoker, cloudAccountId, workspaceId string, region oapi.RescaleRegion) (*oapi.HTCRegionConfiguration, error) {
	res, err := c.GetConfiguredRegion(ctx, oapi.GetConfiguredRegionParams{
		CloudAccountId: cloudAccountId,
		WorkspaceId:    workspaceId,
		Region:         region,
	})
	if err != nil {
		return nil, err
	}
	switch res := res.(type) {
	case *oapi.HTCRegionConfiguration:
		return res, nil
	case *oapi.GetConfiguredRegionForbidden,
		*oapi.GetConfiguredRegionUnauthorized:
		return nil, fmt.Errorf("forbidden: %s", res)
	}
	return nil, fmt.Errorf("unknown response type: %s", res)
}

func listRegions(cmd *cobra.Command, args []string) error {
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
	regions, err := getConfiguredRegions(ctx, runner.Client, cloudAccountId, workspaceId)
	if err != nil {
		return err
	}

	return writeRegionsOutput(regions, runner.Config.OutputFormat, os.Stdout)
}

func getRegion(cmd *cobra.Command, args []string) error {
	runner, err := common.NewRunnerWithToken(cmd, time.Now())
	if err != nil {
		return err
	}

	if len(args) < 3 {
		return fmt.Errorf("cloud account ID, workspace ID, and region are required")
	}
	cloudAccountId := args[0]
	workspaceId := args[1]
	regionStr := args[2]

	region := oapi.RescaleRegion(regionStr)

	ctx := context.Background()
	regionConfig, err := getConfiguredRegion(ctx, runner.Client, cloudAccountId, workspaceId, region)
	if err != nil {
		return err
	}

	return writeRegionOutput(*regionConfig, runner.Config.OutputFormat, os.Stdout)
}

func writeRegionsOutput(regions []oapi.HTCRegionConfiguration, format string, w io.Writer) error {
	if format == "json" {
		// Marshal to JSON first, then unmarshal to generic map to remove nulls
		data, err := json.Marshal(regions)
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
	if _, err := fmt.Fprintf(w, "%-24s %-24s %-16s\n",
		"REGION", "CLOUD ACCOUNT ID", "STATUS"); err != nil {
		return err
	}

	for _, region := range regions {
		regionName := ""
		if r, ok := region.Region.Get(); ok {
			regionName = string(r)
		}
		cloudAcctId := ""
		if ca, ok := region.CloudAccountId.Get(); ok {
			cloudAcctId = ca
		}
		status := ""
		if s, ok := region.Status.Get(); ok {
			status = string(s)
		}

		if _, err := fmt.Fprintf(w, "%-24s %-24s %-16s\n",
			regionName,
			cloudAcctId,
			status,
		); err != nil {
			return err
		}
	}
	return nil
}

func writeRegionOutput(region oapi.HTCRegionConfiguration, format string, w io.Writer) error {
	if format == "json" {
		// Marshal to JSON first, then unmarshal to generic map to remove nulls
		data, err := json.Marshal(region)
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
	if r, ok := region.Region.Get(); ok {
		if _, err := fmt.Fprintf(w, "Region: %s\n", r); err != nil {
			return err
		}
	}
	if ca, ok := region.CloudAccountId.Get(); ok {
		if _, err := fmt.Fprintf(w, "Cloud Account ID: %s\n", ca); err != nil {
			return err
		}
	}
	if s, ok := region.Status.Get(); ok {
		if _, err := fmt.Fprintf(w, "Status: %s\n", s); err != nil {
			return err
		}
	}
	if ws, ok := region.WorkspaceId.Get(); ok {
		if _, err := fmt.Fprintf(w, "Workspace ID: %s\n", ws); err != nil {
			return err
		}
	}

	return nil
}

func provisionRegion(cmd *cobra.Command, args []string) error {
	runner, err := common.NewRunnerWithToken(cmd, time.Now())
	if err != nil {
		return err
	}

	if len(args) < 3 {
		return fmt.Errorf("cloud account ID, workspace ID, and JSON file path are required")
	}
	cloudAccountId := args[0]
	workspaceId := args[1]
	filePath := args[2]

	var provisionRequest oapi.RegionProvisioningRequest
	if err := common.DecodeFile(&provisionRequest, filePath); err != nil {
		return err
	}

	ctx := context.Background()
	res, err := runner.Client.ProvisionRegion(ctx, oapi.NewOptRegionProvisioningRequest(provisionRequest), oapi.ProvisionRegionParams{
		CloudAccountId: cloudAccountId,
		WorkspaceId:    workspaceId,
	})
	if err != nil {
		return fmt.Errorf("provision region failed: %w", err)
	}

	switch res := res.(type) {
	case *oapi.RegionProvisioningResponse:
		if runner.Config.OutputFormat == "json" {
			data, err := json.Marshal(res)
			if err != nil {
				return err
			}
			var generic interface{}
			if err := json.Unmarshal(data, &generic); err != nil {
				return err
			}
			cleaned := removeNullFields(generic)
			encoder := json.NewEncoder(os.Stdout)
			encoder.SetIndent("", "  ")
			return encoder.Encode(cleaned)
		}
		fmt.Fprintf(os.Stdout, "Region provisioning dispatched successfully\n")
		if projectId, ok := res.ProjectId.Get(); ok {
			fmt.Fprintf(os.Stdout, "Project ID: %s\n", projectId)
		}
		return nil
	case *oapi.ProvisionRegionForbidden,
		*oapi.ProvisionRegionUnauthorized:
		return fmt.Errorf("forbidden: %s", res)
	}
	return fmt.Errorf("unknown response type: %s", res)
}

func updateRegion(cmd *cobra.Command, args []string) error {
	runner, err := common.NewRunnerWithToken(cmd, time.Now())
	if err != nil {
		return err
	}

	if len(args) < 4 {
		return fmt.Errorf("cloud account ID, workspace ID, region, and JSON file path are required")
	}
	cloudAccountId := args[0]
	workspaceId := args[1]
	regionStr := args[2]
	filePath := args[3]

	region := oapi.RescaleRegion(regionStr)

	var updateRequest oapi.RegionUpdateRequest
	if err := common.DecodeFile(&updateRequest, filePath); err != nil {
		return err
	}

	ctx := context.Background()
	res, err := runner.Client.UpdateRegionConfigurationStatus(ctx, oapi.NewOptRegionUpdateRequest(updateRequest), oapi.UpdateRegionConfigurationStatusParams{
		CloudAccountId: cloudAccountId,
		WorkspaceId:    workspaceId,
		Region:         region,
	})
	if err != nil {
		return err
	}

	switch res := res.(type) {
	case *oapi.HTCRegionConfiguration:
		return writeRegionOutput(*res, runner.Config.OutputFormat, os.Stdout)
	case *oapi.UpdateRegionConfigurationStatusForbidden,
		*oapi.UpdateRegionConfigurationStatusUnauthorized:
		return fmt.Errorf("forbidden: %s", res)
	}
	return fmt.Errorf("unknown response type: %s", res)
}

var RegionsCmd = &cobra.Command{
	Use:   "regions",
	Short: "Manage region configurations",
}

var ListRegionsCmd = &cobra.Command{
	Use:   "list [cloudAccountId] [workspaceId]",
	Short: "List all configured regions for a workspace",
	Run:   common.WrapRunE(listRegions),
	Args:  cobra.ExactArgs(2),
}

var GetRegionCmd = &cobra.Command{
	Use:   "get [cloudAccountId] [workspaceId] [region]",
	Short: "Get details of a specific region configuration",
	Run:   common.WrapRunE(getRegion),
	Args:  cobra.ExactArgs(3),
}

var ProvisionRegionCmd = &cobra.Command{
	Use:   "provision [cloudAccountId] [workspaceId] [JSON_FILE]",
	Short: "Provision RSJ infrastructure for a workspace region",
	Long: `Provision RSJ infrastructure for a workspace region using a JSON file.

Example JSON file:
{
  "region": "us-east-1",
  "coreTypes": [
    {"code": "emerald"}
  ]
}`,
	Run:  common.WrapRunE(provisionRegion),
	Args: cobra.ExactArgs(3),
}

var UpdateRegionCmd = &cobra.Command{
	Use:   "update [cloudAccountId] [workspaceId] [region] [JSON_FILE]",
	Short: "Update region configuration status",
	Long: `Update the status for a configured region using a JSON file.

Example JSON file:
{
  "status": "ACTIVE",
  "coreTypes": [
    {"code": "emerald"}
  ]
}`,
	Run:  common.WrapRunE(updateRegion),
	Args: cobra.ExactArgs(4),
}

func init() {
	RegionsCmd.AddCommand(ListRegionsCmd)
	RegionsCmd.AddCommand(GetRegionCmd)
	RegionsCmd.AddCommand(ProvisionRegionCmd)
	RegionsCmd.AddCommand(UpdateRegionCmd)
	WorkspacesCmd.AddCommand(RegionsCmd)
}
