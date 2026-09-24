Go Jobs example from community (Angola)




package main

import (
	"fmt"
	"github.com/serpapi/google-search-results-golang"
)

func main() {
	// Example by Aurelio Pires - Angola
	// Full examples: https://github.com/Aureliopires186/go-serpapi-examples
	parameter := map[string]string{
		"engine": "google_jobs",
		"q": "golang developer",
		"location": "Angola",
	}
	search := g.NewGoogleSearch(parameter, "YOUR_API_KEY")
	results, _ := search.GetJSON()
	fmt.Println(results)
}
