package cmd

import (
	"encoding/json"
	"fmt"
	"time"

	"github.com/spf13/cobra"
)

var researchCmd = &cobra.Command{
	Use:   "research",
	Short: "Run a research task",
	Long:  "Submit a research task to the Tavily Research API for in-depth analysis.",
	RunE: func(cmd *cobra.Command, args []string) error {
		c, err := newClient()
		if err != nil {
			return err
		}

		body := map[string]any{}

		input, _ := cmd.Flags().GetString("input")
		body["input"] = input

		if v, _ := cmd.Flags().GetString("model"); v != "" {
			body["model"] = v
		}
		if v, _ := cmd.Flags().GetString("citation_format"); v != "" {
			body["citation_format"] = v
		}
		if v, _ := cmd.Flags().GetString("output_schema"); v != "" {
			var schema map[string]any
			if err := json.Unmarshal([]byte(v), &schema); err != nil {
				return fmt.Errorf("invalid output_schema JSON: %w", err)
			}
			body["output_schema"] = schema
		}

		wait, _ := cmd.Flags().GetBool("wait")

		resp, err := c.Post("/research", body)
		if err != nil {
			return err
		}

		if !wait {
			printJSON(resp)
			return nil
		}

		var result struct {
			RequestID string `json:"request_id"`
			Status    string `json:"status"`
		}
		if err := json.Unmarshal(resp, &result); err != nil {
			return fmt.Errorf("failed to parse response: %w", err)
		}

		interval, _ := cmd.Flags().GetInt("poll_interval")
		if interval <= 0 {
			interval = 5
		}

		for result.Status != "completed" && result.Status != "failed" {
			time.Sleep(time.Duration(interval) * time.Second)

			resp, err = c.Get("/research/" + result.RequestID)
			if err != nil {
				return err
			}

			if err := json.Unmarshal(resp, &result); err != nil {
				return fmt.Errorf("failed to parse response: %w", err)
			}
		}

		printJSON(resp)
		return nil
	},
}

var researchGetCmd = &cobra.Command{
	Use:   "research-get",
	Short: "Get research task results",
	Long:  "Retrieve the status and results of a research task by its request ID.",
	RunE: func(cmd *cobra.Command, args []string) error {
		c, err := newClient()
		if err != nil {
			return err
		}

		requestID, _ := cmd.Flags().GetString("request_id")

		resp, err := c.Get("/research/" + requestID)
		if err != nil {
			return err
		}

		printJSON(resp)
		return nil
	},
}

func init() {
	rootCmd.AddCommand(researchCmd)
	rootCmd.AddCommand(researchGetCmd)

	researchCmd.Flags().String("input", "", "The research task or question to investigate (required)")
	researchCmd.MarkFlagRequired("input")
	researchCmd.Flags().String("model", "", "Model to use: mini, pro, or auto")
	researchCmd.Flags().String("citation_format", "", "Citation format: numbered, mla, apa, or chicago")
	researchCmd.Flags().String("output_schema", "", "JSON Schema for structured output")
	researchCmd.Flags().Bool("wait", false, "Wait for the research task to complete and return results")
	researchCmd.Flags().Int("poll_interval", 5, "Polling interval in seconds when using --wait")

	researchGetCmd.Flags().String("request_id", "", "The research task request ID (required)")
	researchGetCmd.MarkFlagRequired("request_id")
}
