package main

import (
	"encoding/json"
	"flag"
	"fmt"
	"io/ioutil"
	"net/http"
	"os"
	"text/tabwriter"
	"time"
)

const (
	defaultAPIEndpoint = "http://127.0.0.1:9090/api/v1"
)

type Command struct {
	Name        string
	Description string
	Handler     func([]string)
}

var commands []Command

func init() {
	commands = []Command{
		{"status", "Show daemon status and statistics", statusCmd},
		{"health", "Check daemon health", healthCmd},
		{"metrics", "Show telemetry metrics", metricsCmd},
		{"watch", "Watch real-time daemon activity", watchCmd},
		{"ai-stats", "Show AI inference statistics", aiStatsCmd},
		{"help", "Show this help message", helpCmd},
	}
}

func main() {
	if len(os.Args) < 2 {
		helpCmd(nil)
		os.Exit(1)
	}

	cmdName := os.Args[1]
	for _, cmd := range commands {
		if cmd.Name == cmdName {
			cmd.Handler(os.Args[2:])
			return
		}
	}

	fmt.Printf("Unknown command: %s\n", cmdName)
	helpCmd(nil)
	os.Exit(1)
}

func helpCmd(args []string) {
	fmt.Println("Aether Control - CLI for Aether daemon management")
	fmt.Println("\nUsage: aetherctl <command> [options]")
	fmt.Println("\nCommands:")
	
	w := tabwriter.NewWriter(os.Stdout, 0, 0, 2, ' ', 0)
	for _, cmd := range commands {
		fmt.Fprintf(w, "  %s\t%s\n", cmd.Name, cmd.Description)
	}
	w.Flush()
}

func statusCmd(args []string) {
	resp, err := http.Get(defaultAPIEndpoint + "/status")
	if err != nil {
		fmt.Printf("Error connecting to daemon: %v\n", err)
		os.Exit(1)
	}
	defer resp.Body.Close()

	body, err := ioutil.ReadAll(resp.Body)
	if err != nil {
		fmt.Printf("Error reading response: %v\n", err)
		os.Exit(1)
	}

	var status map[string]interface{}
	if err := json.Unmarshal(body, &status); err != nil {
		fmt.Printf("Error parsing response: %v\n", err)
		os.Exit(1)
	}

	fmt.Println("=== Aether Daemon Status ===")
	fmt.Printf("State: %v\n", status["state"])
	fmt.Printf("Uptime: %v\n", status["uptime"])
	
	if components, ok := status["components"].(map[string]interface{}); ok {
		fmt.Println("\n=== Components ===")
		for name, state := range components {
			fmt.Printf("%s: %v\n", name, state)
		}
	}
	
	if telemetry, ok := status["telemetry"].(map[string]interface{}); ok {
		fmt.Println("\n=== Telemetry ===")
		fmt.Printf("Events processed: %.0f\n", telemetry["events_processed"])
		fmt.Printf("Current memory usage: %.1f%%\n", telemetry["memory_used_percent"])
		fmt.Printf("Active eBPF programs: %.0f\n", telemetry["active_programs"])
	}
	
	if ai, ok := status["ai"].(map[string]interface{}); ok {
		fmt.Println("\n=== AI Analysis ===")
		fmt.Printf("Inference requests: %.0f\n", ai["total_requests"])
		fmt.Printf("Last analysis: %v\n", ai["last_analysis"])
		fmt.Printf("Decisions made: %.0f\n", ai["total_decisions"])
		fmt.Printf("Current recommendation: %v\n", ai["current_recommendation"])
	}
}

func healthCmd(args []string) {
	resp, err := http.Get(defaultAPIEndpoint + "/health")
	if err != nil {
		fmt.Printf("❌ Daemon is not responding: %v\n", err)
		os.Exit(1)
	}
	defer resp.Body.Close()

	if resp.StatusCode == http.StatusOK {
		fmt.Println("✅ Daemon is healthy")
	} else {
		fmt.Printf("⚠️  Daemon returned status: %d\n", resp.StatusCode)
		os.Exit(1)
	}
}

func metricsCmd(args []string) {
	resp, err := http.Get(defaultAPIEndpoint + "/metrics")
	if err != nil {
		fmt.Printf("Error: %v\n", err)
		os.Exit(1)
	}
	defer resp.Body.Close()

	body, _ := ioutil.ReadAll(resp.Body)
	
	var metrics map[string]interface{}
	if err := json.Unmarshal(body, &metrics); err != nil {
		fmt.Printf("Error parsing metrics: %v\n", err)
		os.Exit(1)
	}

	fmt.Println("=== System Metrics ===")
	printMetrics(metrics, "")
}

func printMetrics(m map[string]interface{}, indent string) {
	for k, v := range m {
		switch val := v.(type) {
		case map[string]interface{}:
			fmt.Printf("%s%s:\n", indent, k)
			printMetrics(val, indent+"  ")
		default:
			fmt.Printf("%s%s: %v\n", indent, k, v)
		}
	}
}

func watchCmd(args []string) {
	interval := flag.Int("interval", 2, "Update interval in seconds")
	flag.CommandLine.Parse(args)

	fmt.Println("Watching Aether daemon activity... (Press Ctrl+C to stop)")
	
	for {
		// Clear screen
		fmt.Print("\033[H\033[2J")
		
		// Get status
		resp, err := http.Get(defaultAPIEndpoint + "/status")
		if err != nil {
			fmt.Printf("Error: %v\n", err)
		} else {
			body, _ := ioutil.ReadAll(resp.Body)
			resp.Body.Close()
			
			var status map[string]interface{}
			json.Unmarshal(body, &status)
			
			fmt.Printf("[%s] Aether Daemon Monitor\n", time.Now().Format("15:04:05"))
			fmt.Println("=" + string(make([]byte, 50)))
			
			if telemetry, ok := status["telemetry"].(map[string]interface{}); ok {
				fmt.Printf("Memory: %.1f%% | Events: %.0f | eBPF Programs: %.0f\n",
					telemetry["memory_used_percent"],
					telemetry["events_processed"],
					telemetry["active_programs"])
			}
			
			if ai, ok := status["ai"].(map[string]interface{}); ok {
				fmt.Printf("AI Requests: %.0f | Decisions: %.0f | Last: %v\n",
					ai["total_requests"],
					ai["total_decisions"],
					ai["last_analysis"])
				fmt.Printf("Current Recommendation: %v\n", ai["current_recommendation"])
			}
			
			// Show recent events
			if events, ok := status["recent_events"].([]interface{}); ok {
				fmt.Println("\nRecent Events:")
				for i, event := range events {
					if i >= 5 {
						break
					}
					fmt.Printf("  - %v\n", event)
				}
			}
		}
		
		time.Sleep(time.Duration(*interval) * time.Second)
	}
}

func aiStatsCmd(args []string) {
	resp, err := http.Get(defaultAPIEndpoint + "/ai/stats")
	if err != nil {
		fmt.Printf("Error: %v\n", err)
		os.Exit(1)
	}
	defer resp.Body.Close()

	body, _ := ioutil.ReadAll(resp.Body)
	
	var stats map[string]interface{}
	if err := json.Unmarshal(body, &stats); err != nil {
		fmt.Printf("Error parsing stats: %v\n", err)
		os.Exit(1)
	}

	fmt.Println("=== AI Inference Statistics ===")
	fmt.Printf("Total Requests: %.0f\n", stats["total_requests"])
	fmt.Printf("Successful: %.0f\n", stats["successful"])
	fmt.Printf("Failed: %.0f\n", stats["failed"])
	fmt.Printf("Average Response Time: %.2fs\n", stats["avg_response_time"])
	fmt.Printf("Last Request: %v\n", stats["last_request_time"])
	
	if history, ok := stats["decision_history"].([]interface{}); ok {
		fmt.Println("\n=== Recent Decisions ===")
		for i, decision := range history {
			if i >= 10 {
				break
			}
			fmt.Printf("%d. %v\n", i+1, decision)
		}
	}
}