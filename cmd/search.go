package cmd

import (
	"github.com/spf13/cobra"
)

var searchCmd = &cobra.Command{
	Use:   "search",
	Short: "Search the web using Tavily",
	Long:  "Execute a web search query using the Tavily Search API.",
	RunE: func(cmd *cobra.Command, args []string) error {
		c, err := newClient()
		if err != nil {
			return err
		}

		body := map[string]any{}

		query, _ := cmd.Flags().GetString("query")
		body["query"] = query

		if v, _ := cmd.Flags().GetString("search_depth"); v != "" {
			body["search_depth"] = v
		}
		if v, _ := cmd.Flags().GetInt("chunks_per_source"); cmd.Flags().Changed("chunks_per_source") {
			body["chunks_per_source"] = v
		}
		if v, _ := cmd.Flags().GetInt("max_results"); cmd.Flags().Changed("max_results") {
			body["max_results"] = v
		}
		if v, _ := cmd.Flags().GetString("topic"); v != "" {
			body["topic"] = v
		}
		if v, _ := cmd.Flags().GetString("time_range"); v != "" {
			body["time_range"] = v
		}
		if v, _ := cmd.Flags().GetString("start_date"); v != "" {
			body["start_date"] = v
		}
		if v, _ := cmd.Flags().GetString("end_date"); v != "" {
			body["end_date"] = v
		}
		if v, _ := cmd.Flags().GetString("include_answer"); v != "" {
			body["include_answer"] = v
		}
		if v, _ := cmd.Flags().GetString("include_raw_content"); v != "" {
			body["include_raw_content"] = v
		}
		if v, _ := cmd.Flags().GetBool("include_images"); v {
			body["include_images"] = v
		}
		if v, _ := cmd.Flags().GetBool("include_image_descriptions"); v {
			body["include_image_descriptions"] = v
		}
		if v, _ := cmd.Flags().GetBool("include_favicon"); v {
			body["include_favicon"] = v
		}
		if v, _ := cmd.Flags().GetStringSlice("include_domains"); len(v) > 0 {
			body["include_domains"] = v
		}
		if v, _ := cmd.Flags().GetStringSlice("exclude_domains"); len(v) > 0 {
			body["exclude_domains"] = v
		}
		if v, _ := cmd.Flags().GetString("country"); v != "" {
			body["country"] = v
		}
		if v, _ := cmd.Flags().GetBool("auto_parameters"); v {
			body["auto_parameters"] = v
		}
		if v, _ := cmd.Flags().GetBool("exact_match"); v {
			body["exact_match"] = v
		}
		if v, _ := cmd.Flags().GetBool("include_usage"); v {
			body["include_usage"] = v
		}

		resp, err := c.Post("/search", body)
		if err != nil {
			return err
		}

		printJSON(resp)
		return nil
	},
}

func init() {
	rootCmd.AddCommand(searchCmd)

	searchCmd.Flags().String("query", "", "The search query to execute (required)")
	searchCmd.MarkFlagRequired("query")
	searchCmd.Flags().String("search_depth", "", "Search depth: basic, advanced, fast, or ultra-fast")
	searchCmd.Flags().Int("chunks_per_source", 0, "Max chunks per source (1-3, advanced depth only)")
	searchCmd.Flags().Int("max_results", 0, "Number of results to return (0-20)")
	searchCmd.Flags().String("topic", "", "Search category: general or news")
	searchCmd.Flags().String("time_range", "", "Time filter: day, week, month, year (or d, w, m, y)")
	searchCmd.Flags().String("start_date", "", "Results after date (YYYY-MM-DD)")
	searchCmd.Flags().String("end_date", "", "Results before date (YYYY-MM-DD)")
	searchCmd.Flags().String("include_answer", "", "LLM-generated answer: true, false, basic, or advanced")
	searchCmd.Flags().String("include_raw_content", "", "Include HTML content: true, false, markdown, or text")
	searchCmd.Flags().Bool("include_images", false, "Perform image search")
	searchCmd.Flags().Bool("include_image_descriptions", false, "Add descriptive text for images")
	searchCmd.Flags().Bool("include_favicon", false, "Include favicon URL per result")
	searchCmd.Flags().StringSlice("include_domains", nil, "Whitelist domains (comma-separated)")
	searchCmd.Flags().StringSlice("exclude_domains", nil, "Exclude domains (comma-separated)")
	searchCmd.Flags().String("country", "", "Boost results from specific country")
	searchCmd.Flags().Bool("auto_parameters", false, "Automatically configure parameters based on query")
	searchCmd.Flags().Bool("exact_match", false, "Return only results with exact quoted phrases")
	searchCmd.Flags().Bool("include_usage", false, "Include credit usage information")
}
