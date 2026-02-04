package main

import (
	"fmt"

	"github.com/valyala/fastjson"
)

func main() {
	// Use valyala/fastjson to parse and manipulate data
	parsed, err := fastjson.Parse(`{"name":"Test","age":30}`)
	if err != nil {
		panic(err)
	}

	name := parsed.Get("name").String()
	age := parsed.Get("age").GetInt()

	fmt.Printf("Successfully used valyala/fastjson: name=%s, age=%d\n", name, age)
}
