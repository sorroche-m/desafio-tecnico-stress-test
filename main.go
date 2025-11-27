package main

import (
	"flag"
	"fmt"
	"net/http"
	"sync"
	"time"
)

type Report struct {
	TotalTime       time.Duration
	TotalRequests   int
	SuccessRequests int
	StatusCodes     map[int]int
	mu              sync.Mutex
}

func (r *Report) AddResult(statusCode int) {
	r.mu.Lock()
	defer r.mu.Unlock()

	r.StatusCodes[statusCode]++
	if statusCode == 200 {
		r.SuccessRequests++
	}
}

func (r *Report) Print() {
	fmt.Println("\n========================================")
	fmt.Println("         RELATÓRIO DE TESTE")
	fmt.Println("========================================")
	fmt.Printf("Tempo total gasto: %v\n", r.TotalTime)
	fmt.Printf("Total de requests: %d\n", r.TotalRequests)
	fmt.Printf("Requests com status 200: %d\n", r.SuccessRequests)
	fmt.Println("\nDistribuição de Status HTTP:")
	fmt.Println("----------------------------------------")

	for status, count := range r.StatusCodes {
		percentage := float64(count) / float64(r.TotalRequests) * 100
		fmt.Printf("  Status %d: %d (%.2f%%)\n", status, count, percentage)
	}
	fmt.Println("========================================\n")
}

func makeRequest(url string, client *http.Client) int {
	resp, err := client.Get(url)
	if err != nil {
		return 0
	}
	defer resp.Body.Close()
	return resp.StatusCode
}

func worker(id int, url string, jobs <-chan int, results chan<- int, wg *sync.WaitGroup, client *http.Client) {
	defer wg.Done()

	for range jobs {
		statusCode := makeRequest(url, client)
		results <- statusCode
	}
}

func runStressTest(url string, totalRequests int, concurrency int) *Report {
	report := &Report{
		TotalRequests: totalRequests,
		StatusCodes:   make(map[int]int),
	}

	client := &http.Client{
		Timeout: 30 * time.Second,
		Transport: &http.Transport{
			MaxIdleConns:        concurrency,
			MaxIdleConnsPerHost: concurrency,
			IdleConnTimeout:     90 * time.Second,
		},
	}

	// Canais para distribuição de trabalho
	jobs := make(chan int, totalRequests)
	results := make(chan int, totalRequests)

	var wg sync.WaitGroup
	fmt.Printf("\nIniciando teste com %d workers...\n", concurrency)

	for w := 1; w <= concurrency; w++ {
		wg.Add(1)
		go worker(w, url, jobs, results, &wg, client)
	}

	startTime := time.Now()
	go func() {
		for i := 1; i <= totalRequests; i++ {
			jobs <- i
		}
		close(jobs)
	}()

	// Aguarda conclusão dos workers
	go func() {
		wg.Wait()
		close(results)
	}()

	completed := 0
	for statusCode := range results {
		report.AddResult(statusCode)
		completed++

		if completed%10 == 0 || completed == totalRequests {
			progress := float64(completed) / float64(totalRequests) * 100
			fmt.Printf("\rProgresso: %d/%d (%.1f%%)", completed, totalRequests, progress)
		}
	}

	report.TotalTime = time.Since(startTime)
	fmt.Println()

	return report
}

func main() {

	url := flag.String("url", "", "URL do serviço a ser testado")
	requests := flag.Int("requests", 100, "Número total de requests")
	concurrency := flag.Int("concurrency", 10, "Número de chamadas simultâneas")

	flag.Parse()

	if *url == "" {
		fmt.Println("Erro: URL é obrigatória")
		fmt.Println("\nUso:")
		fmt.Println("  stress-test --url=<URL> --requests=<N> --concurrency=<N>")
		fmt.Println("\nExemplo:")
		fmt.Println("  stress-test --url=http://google.com --requests=1000 --concurrency=10")
		return
	}

	if *requests <= 0 {
		fmt.Println("Erro: Número de requests deve ser maior que 0")
		return
	}

	if *concurrency <= 0 || *concurrency > *requests {
		fmt.Println("Erro: Concorrência deve ser maior que 0 e menor ou igual ao número de requests")
		return
	}

	fmt.Println("========================================")
	fmt.Println("      CONFIGURAÇÃO DO TESTE")
	fmt.Println("========================================")
	fmt.Printf("URL: %s\n", *url)
	fmt.Printf("Total de Requests: %d\n", *requests)
	fmt.Printf("Concorrência: %d\n", *concurrency)
	fmt.Println("========================================")

	report := runStressTest(*url, *requests, *concurrency)

	report.Print()

	fmt.Println("Estatísticas Adicionais:")
	fmt.Printf("  Requests por segundo: %.2f\n", float64(report.TotalRequests)/report.TotalTime.Seconds())
	fmt.Printf("  Tempo médio por request: %v\n", report.TotalTime/time.Duration(report.TotalRequests))
	fmt.Printf("  Taxa de sucesso: %.2f%%\n", float64(report.SuccessRequests)/float64(report.TotalRequests)*100)
	fmt.Println()
}
