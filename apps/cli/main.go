package main

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"os"
	"strings"
	"time"

	"github.com/spf13/cobra"
)

var (
	apiURL  string
	apiKey  string
	jsonOut bool
	wait    bool
	follow  bool
)

func main() {
	root := &cobra.Command{Use: "edgevalidate"}
	root.PersistentFlags().StringVar(&apiURL, "api-url", envOr("EDGEPOINT_API_URL", "http://localhost:8080"), "EdgePoint API base URL")
	root.PersistentFlags().StringVar(&apiKey, "api-key", os.Getenv("EDGEPOINT_API_KEY"), "API key")
	root.PersistentFlags().BoolVar(&jsonOut, "json", false, "JSON output")
	root.PersistentFlags().BoolVar(&wait, "wait", false, "Wait until run reaches terminal status")
	root.PersistentFlags().BoolVar(&follow, "follow-logs", false, "After create/wait, stream new log lines")

	run := &cobra.Command{Use: "run", Short: "Create a validation run"}
	runHTTP := &cobra.Command{
		Use:   "http",
		Short: "HTTP probe run",
		RunE: func(cmd *cobra.Command, args []string) error {
			url, _ := cmd.Flags().GetString("url")
			method, _ := cmd.Flags().GetString("method")
			exp, _ := cmd.Flags().GetInt("expected-status")
			regions, _ := cmd.Flags().GetStringSlice("region")
			spec := map[string]any{
				"method": method, "url": url, "expected_status": exp,
			}
			return createRun("http_probe", spec, regions)
		},
	}
	runHTTP.Flags().String("url", "https://example.com", "Probe URL")
	runHTTP.Flags().String("method", "GET", "HTTP method")
	runHTTP.Flags().Int("expected-status", 200, "Expected status code")
	runHTTP.Flags().StringSlice("region", []string{"local-a"}, "Region slugs")

	runShell := &cobra.Command{
		Use:   "shell",
		Short: "Shell command run",
		RunE: func(cmd *cobra.Command, args []string) error {
			regions, _ := cmd.Flags().GetStringSlice("region")
			cmdArr, _ := cmd.Flags().GetStringSlice("command")
			if len(cmdArr) == 0 {
				cmdArr = []string{"sh", "-c", "echo hello"}
			}
			anyCmd := make([]any, len(cmdArr))
			for i := range cmdArr {
				anyCmd[i] = cmdArr[i]
			}
			spec := map[string]any{"command": anyCmd, "timeout": 300}
			return createRun("shell", spec, regions)
		},
	}
	runShell.Flags().StringSlice("command", nil, "Command argv (e.g. --command sh --command -c --command 'echo hi')")
	runShell.Flags().StringSlice("region", []string{"local-a"}, "Region slugs")

	run.AddCommand(runHTTP, runShell)

	runs := &cobra.Command{Use: "runs", Short: "Inspect runs"}
	runsList := &cobra.Command{
		Use:   "list",
		Short: "List runs",
		RunE: func(cmd *cobra.Command, args []string) error {
			b, err := apiGET("/v1/runs")
			if err != nil {
				return err
			}
			printRaw(b)
			return nil
		},
	}
	runsGet := &cobra.Command{
		Use:   "get [id]",
		Short: "Get one run",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			b, err := apiGET("/v1/runs/" + args[0])
			if err != nil {
				return err
			}
			printRaw(b)
			exitOnBadTerminal(b)
			return nil
		},
	}
	runsCancel := &cobra.Command{
		Use:   "cancel [id]",
		Short: "Cancel a run",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			b, err := apiPOST("/v1/runs/"+args[0]+"/cancel", nil)
			if err != nil {
				return err
			}
			printRaw(b)
			return nil
		},
	}
	runs.AddCommand(runsList, runsGet, runsCancel)

	logsCmd := &cobra.Command{
		Use:   "logs [run_id]",
		Short: "Fetch run logs",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			b, err := apiGET("/v1/runs/" + args[0] + "/logs?limit=2000")
			if err != nil {
				return err
			}
			printRaw(b)
			return nil
		},
	}

	artifacts := &cobra.Command{
		Use:   "artifacts",
		Short: "Artifacts",
	}
	artifactsList := &cobra.Command{
		Use:   "list [run_id]",
		Short: "List artifacts for a run",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			b, err := apiGET("/v1/runs/" + args[0] + "/artifacts")
			if err != nil {
				return err
			}
			printRaw(b)
			return nil
		},
	}
	artifacts.AddCommand(artifactsList)

	apiKeyCmd := &cobra.Command{
		Use:   "api-key",
		Short: "API keys",
	}
	apiKeyCreate := &cobra.Command{
		Use:   "create",
		Short: "Create API key",
		RunE: func(cmd *cobra.Command, args []string) error {
			name, _ := cmd.Flags().GetString("name")
			body, _ := json.Marshal(map[string]string{"name": name})
			b, err := apiPOST("/v1/api-keys", body)
			if err != nil {
				return err
			}
			printRaw(b)
			return nil
		},
	}
	apiKeyCreate.Flags().String("name", "cli", "Key name")
	apiKeyCmd.AddCommand(apiKeyCreate)

	root.AddCommand(run, runs, logsCmd, artifacts, apiKeyCmd)
	if err := root.Execute(); err != nil {
		os.Exit(1)
	}
}

func envOr(k, d string) string {
	if v := os.Getenv(k); v != "" {
		return v
	}
	return d
}

func createRun(jobType string, spec map[string]any, regions []string) error {
	payload := map[string]any{
		"job_type":         jobType,
		"spec":             spec,
		"regions":          regions,
		"timeout_seconds":  1800,
	}
	b, err := json.Marshal(payload)
	if err != nil {
		return err
	}
	raw, err := apiPOST("/v1/runs", b)
	if err != nil {
		return err
	}
	printRaw(raw)
	runID := parseRunID(raw)
	if runID == "" {
		return fmt.Errorf("could not parse run id from response")
	}
	fmt.Fprintf(os.Stderr, "run_id=%s\n", runID)
	if wait {
		if err := waitTerminal(runID); err != nil {
			return err
		}
		raw, err = apiGET("/v1/runs/" + runID)
		if err != nil {
			return err
		}
		exitOnBadTerminal(raw)
	}
	if follow && runID != "" {
		_ = tailLogs(runID)
	}
	return nil
}

func parseRunID(raw []byte) string {
	var top map[string]any
	if json.Unmarshal(raw, &top) != nil {
		return ""
	}
	r, ok := top["run"].(map[string]any)
	if !ok {
		return ""
	}
	switch id := r["id"].(type) {
	case string:
		return id
	default:
		// some encoders nest UUID
		b, _ := json.Marshal(r["id"])
		var s string
		if json.Unmarshal(b, &s) == nil {
			return s
		}
	}
	return ""
}

func waitTerminal(runID string) error {
	deadline := time.Now().Add(30 * time.Minute)
	for time.Now().Before(deadline) {
		raw, err := apiGET("/v1/runs/" + runID)
		if err != nil {
			return err
		}
		st := parseRunStatus(raw)
		if terminalRunStatus(st) {
			return nil
		}
		time.Sleep(time.Second)
	}
	return fmt.Errorf("timeout waiting for run")
}

func terminalRunStatus(s string) bool {
	switch s {
	case "passed", "failed", "timed_out", "canceled", "partial_failure":
		return true
	default:
		return false
	}
}

func parseRunStatus(raw []byte) string {
	var top map[string]any
	if json.Unmarshal(raw, &top) != nil {
		return ""
	}
	r, _ := top["run"].(map[string]any)
	st, _ := r["status"].(string)
	return st
}

func exitOnBadTerminal(raw []byte) {
	st := parseRunStatus(raw)
	switch st {
	case "failed", "timed_out", "partial_failure":
		os.Exit(2)
	}
}

func tailLogs(runID string) error {
	after := int64(0)
	for i := 0; i < 60; i++ {
		raw, err := apiGET(fmt.Sprintf("/v1/runs/%s/logs?after_seq=%d&limit=500", runID, after))
		if err != nil {
			return err
		}
		var chunks []map[string]any
		if json.Unmarshal(raw, &chunks) == nil {
			for _, c := range chunks {
				if s, ok := c["seq"].(float64); ok {
					if int64(s) > after {
						after = int64(s)
					}
				}
				stream, _ := c["stream"].(string)
				content, _ := c["content"].(string)
				fmt.Printf("[%s] %s", stream, content)
				if len(content) > 0 && content[len(content)-1] != '\n' {
					fmt.Println()
				}
			}
		}
		time.Sleep(time.Second)
	}
	return nil
}

func apiGET(path string) ([]byte, error) {
	return doAPI(http.MethodGet, path, nil)
}

func apiPOST(path string, body []byte) ([]byte, error) {
	return doAPI(http.MethodPost, path, body)
}

func doAPI(method, path string, body []byte) ([]byte, error) {
	if apiKey == "" {
		return nil, fmt.Errorf("api-key required (flag or EDGEPOINT_API_KEY)")
	}
	u := strings.TrimSuffix(apiURL, "/") + path
	var rdr io.Reader
	if body != nil {
		rdr = bytes.NewReader(body)
	}
	req, err := http.NewRequest(method, u, rdr)
	if err != nil {
		return nil, err
	}
	req.Header.Set("Authorization", "Bearer "+apiKey)
	if body != nil {
		req.Header.Set("Content-Type", "application/json")
	}
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	raw, _ := io.ReadAll(resp.Body)
	if resp.StatusCode >= 400 {
		return raw, fmt.Errorf("%s: %s", resp.Status, string(raw))
	}
	return raw, nil
}

func printRaw(b []byte) {
	if jsonOut {
		var v any
		if json.Unmarshal(b, &v) == nil {
			out, _ := json.MarshalIndent(v, "", "  ")
			fmt.Println(string(out))
			return
		}
	}
	fmt.Println(string(b))
}
