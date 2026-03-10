package cmd

import (
	"github.com/spf13/cobra"
)

var extractCmd = &cobra.Command{
	Use:   "extract",
	Short: "Extract content from URLs",
	Long:  "Extract content from one or more URLs using the Tavily Extract API.",
	RunE: func(cmd *cobra.Command, args []string) error {
		c, err := newClient()
		if err != nil {
			return err
		}

		body := map[string]any{}

		urls, _ := cmd.Flags().GetStringSlice("urls")
		if len(urls) == 1 {
			body["urls"] = urls[0]
		} else {
			body["urls"] = urls
		}

		if v, _ := cmd.Flags().GetString("query"); v != "" {
			body["query"] = v
		}
		if v, _ := cmd.Flags().GetInt("chunks_per_source"); cmd.Flags().Changed("chunks_per_source") {
			body["chunks_per_source"] = v
		}
		if v, _ := cmd.Flags().GetString("extract_depth"); v != "" {
			body["extract_depth"] = v
		}
		if v, _ := cmd.Flags().GetBool("include_images"); v {
			body["include_images"] = v
		}
		if v, _ := cmd.Flags().GetBool("include_favicon"); v {
			body["include_favicon"] = v
		}
		if v, _ := cmd.Flags().GetString("format"); v != "" {
			body["format"] = v
		}
		if v, _ := cmd.Flags().GetFloat64("timeout"); cmd.Flags().Changed("timeout") {
			body["timeout"] = v
		}
		if v, _ := cmd.Flags().GetBool("include_usage"); v {
			body["include_usage"] = v
		}

		resp, err := c.Post("/extract", body)
		if err != nil {
			return err
		}

		printJSON(resp)
		return nil
	},
}

func init() {
	rootCmd.AddCommand(extractCmd)

	extractCmd.Flags().StringSlice("urls", nil, "URLs to extract content from (required, comma-separated)")
	extractCmd.MarkFlagRequired("urls")
	extractCmd.Flags().String("query", "", "Intent for reranking extracted chunks by relevance")
	extractCmd.Flags().Int("chunks_per_source", 0, "Max relevant chunks per source (1-5, requires query)")
	extractCmd.Flags().String("extract_depth", "", "Extraction depth: basic or advanced")
	extractCmd.Flags().Bool("include_images", false, "Include extracted image URLs")
	extractCmd.Flags().Bool("include_favicon", false, "Include favicon URL for each result")
	extractCmd.Flags().String("format", "", "Output format: markdown or text")
	extractCmd.Flags().Float64("timeout", 0, "Maximum wait time in seconds (1.0-60.0)")
	extractCmd.Flags().Bool("include_usage", false, "Include credit usage information")
}
