package main

import (
	"flag"
	"fmt"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"sort"
	"time"

	"github.com/go-echarts/go-echarts/v2/charts"
	"github.com/go-echarts/go-echarts/v2/opts"
)

// config holds parameters  for load test
type Config struct {
	url         string
	requests    int
	concurrency int
}

// job represents a single HTTP request task
type Job struct {
	ID  int
	Url string
}

// result represents the outcome of one job
type Result struct {
	JobID      int
	WorkerID   int
	StatusCode int
	Duration   time.Duration
	TimeStamp  time.Time
	Error      error
}

func main() {
	url := flag.String("url", "", "Target URL for load testing")
	requests := flag.Int("n", 100, "Total number of requests to perform")
	concurrency := flag.Int("c", 10, "Number of concurrent workers")

	flag.Parse()

	if *url == "" {
		fmt.Println("Error: URL is required")
		flag.Usage()
		os.Exit(1)
	}

	config := Config{
		url:         *url,
		requests:    *requests,
		concurrency: *concurrency,
	}
	fmt.Printf("Starting load test on %s\n", config.url)
	fmt.Printf("Total Requests: %d | Workers: %d\n", config.requests, config.concurrency)

	// channels : the pipe where data flows
	jobs := make(chan Job, config.requests)
	results := make(chan Result, config.requests)

	// start the timer
	startTime := time.Now()

	// spawn the workers : these are the chefs working in the kitchen
	for w := 1; w <= config.concurrency; w++ {
		go worker(w, jobs, results)
	}

	// send the jobs : these are the orders coming into the kitchen
	go func() {
		for j := 1; j <= config.requests; j++ {
			jobs <- Job{ID: j, Url: config.url}
		}
		close(jobs)
	}()

	// collect and aggregate results
	var allResults []Result
	var durations []time.Duration
	successCount, failCount := 0, 0

	// progress bar visual
	fmt.Print("Progress: ")
	step := config.requests / 10
	if step == 0 {
		step = 1
	}

	for a := 1; a <= config.requests; a++ {
		res := <-results
		allResults = append(allResults, res)
		durations = append(durations, res.Duration)
		if res.Error != nil || res.StatusCode >= 500 {
			failCount++
		} else {
			successCount++
		}
		if a%step == 0 {
			fmt.Print("█")
		}
	}

	fmt.Println()

	// calculate percentiles
	totalTime := time.Since(startTime)
	printStats(durations, successCount, failCount, totalTime)

	// generate the Graph
	fmt.Println("\n Generating HTML Graph...")
	htmlFile := "report.html"
	generateGraph(allResults, htmlFile)
	absPath, err := filepath.Abs(htmlFile)
	if err != nil {
		fmt.Printf("Could not resolve path: %v\n", err)
	} else {
		fmt.Printf("Report Link: file://%s\n", absPath)
	}
	fmt.Println("Opening report in browser...")
	if err := openBrowser(htmlFile); err != nil {
		fmt.Printf("Failed to open browser: %v\n", err)
	}
}

// worker is the function that runs inside the goroutine
func worker(id int, jobs <-chan Job, results chan<- Result) {
	// range jobs will continuously listen on the jobs channel until it's closed
	for job := range jobs {
		start := time.Now()

		// perform the HTTP request
		resp, err := http.Get(job.Url)

		duration := time.Since(start)

		// create the result struct
		output := Result{
			JobID:     job.ID,
			WorkerID:  id,
			Duration:  duration,
			TimeStamp: start,
		}
		if err != nil {
			output.Error = err
		} else {
			output.StatusCode = resp.StatusCode
			resp.Body.Close()
		}
		results <- output
	}
}

func printStats(durations []time.Duration, successCount int, failCount int, totalTime time.Duration) {
	sort.Slice(durations, func(i, j int) bool {
		return durations[i] < durations[j]
	})
	avg := time.Duration(0)
	for _, d := range durations {
		avg += d
	}
	if len(durations) > 0 {
		avg = avg / time.Duration(len(durations))
	}
	p99Index := int(float64(len(durations)) * 0.99)
	if p99Index >= len(durations) {
		p99Index = len(durations) - 1
	}
	fmt.Printf("\nTotal Time: %v\n", totalTime)
	fmt.Printf("Success: %d | Fail: %d\n", successCount, failCount)
	fmt.Printf("Avg Latency: %v | P99: %v\n", avg, durations[p99Index])
}

func generateGraph(results []Result, filename string) {
	// create a new Line Chart
	line := charts.NewLine()
	line.SetGlobalOptions(
		charts.WithTitleOpts(opts.Title{Title: "Load Test Latency"}),
		charts.WithTooltipOpts(opts.Tooltip{Show: opts.Bool(true), Trigger: "axis"}),
		charts.WithXAxisOpts(opts.XAxis{Name: "Request ID"}),
		charts.WithYAxisOpts(opts.YAxis{Name: "Latency (ms)"}),
	)

	// prepare X and Y axis data
	var xData []int
	var yData []opts.LineData

	// sort results by ID so the graph is chronological
	sort.Slice(results, func(i, j int) bool {
		return results[i].JobID < results[j].JobID
	})

	for _, res := range results {
		xData = append(xData, res.JobID)
		// convert duration to Milliseconds for the graph
		yData = append(yData, opts.LineData{Value: res.Duration.Milliseconds()})
	}

	line.SetXAxis(xData).AddSeries("Response Time (ms)", yData)

	// save to file
	f, _ := os.Create("report.html")
	line.Render(f)
}

// openBrowser opens the specified URL/File
func openBrowser(url string) error {
	var cmd *exec.Cmd

	switch runtime.GOOS {
	case "linux":
		cmd = exec.Command("xdg-open", url)
	case "windows":
		cmd = exec.Command("cmd", "/c", "start", url)
	case "darwin":
		cmd = exec.Command("open", url)
	default:
		return fmt.Errorf("unsupported platform")
	}

	return cmd.Start()
}
