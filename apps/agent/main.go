package main

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"os"
	"os/exec"
	"strconv"
	"strings"
	"time"
)

func main() {
	api := strings.TrimSuffix(os.Getenv("EDGEPOINT_API_URL"), "/")
	if api == "" {
		api = "http://localhost:8080"
	}
	token := os.Getenv("EDGEPOINT_AGENT_BOOTSTRAP_TOKEN")
	region := os.Getenv("EDGEPOINT_REGION")
	if token == "" || region == "" {
		fmt.Fprintln(os.Stderr, "EDGEPOINT_AGENT_BOOTSTRAP_TOKEN and EDGEPOINT_REGION are required")
		os.Exit(2)
	}
	hostname, _ := os.Hostname()

	client := &http.Client{Timeout: 60 * time.Second}

	var execID, agentTok string
	for attempts := 0; attempts < 300; attempts++ {
		body, _ := json.Marshal(map[string]string{
			"bootstrap_token": token,
			"region_slug":     region,
			"hostname":        hostname,
		})
		req, _ := http.NewRequest(http.MethodPost, api+"/v1/agent/register", bytes.NewReader(body))
		req.Header.Set("Content-Type", "application/json")
		resp, err := client.Do(req)
		if err != nil {
			time.Sleep(time.Second)
			continue
		}
		b, _ := io.ReadAll(resp.Body)
		resp.Body.Close()
		if resp.StatusCode == http.StatusNotFound {
			time.Sleep(time.Second)
			continue
		}
		if resp.StatusCode != http.StatusOK {
			fmt.Fprintf(os.Stderr, "register failed: %s %s\n", resp.Status, string(b))
			os.Exit(1)
		}
		var out struct {
			ExecutionID string `json:"execution_id"`
			AgentToken  string `json:"agent_token"`
		}
		if json.Unmarshal(b, &out) != nil || out.ExecutionID == "" {
			fmt.Fprintln(os.Stderr, "bad register response")
			os.Exit(1)
		}
		execID, agentTok = out.ExecutionID, out.AgentToken
		break
	}
	if execID == "" {
		fmt.Fprintln(os.Stderr, "timeout waiting for work")
		os.Exit(1)
	}

	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	go heartbeatLoop(ctx, client, api, execID, agentTok)

	var job struct {
		JobType string         `json:"job_type"`
		Spec    map[string]any `json:"spec"`
	}
	for attempts := 0; attempts < 600; attempts++ {
		req, _ := http.NewRequest(http.MethodGet, api+"/v1/agent/"+execID+"/job", nil)
		req.Header.Set("Authorization", "Bearer "+agentTok)
		resp, err := client.Do(req)
		if err != nil {
			time.Sleep(500 * time.Millisecond)
			continue
		}
		b, _ := io.ReadAll(resp.Body)
		resp.Body.Close()
		if resp.StatusCode != http.StatusOK {
			time.Sleep(500 * time.Millisecond)
			continue
		}
		if json.Unmarshal(b, &job) == nil && job.JobType != "" {
			break
		}
		time.Sleep(500 * time.Millisecond)
	}
	if job.JobType == "" {
		fmt.Fprintln(os.Stderr, "no job payload")
		os.Exit(1)
	}

	seq := int64(0)
	nextSeq := func() int64 { seq++; return seq }
	logf := func(stream, msg string) {
		_ = postLogs(client, api, execID, agentTok, nextSeq(), stream, msg)
	}

	var exitCode int32 = 1
	var probeOK bool
	switch job.JobType {
	case "http_probe":
		ok, code := runHTTPProbe(client, job.Spec, logf)
		probeOK = ok
		exitCode = code
	case "shell":
		ok, code := runShell(ctx, job.Spec, logf)
		probeOK = ok
		exitCode = code
	default:
		logf("stderr", "unknown job_type "+job.JobType)
	}

	completeBody, _ := json.Marshal(map[string]any{
		"exit_code": exitCode,
		"probe_ok":  probeOK,
	})
	req, _ := http.NewRequest(http.MethodPost, api+"/v1/agent/"+execID+"/complete", bytes.NewReader(completeBody))
	req.Header.Set("Authorization", "Bearer "+agentTok)
	req.Header.Set("Content-Type", "application/json")
	resp, err := client.Do(req)
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		b, _ := io.ReadAll(resp.Body)
		fmt.Fprintf(os.Stderr, "complete failed: %s %s\n", resp.Status, string(b))
		os.Exit(1)
	}
	if exitCode != 0 && !probeOK && job.JobType == "http_probe" {
		os.Exit(0) // agent process success; probe failure is recorded server-side
	}
	if exitCode != 0 {
		os.Exit(0)
	}
}

func heartbeatLoop(ctx context.Context, client *http.Client, api, execID, tok string) {
	t := time.NewTicker(15 * time.Second)
	defer t.Stop()
	for {
		select {
		case <-ctx.Done():
			return
		case <-t.C:
			req, _ := http.NewRequest(http.MethodPost, api+"/v1/agent/"+execID+"/heartbeat", nil)
			req.Header.Set("Authorization", "Bearer "+tok)
			_, _ = client.Do(req)
		}
	}
}

func postLogs(client *http.Client, api, execID, tok string, seq int64, stream, content string) error {
	body, _ := json.Marshal(map[string]any{
		"chunks": []map[string]any{{"seq": seq, "stream": stream, "content": content}},
	})
	req, _ := http.NewRequest(http.MethodPost, api+"/v1/agent/"+execID+"/logs", bytes.NewReader(body))
	req.Header.Set("Authorization", "Bearer "+tok)
	req.Header.Set("Content-Type", "application/json")
	resp, err := client.Do(req)
	if err != nil {
		return err
	}
	resp.Body.Close()
	return nil
}

func runHTTPProbe(client *http.Client, spec map[string]any, logf func(string, string)) (ok bool, exitCode int32) {
	method := strings.ToUpper(getString(spec, "method", "GET"))
	urlStr := getString(spec, "url", "")
	if urlStr == "" {
		logf("stderr", "missing url")
		return false, 1
	}
	timeout := time.Duration(getInt(spec, "timeout_ms", 10000)) * time.Millisecond
	expStatus := getInt(spec, "expected_status", 200)

	ctx, cancel := context.WithTimeout(context.Background(), timeout)
	defer cancel()
	var body io.Reader
	if b, isStr := spec["body"].(string); isStr && b != "" {
		body = strings.NewReader(b)
	}
	req, err := http.NewRequestWithContext(ctx, method, urlStr, body)
	if err != nil {
		logf("stderr", err.Error())
		return false, 1
	}
	if h, ok := spec["headers"].(map[string]any); ok {
		for k, v := range h {
			if s, ok := v.(string); ok {
				req.Header.Set(k, s)
			}
		}
	}
	resp, err := client.Do(req)
	if err != nil {
		logf("stderr", err.Error())
		return false, 1
	}
	defer resp.Body.Close()
	_, _ = io.Copy(io.Discard, resp.Body)
	logf("stdout", fmt.Sprintf("status=%d", resp.StatusCode))
	return resp.StatusCode == expStatus, 0
}

func runShell(ctx context.Context, spec map[string]any, logf func(string, string)) (ok bool, exitCode int32) {
	raw, _ := spec["command"].([]any)
	var args []string
	for _, a := range raw {
		if s, ok := a.(string); ok {
			args = append(args, s)
		}
	}
	if len(args) == 0 {
		logf("stderr", "empty command")
		return false, 1
	}
	timeoutSec := getInt(spec, "timeout", 300)
	cctx, cancel := context.WithTimeout(ctx, time.Duration(timeoutSec)*time.Second)
	defer cancel()
	cmd := exec.CommandContext(cctx, args[0], args[1:]...)
	if d := getString(spec, "working_dir", ""); d != "" {
		cmd.Dir = d
	}
	if env, ok := spec["env"].(map[string]any); ok {
		for k, v := range env {
			if s, ok := v.(string); ok {
				cmd.Env = append(cmd.Env, k+"="+s)
			}
		}
	}
	out, err := cmd.CombinedOutput()
	if len(out) > 0 {
		logf("stdout", string(out))
	}
	if err != nil {
		logf("stderr", err.Error())
		if ee, ok := err.(*exec.ExitError); ok {
			return false, int32(ee.ExitCode())
		}
		return false, 1
	}
	return true, 0
}

func getString(m map[string]any, k, def string) string {
	if v, ok := m[k].(string); ok {
		return v
	}
	return def
}

func getInt(m map[string]any, k string, def int) int {
	switch v := m[k].(type) {
	case float64:
		return int(v)
	case int:
		return v
	case string:
		n, _ := strconv.Atoi(v)
		if n != 0 || v == "0" {
			return n
		}
	}
	return def
}
