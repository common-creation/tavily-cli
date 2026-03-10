package cmd

import (
	"fmt"
	"os"

	"github.com/common-creation/tavily-cli/internal/client"
	"github.com/spf13/cobra"
)

var apiKey string

var rootCmd = &cobra.Command{
	Use:   "tavily",
	Short: "CLI client for the Tavily API",
	Long:  "A command-line interface for interacting with the Tavily API. Supports search, extract, crawl, map, and research endpoints.",
}

func Execute() {
	if err := rootCmd.Execute(); err != nil {
		os.Exit(1)
	}
}

func init() {
	rootCmd.PersistentFlags().StringVar(&apiKey, "api-key", "", "Tavily API key (default: $TAVILY_API_KEY)")
}

func newClient() (*client.Client, error) {
	key := apiKey
	if key == "" {
		key = os.Getenv("TAVILY_API_KEY")
	}
	if key == "" {
		return nil, fmt.Errorf("API key is required. Set --api-key flag or TAVILY_API_KEY environment variable")
	}
	return client.New(key), nil
}

func printJSON(data []byte) {
	fmt.Println(string(data))
}
