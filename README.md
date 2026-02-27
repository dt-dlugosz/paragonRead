# paragonRead

A Go package for processing receipt images and extracting structured data using OpenAI's LLM capabilities.

## Overview

`paragonRead` uses a two-step processing pipeline to convert images of receipts into structured JSON data:

1.  **OCR & Layout Preservation**: The image is sent to OpenAI (default: `gpt-5-mini`) to transcribe all text into a layout-preserving Markdown format.
2.  **Data Extraction**: The Markdown text is then processed by a second LLM call to extract specific fields into a structured JSON format.

## Features

-   **Multimodal Support**: Handles image inputs directly via OpenAI's vision capabilities.
-   **Layout Preservation**: Uses specialized prompts to ensure the OCR step maintains the original receipt structure for better extraction accuracy.
-   **Structured Output**: Returns data in a well-defined Go struct and prints formatted JSON to the console.
-   **Environment-based Configuration**: Easy setup using environment variables for API keys.

## Installation

```bash
go get github.com/sashabaranov/go-openai
```

## Configuration

The package requires an OpenAI API key set in your environment:

```bash
export OPENAI_API_KEY='your-api-key-here'
```

## Usage

### Basic Example

```go
package main

import (
	"context"
	"fmt"
	"log"
	"os"
	"paragonRead/processor"
)

func main() {
	// Read an image file
	imageData, err := os.ReadFile("receipt.jpg")
	if err != nil {
		log.Fatal(err)
	}

	// Process the image
	receipt, err := processor.ProcessImage(context.Background(), imageData)
	if err != nil {
		log.Fatal(err)
	}

	// Access structured data
	fmt.Printf("Shop: %s\n", receipt.ShopName)
	fmt.Printf("Total: %.2f\n", receipt.TotalPayed)
}
```

## Data Structures

### ReceiptData

| Field | Type | Description |
| :--- | :--- | :--- |
| `ShopName` | `string` | Name of the store |
| `StoreLocation` | `string` | Address or location of the store |
| `Date` | `string` | Date of purchase |
| `Time` | `string` | Time of purchase |
| `TotalPayed` | `float64` | Total amount paid |
| `TotalSavings` | `float64` | Total savings/discounts |
| `Items` | `[]ReceiptItem` | List of purchased items |
| `TotalNumberOfItems` | `int` | Total count of items |

### ReceiptItem

| Field | Type | Description |
| :--- | :--- | :--- |
| `Name` | `string` | Item description |
| `Quantity` | `int` | Number of units |
| `Price` | `float64` | Total price for the line |
| `PricePerItem` | `float64` | Unit price |
| `Savings` | `float64` | Savings for this item |

## Project Structure

-   `processor/processor.go`: Main logic for the two-step LLM pipeline.
-   `processor/prompts.go`: System prompts for OCR and data extraction.
-   `processor/types.go`: Go struct definitions for JSON mapping.
-   `processor/client.go`: OpenAI client initialization.

## License

MIT License
