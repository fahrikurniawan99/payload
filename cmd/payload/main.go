package main

import (
	"encoding/json"
	"fmt"
	"log"
	"os"

	"github.com/fahrikurniawan99/payload/internal/analyzer"
	"github.com/fahrikurniawan99/payload/internal/model"
	"github.com/fahrikurniawan99/payload/internal/scanner"
)

func main() {
	root := "."

	jsonOutput := false

	for _, arg := range os.Args[1:] {
		if arg == "--json" {
			jsonOutput = true
			continue
		}

		root = arg
	}

	project := analyzer.NewProject()

	if err := project.Scan(root); err != nil {
		log.Fatal(err)
	}

	s := scanner.New()

	endpoints, err := s.ScanDirectory(root)
	if err != nil {
		log.Fatal(err)
	}

	for i, endpoint := range endpoints {
		if fn, ok := project.Functions[endpoint.Handler]; ok {
			endpoint.HandlerFile = fn.File
		}

		endpoints[i] = analyzer.AnalyzeEndpoint(
			project,
			endpoint,
		)
	}

	if jsonOutput {
		data, err := json.MarshalIndent(
			endpoints,
			"",
			"  ",
		)
		if err != nil {
			log.Fatal(err)
		}

		fmt.Println(string(data))
		return
	}

	fmt.Println("Payload API Documentation")
	fmt.Println()

	for _, endpoint := range endpoints {
		handlerFile := "-"

		if fn, ok := project.Functions[endpoint.Handler]; ok {
			handlerFile = fn.File
		}

		fmt.Printf(
			"%-7s %-30s %-20s %s\n",
			endpoint.Method,
			endpoint.Path,
			endpoint.Handler,
			handlerFile,
		)

		if endpoint.Request != nil {
			fmt.Printf(
				"        Request: %s\n",
				endpoint.Request.Name,
			)

			printSchema(
				endpoint.Request,
				"          ",
			)
		}

		for _, response := range endpoint.Responses {
			fmt.Printf(
				"        Response: %d\n",
				response.StatusCode,
			)

			if response.Schema == nil {
				continue
			}

			fmt.Printf(
				"          Schema: %s\n",
				response.Schema.Name,
			)

			printSchema(
				response.Schema,
				"            ",
			)
		}
	}
}

func printSchema(schema *model.Schema, indent string) {
	if schema == nil {
		return
	}

	for _, property := range schema.Properties {
		fmt.Printf(
			"%s%-15s %-10s required=%v\n",
			indent,
			property.Name,
			property.Type,
			property.Required,
		)

		if property.Schema != nil {
			fmt.Printf(
				"%s  Schema: %s\n",
				indent,
				property.Schema.Name,
			)

			printSchema(
				property.Schema,
				indent+"    ",
			)
		}
	}
}
