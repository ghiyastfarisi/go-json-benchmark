package main

import (
	"fmt"

	gojson "github.com/goccy/go-json"
)

func main() {
	data := map[string]interface{}{
		"name": "Test",
		"age":  30,
	}

	// Use goccy/go-json to marshal data
	jsonBytes, err := gojson.Marshal(data)
	if err != nil {
		panic(err)
	}

	var result map[string]interface{}
	err = gojson.Unmarshal(jsonBytes, &result)
	if err != nil {
		panic(err)
	}

	fmt.Printf("Successfully used goccy/go-json: %+v\n", result)
}
