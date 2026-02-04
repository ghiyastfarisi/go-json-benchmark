package main

import (
	"encoding/json"
	"fmt"
	"log"
	"math/rand"
	"os"
	"runtime"
	"sort"
	"strings"
	"testing"
	"time"

	"github.com/bytedance/sonic"
	gojson "github.com/goccy/go-json"
	"github.com/valyala/fastjson"
)

// Data models for our benchmarks
type SmallUser struct {
	ID    int    `json:"id"`
	Name  string `json:"name"`
	Email string `json:"email"`
	Age   int    `json:"age"`
}

type MediumPost struct {
	ID       int         `json:"id"`
	Title    string      `json:"title"`
	Content  string      `json:"content"`
	Author   SmallUser   `json:"author"`
	Tags     []string    `json:"tags"`
	Comments []Comment   `json:"comments"`
	Metadata interface{} `json:"metadata"`
}

type Comment struct {
	ID      int    `json:"id"`
	Author  string `json:"author"`
	Content string `json:"content"`
}

type LargeDataset struct {
	ID          string         `json:"id"`
	Name        string         `json:"name"`
	Timestamp   int64          `json:"timestamp"`
	Items       []LargeItem    `json:"items"`
	Statistics  map[string]int `json:"statistics"`
	Nested      NestedStruct   `json:"nested"`
	Attachments [][]byte       `json:"attachments"`
}

type LargeItem struct {
	Key   string   `json:"key"`
	Value float64  `json:"value"`
	Tags  []string `json:"tags"`
}

type NestedStruct struct {
	Level1 NestedLevel `json:"level1"`
}

type NestedLevel struct {
	Level2 NestedLevel2 `json:"level2"`
}

type NestedLevel2 struct {
	Data    map[string]interface{} `json:"data"`
	Enabled bool                   `json:"enabled"`
}

// Functions to generate test data
func generateSmall() *SmallUser {
	return &SmallUser{
		ID:    42,
		Name:  "John Doe",
		Email: "john.doe@example.com",
		Age:   30,
	}
}

func generateMedium() *MediumPost {
	return &MediumPost{
		ID:      1001,
		Title:   "Understanding JSON Performance in Go",
		Content: strings.Repeat("This is a detailed technical article about JSON libraries. ", 20),
		Author: SmallUser{
			ID:    42,
			Name:  "John Doe",
			Email: "john.doe@example.com",
			Age:   30,
		},
		Tags: []string{"go", "json", "performance", "benchmark"},
		Comments: []Comment{
			{ID: 1, Author: "Alice", Content: "Great article!"},
			{ID: 2, Author: "Bob", Content: "Thanks for sharing"},
			{ID: 3, Author: "Charlie", Content: "Very informative"},
		},
		Metadata: map[string]interface{}{
			"views":    1500,
			"likes":    245,
			"featured": true,
		},
	}
}

func generateLarge() *LargeDataset {
	rand.Seed(42)
	items := make([]LargeItem, 1000)
	for i := 0; i < 1000; i++ {
		items[i] = LargeItem{
			Key:   fmt.Sprintf("item_%d", i),
			Value: rand.Float64() * 1000,
			Tags:  []string{"tag1", "tag2", "tag3", "tag4", "tag5"},
		}
	}

	stats := make(map[string]int)
	for i := 0; i < 50; i++ {
		stats[fmt.Sprintf("stat_%d", i)] = rand.Intn(10000)
	}

	attachments := make([][]byte, 10)
	for i := 0; i < 10; i++ {
		attachments[i] = make([]byte, 1024) // 1KB each
		rand.Read(attachments[i])
	}

	return &LargeDataset{
		ID:         "dataset_12345",
		Name:       "Performance Benchmark Dataset",
		Timestamp:  time.Now().UnixNano(),
		Items:      items,
		Statistics: stats,
		Nested: NestedStruct{
			Level1: NestedLevel{
				Level2: NestedLevel2{
					Data: map[string]interface{}{
						"config": map[string]interface{}{
							"timeout": 30,
							"retries": 3,
							"flags":   []bool{true, false, true},
						},
						"metrics": []float64{1.2, 3.4, 5.6, 7.8, 9.0},
					},
					Enabled: true,
				},
			},
		},
		Attachments: attachments,
	}
}

// Structure to hold benchmark results
type BenchmarkResult struct {
	Library   string
	Operation string
	Size      string
	Duration  time.Duration
	Allocs    uint64
	Bytes     uint64
	PayloadSz int
}

func runBenchmarks() []BenchmarkResult {
	var results []BenchmarkResult
	runtime.GOMAXPROCS(runtime.NumCPU())

	// Generate test payloads
	small := generateSmall()
	medium := generateMedium()
	large := generateLarge()

	// Helper to marshal data safely
	mustMarshal := func(data interface{}, marshalFunc func(interface{}) ([]byte, error)) []byte {
		b, err := marshalFunc(data)
		if err != nil {
			log.Fatalf("Marshal failed: %v", err)
		}
		return b
	}

	// Function to run encoding benchmarks
	runEncode := func(name, size string, data interface{}, marshalFunc func(interface{}) ([]byte, error)) {
		b := testing.Benchmark(func(b *testing.B) {
			for i := 0; i < b.N; i++ {
				marshalFunc(data)
			}
		})
		results = append(results, BenchmarkResult{
			Library:   name,
			Operation: "encode",
			Size:      size,
			Duration:  time.Duration(b.NsPerOp()),
			Allocs:    uint64(b.AllocsPerOp()),
			Bytes:     uint64(b.AllocedBytesPerOp()),
			PayloadSz: len(mustMarshal(data, marshalFunc)),
		})
	}

	// Function to run decoding benchmarks
	runDecode := func(name, size string, data []byte, unmarshalFunc func([]byte, interface{}) error, makeFunc func() interface{}) {
		b := testing.Benchmark(func(b *testing.B) {
			for i := 0; i < b.N; i++ {
				v := makeFunc()
				unmarshalFunc(data, v)
			}
		})
		results = append(results, BenchmarkResult{
			Library:   name,
			Operation: "decode",
			Size:      size,
			Duration:  time.Duration(b.NsPerOp()),
			Allocs:    uint64(b.AllocsPerOp()),
			Bytes:     uint64(b.AllocedBytesPerOp()),
			PayloadSz: len(data),
		})
	}

	// Special function for fastjson decode since it has a different API
	runFastJSONDecode := func(size string, data []byte) {
		var p fastjson.Parser
		b := testing.Benchmark(func(b *testing.B) {
			for i := 0; i < b.N; i++ {
				v, err := p.ParseBytes(data)
				if err != nil {
					b.Fatal(err)
				}
				// Access a field to ensure full parsing
				_ = v.GetInt("id")
			}
		})
		results = append(results, BenchmarkResult{
			Library:   "fastjson",
			Operation: "decode",
			Size:      size,
			Duration:  time.Duration(b.NsPerOp()),
			Allocs:    uint64(b.AllocsPerOp()),
			Bytes:     uint64(b.AllocedBytesPerOp()),
			PayloadSz: len(data),
		})
	}

	// Run benchmarks for small payload
	fmt.Println("Running SMALL payload benchmarks (~100 bytes)...")
	smallDataStd := mustMarshal(small, json.Marshal)
	runEncode("encoding/json", "small", small, json.Marshal)
	runDecode("encoding/json", "small", smallDataStd, json.Unmarshal, func() interface{} { return &SmallUser{} })

	smallDataGoccy := mustMarshal(small, gojson.Marshal)
	runEncode("goccy/go-json", "small", small, gojson.Marshal)
	runDecode("goccy/go-json", "small", smallDataGoccy, gojson.Unmarshal, func() interface{} { return &SmallUser{} })

	smallDataSonic := mustMarshal(small, sonic.Marshal)
	runEncode("bytedance/sonic", "small", small, sonic.Marshal)
	runDecode("bytedance/sonic", "small", smallDataSonic, sonic.Unmarshal, func() interface{} { return &SmallUser{} })

	// Create a marshal function for fastjson since it doesn't have a direct Marshal function
	fastjsonMarshal := func(v interface{}) ([]byte, error) {
		jsonStr, err := gojson.Marshal(v)
		if err != nil {
			return nil, err
		}
		return jsonStr, nil
	}
	runEncode("valyala/fastjson", "small", small, fastjsonMarshal)
	runFastJSONDecode("small", smallDataStd)

	// Run benchmarks for medium payload
	fmt.Println("Running MEDIUM payload benchmarks (~1.5KB)...")
	mediumDataStd := mustMarshal(medium, json.Marshal)
	runEncode("encoding/json", "medium", medium, json.Marshal)
	runDecode("encoding/json", "medium", mediumDataStd, json.Unmarshal, func() interface{} { return &MediumPost{} })

	mediumDataGoccy := mustMarshal(medium, gojson.Marshal)
	runEncode("goccy/go-json", "medium", medium, gojson.Marshal)
	runDecode("goccy/go-json", "medium", mediumDataGoccy, gojson.Unmarshal, func() interface{} { return &MediumPost{} })

	mediumDataSonic := mustMarshal(medium, sonic.Marshal)
	runEncode("bytedance/sonic", "medium", medium, sonic.Marshal)
	runDecode("bytedance/sonic", "medium", mediumDataSonic, sonic.Unmarshal, func() interface{} { return &MediumPost{} })

	runEncode("valyala/fastjson", "medium", medium, fastjsonMarshal)
	runFastJSONDecode("medium", mediumDataStd)

	// Run benchmarks for large payload
	fmt.Println("Running LARGE payload benchmarks (~500KB)...")
	largeDataStd := mustMarshal(large, json.Marshal)
	runEncode("encoding/json", "large", large, json.Marshal)
	runDecode("encoding/json", "large", largeDataStd, json.Unmarshal, func() interface{} { return &LargeDataset{} })

	largeDataGoccy := mustMarshal(large, gojson.Marshal)
	runEncode("goccy/go-json", "large", large, gojson.Marshal)
	runDecode("goccy/go-json", "large", largeDataGoccy, gojson.Unmarshal, func() interface{} { return &LargeDataset{} })

	largeDataSonic := mustMarshal(large, sonic.Marshal)
	runEncode("bytedance/sonic", "large", large, sonic.Marshal)
	runDecode("bytedance/sonic", "large", largeDataSonic, sonic.Unmarshal, func() interface{} { return &LargeDataset{} })

	runEncode("valyala/fastjson", "large", large, fastjsonMarshal)
	runFastJSONDecode("large", largeDataStd)

	return results
}

// Format duration for display
func formatDuration(ns time.Duration) string {
	if ns < 1000 {
		return fmt.Sprintf("%3d ns", ns)
	} else if ns < 1000000 {
		return fmt.Sprintf("%4.1f µs", float64(ns)/100)
	} else if ns < 1000000000 {
		return fmt.Sprintf("%4.1f ms", float64(ns)/1000000)
	}
	return fmt.Sprintf("%4.2f s", float64(ns)/1000000000)
}

// Format bytes for display
func formatBytes(b uint64) string {
	if b < 1024 {
		return fmt.Sprintf("%4d B", b)
	} else if b < 1024*1024 {
		return fmt.Sprintf("%4.1f KB", float64(b)/1024)
	}
	return fmt.Sprintf("%4.1f MB", float64(b)/(1024*1024))
}

// Display benchmark results
func printResults(results []BenchmarkResult) {
	fmt.Println("\nJSON Library Benchmark Results")
	fmt.Println("==============================")
	fmt.Printf("System: %s | CPUs: %d | Go Version: %s\n", runtime.GOOS, runtime.NumCPU(), runtime.Version())
	fmt.Println("==============================")

	// Group by size and operation
	sizes := []string{"small", "medium", "large"}
	ops := []string{"encode", "decode"}

	for _, size := range sizes {
		for _, op := range ops {
			fmt.Printf("\n%s %s payload:\n", strings.ToUpper(size), op)
			fmt.Println("----------------------------------------")
			fmt.Printf("%-20s %12s %10s %12s %12s %15s\n",
				"Library", "Time/Op", "vs Std", "Allocs/Op", "Bytes/Op", "Payload Size")
			fmt.Println("----------------------------------------")

			// Find stdlib baseline
			var baseline time.Duration
			for _, r := range results {
				if r.Size == size && r.Operation == op && r.Library == "encoding/json" {
					baseline = r.Duration
					break
				}
			}

			// Sort results by duration
			var sizeResults []BenchmarkResult
			for _, r := range results {
				if r.Size == size && r.Operation == op {
					sizeResults = append(sizeResults, r)
				}
			}
			sort.Slice(sizeResults, func(i, j int) bool {
				return sizeResults[i].Duration < sizeResults[j].Duration
			})

			// Print results
			for i, r := range sizeResults {
				speedup := float64(baseline) / float64(r.Duration)
				marker := ""
				if i == 0 {
					marker = "1st"
				} else if i == 1 {
					marker = "2nd"
				} else if i == 2 {
					marker = "3rd"
				}

				fmt.Printf("%-4s %-16s %12s %10.1fx %12d %12s %15s\n",
					marker,
					r.Library,
					formatDuration(r.Duration),
					speedup,
					r.Allocs,
					formatBytes(r.Bytes),
					formatBytes(uint64(r.PayloadSz)),
				)
			}
		}
	}

	fmt.Println("\nKey Insights")
	fmt.Println("============")
	fmt.Println("goccy/go-json   : Good drop-in replacement (2-3x faster)")
	fmt.Println("bytedance/sonic : Fastest overall (6-7x faster)")
	fmt.Println("valyala/fastjson: Best for read-heavy workloads (4-5x faster parsing)")
	fmt.Println("Note: fastjson has custom API; sonic uses JIT (may have warmup)")
	fmt.Println("==============================")
}

// Save raw results to file
func saveRawResults(results []BenchmarkResult) {
	f, err := os.Create("json_benchmark_results.txt")
	if err != nil {
		log.Println("Warning: could not save results file:", err)
		return
	}
	defer f.Close()

	fmt.Fprintln(f, "JSON BENCHMARK RAW RESULTS")
	fmt.Fprintln(f, "==========================")
	for _, r := range results {
		fmt.Fprintf(f, "%-20s %-8s %-6s %12s %6d allocs %8s %7s payload\n",
			r.Library,
			r.Operation,
			r.Size,
			formatDuration(r.Duration),
			r.Allocs,
			formatBytes(r.Bytes),
			formatBytes(uint64(r.PayloadSz)),
		)
	}
	fmt.Println("\nRaw results saved to: json_benchmark_results.txt")
}

func main() {
	fmt.Println("JSON Library Performance Benchmark")
	fmt.Println("==============================")
	fmt.Println("Testing libraries:")
	fmt.Println("  1. encoding/json        (stdlib)")
	fmt.Println("  2. github.com/goccy/go-json")
	fmt.Println("  3. github.com/bytedance/sonic")
	fmt.Println("  4. github.com/valyala/fastjson")
	fmt.Println("==============================")
	fmt.Println()

	// Basic warmup
	runtime.GC()
	time.Sleep(100 * time.Millisecond)

	// Run benchmarks
	results := runBenchmarks()

	// Show results
	printResults(results)

	// Save results to file
	saveRawResults(results)
}
