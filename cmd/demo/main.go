package main

import (
	"fmt"
	"log"

	"github.com/simoouahbiGHALINOA/eco-utilities-command-center/internal/commandcenter"
)

func main() {
	result, err := commandcenter.Execute([]commandcenter.Command{
		{ID: "primary", Action: "utility-reading", Priority: 5},
		{ID: "secondary", Action: "utility-reading", Priority: 2},
	})
	if err != nil {
		log.Fatal(err)
	}
	fmt.Printf("Utility operations: %v\n", result.Accepted)
}
