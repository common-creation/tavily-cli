package cmd

import (
	"github.com/spf13/cobra"
)

var crawlCmd = &cobra.Command{
	Use:   "crawl",
	Short: "Crawl a website",
	Long:  "Crawl a website starting from a root URL using the Tavily Crawl API.",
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
		if v, _ := cmd.Flags().GetInt("chunks_per_source"); cmd.Flags().Changed("chunks_per_source") {
			body["chunks_per_source"] = v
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
		if v, _ := cmd.Flags().GetBool("include_images"); v {
			body["include_images"] = v
		}
		if v, _ := cmd.Flags().GetString("extract_depth"); v != "" {
			body["extract_depth"] = v
		}
		if v, _ := cmd.Flags().GetString("format"); v != "" {
			body["format"] = v
		}
		if v, _ := cmd.Flags().GetBool("include_favicon"); v {
			body["include_favicon"] = v
		}
		if v, _ := cmd.Flags().GetFloat64("timeout"); cmd.Flags().Changed("timeout") {
			body["timeout"] = v
		}
		if v, _ := cmd.Flags().GetBool("include_usage"); v {
			body["include_usage"] = v
		}

		resp, err := c.Post("/crawl", body)
		if err != nil {
			return err
		}

		printJSON(resp)
		return nil
	},
}

func init() {
	rootCmd.AddCommand(crawlCmd)

	crawlCmd.Flags().String("url", "", "The root URL to begin the crawl (required)")
	crawlCmd.MarkFlagRequired("url")
	crawlCmd.Flags().String("instructions", "", "Natural language guidance for the crawler")
	crawlCmd.Flags().Int("chunks_per_source", 0, "Max relevant snippets per source (1-5)")
	crawlCmd.Flags().Int("max_depth", 0, "Max depth of the crawl (1-5)")
	crawlCmd.Flags().Int("max_breadth", 0, "Links followed per page level (1-500)")
	crawlCmd.Flags().Int("limit", 0, "Total links processed before stopping")
	crawlCmd.Flags().StringSlice("select_paths", nil, "Regex patterns targeting specific URL paths")
	crawlCmd.Flags().StringSlice("select_domains", nil, "Regex patterns limiting to specific domains")
	crawlCmd.Flags().StringSlice("exclude_paths", nil, "Regex patterns blocking specific URL paths")
	crawlCmd.Flags().StringSlice("exclude_domains", nil, "Regex patterns excluding specific domains")
	crawlCmd.Flags().Bool("allow_external", true, "Whether external domain links appear in results")
	crawlCmd.Flags().Bool("include_images", false, "Include images in crawl results")
	crawlCmd.Flags().String("extract_depth", "", "Extraction depth: basic or advanced")
	crawlCmd.Flags().String("format", "", "Content format: markdown or text")
	crawlCmd.Flags().Bool("include_favicon", false, "Include favicon URLs in results")
	crawlCmd.Flags().Float64("timeout", 0, "Operation timeout in seconds (10-150)")
	crawlCmd.Flags().Bool("include_usage", false, "Include credit usage information")
}
