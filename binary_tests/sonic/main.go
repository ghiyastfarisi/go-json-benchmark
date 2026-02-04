package main

import (
	"fmt"

	"github.com/bytedance/sonic"
)

func main() {
	data := map[string]interface{}{
		"name": "Test",
		"age":  30,
	}

	// Use bytedance/sonic to marshal data
	jsonBytes, err := sonic.Marshal(data)
	if err != nil {
		panic(err)
	}

	var result map[string]interface{}
	err = sonic.Unmarshal(jsonBytes, &result)
	if err != nil {
		panic(err)
	}

	fmt.Printf("Successfully used bytedance/sonic: %+v\n", result)
}
