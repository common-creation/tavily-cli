package cmd

import (
	"github.com/spf13/cobra"
)

var mapCmd = &cobra.Command{
	Use:   "map",
	Short: "Map a website's URL structure",
	Long:  "Discover and map URLs from a website using the Tavily Map API.",
	RunE: func(cmd *cobra.Command, args []string) error {
		c, err := newClient()
		if err != nil {
			return err
		}

		body := map[string]any{}

		url, _ := cmd.Flags().GetString("url")
		body["url"] = url

		if v, _ := cmd.Flags().GetString("instructions"); v != "" {
			body["instructions"] = v
		}
		if v, _ := cmd.Flags().GetInt("max_depth"); cmd.Flags().Changed("max_depth") {
			body["max_depth"] = v
		}
		if v, _ := cmd.Flags().GetInt("max_breadth"); cmd.Flags().Changed("max_breadth") {
			body["max_breadth"] = v
		}
		if v, _ := cmd.Flags().GetInt("limit"); cmd.Flags().Changed("limit") {
			body["limit"] = v
		}
		if v, _ := cmd.Flags().GetStringSlice("select_paths"); len(v) > 0 {
			body["select_paths"] = v
		}
		if v, _ := cmd.Flags().GetStringSlice("select_domains"); len(v) > 0 {
			body["select_domains"] = v
		}
		if v, _ := cmd.Flags().GetStringSlice("exclude_paths"); len(v) > 0 {
			body["exclude_paths"] = v
		}
		if v, _ := cmd.Flags().GetStringSlice("exclude_domains"); len(v) > 0 {
			body["exclude_domains"] = v
		}
		if cmd.Flags().Changed("allow_external") {
			v, _ := cmd.Flags().GetBool("allow_external")
			body["allow_external"] = v
		}
		if v, _ := cmd.Flags().GetFloat64("timeout"); cmd.Flags().Changed("timeout") {
			body["timeout"] = v
		}
		if v, _ := cmd.Flags().GetBool("include_usage"); v {
			body["include_usage"] = v
		}

		resp, err := c.Post("/map", body)
		if err != nil {
			return err
		}

		printJSON(resp)
		return nil
	},
}

func init() {
	rootCmd.AddCommand(mapCmd)

	mapCmd.Flags().String("url", "", "The root URL to begin mapping (required)")
	mapCmd.MarkFlagRequired("url")
	mapCmd.Flags().String("instructions", "", "Natural language guidance for crawling")
	mapCmd.Flags().Int("max_depth", 0, "Max depth of the mapping (1-5)")
	mapCmd.Flags().Int("max_breadth", 0, "Max links to follow per level (1-500)")
	mapCmd.Flags().Int("limit", 0, "Total links processed before stopping")
	mapCmd.Flags().StringSlice("select_paths", nil, "Regex patterns targeting specific URL paths")
	mapCmd.Flags().StringSlice("select_domains", nil, "Regex patterns targeting specific domains")
	mapCmd.Flags().StringSlice("exclude_paths", nil, "Regex patterns excluding specific URL paths")
	mapCmd.Flags().StringSlice("exclude_domains", nil, "Regex patterns excluding specific domains")
	mapCmd.Flags().Bool("allow_external", true, "Whether external domain links appear in results")
	mapCmd.Flags().Float64("timeout", 0, "Timeout in seconds (10-150)")
	mapCmd.Flags().Bool("include_usage", false, "Include credit usage information")
}
