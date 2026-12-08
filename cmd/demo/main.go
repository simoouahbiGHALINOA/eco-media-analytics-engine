package main

import (
	"fmt"
	"log"

	"github.com/simoouahbiGHALINOA/eco-media-analytics-engine/internal/analyticsengine"
)

func main() {
	result, err := analyticsengine.Execute([]analyticsengine.Command{
		{ID: "primary", Action: "publication", Priority: 5},
		{ID: "secondary", Action: "publication", Priority: 2},
	})
	if err != nil {
		log.Fatal(err)
	}
	fmt.Printf("Media production: %v\n", result.Accepted)
}
