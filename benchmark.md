# JSON Library Benchmark Results

## Performance Summary

After running benchmarks on different JSON libraries in Go, here's what we found:

### Small Payload (about 100 bytes)

For encoding:
- Standard library (encoding/json): 168 ns/op, 1 allocation, 80 bytes
- goccy/go-json: 86 ns/op (2x faster), 1 allocation, 80 bytes
- valyala/fastjson: 92 ns/op (1.8x faster), 1 allocation, 80 bytes
- bytedance/sonic: 118 ns/op (1.4x faster), 2 allocations, 102 bytes

For decoding:
- Standard library: 831 ns/op, 7 allocations, 296 bytes
- valyala/fastjson: 82 ns/op (10x faster), 0 allocations, 0 bytes
- goccy/go-json: 173 ns/op (4.8x faster), 2 allocations, 128 bytes
- bytedance/sonic: 217 ns/op (3.8x faster), 3 allocations, 168 bytes

### Medium Payload (about 1.5KB)

For encoding:
- Standard library: 2.6 µs/op, 8 allocations, 2.0 KB
- bytedance/sonic: 944 ns/op (2.8x faster), 3 allocations, 2.0 KB
- goccy/go-json: 1.4 µs/op (1.9x faster), 2 allocations, 1.8 KB
- valyala/fastjson: 1.4 µs/op (1.9x faster), 2 allocations, 1.8 KB

For decoding:
- Standard library: 9.3 µs/op, 37 allocations, 2.6 KB
- valyala/fastjson: 486 ns/op (19x faster), 0 allocations, 0 bytes
- bytedance/sonic: 1.6 µs/op (5.7x faster), 11 allocations, 2.7 KB
- goccy/go-json: 2.7 µs/op (3.4x faster), 21 allocations, 2.7 KB

### Large Payload (about 500KB)

For encoding:
- Standard library: 271.9 µs/op, 114 allocations, 107.7 KB
- bytedance/sonic: 120.1 µs/op (2.3x faster), 5 allocations, 106.2 KB
- goccy/go-json: 194.8 µs/op (1.4x faster), 6 allocations, 107.4 KB
- valyala/fastjson: 199.9 µs/op (1.4x faster), 6 allocations, 107.5 KB

For decoding:
- Standard library: 1.3 ms/op, 10181 allocations, 403.3 KB
- valyala/fastjson: 116.4 µs/op (11.6x faster), 0 allocations, 0 bytes
- bytedance/sonic: 344.8 µs/op (3.9x faster), 3050 allocations, 420.6 KB
- goccy/go-json: 476.6 µs/op (2.8x faster), 7171 allocations, 378.6 KB

## Memory Usage Notes

Something worth noting is that valyala/fastjson uses zero allocations during decode operations, which is impressive. The standard library tends to use the most memory, especially for large payloads during decoding.

## Binary Size Impact

When it comes to binary size, here's how they compare:
- valyala/fastjson: 2.3MB (smallest)
- goccy/go-json: 3.9MB (medium)
- bytedance/sonic: 7.6MB (largest)

This matters if you're deploying to environments where binary size is a concern.

## When to Use Each Library

Choose goccy/go-json if you want a drop-in replacement that's compatible with the standard library but faster. It's great for general use and offers good performance improvements without changing your code much.

Go with bytedance/sonic when you need the absolute fastest encoding performance, especially for large payloads. It's particularly good for services that do a lot of JSON serialization.

Consider valyala/fastjson if you're doing more reading than writing (like APIs that serve lots of data) since it excels at decoding operations and uses no memory allocations during decoding. The downside is that its API is a bit different from the standard library, so you'll need to adjust your code.

Stick with the standard library (encoding/json) if you want to avoid external dependencies or don't need the performance improvements.

## Code Examples

Here are simple examples of how to use each library:

For goccy/go-json:
```go
import gojson "github.com/goccy/go-json"

// Works just like the standard library
data := map[string]interface{}{"name": "example", "value": 123}
jsonData, err := gojson.Marshal(data)
err = gojson.Unmarshal(jsonData, &result)
```

For bytedance/sonic:
```go
import "github.com/bytedance/sonic"

// Also similar to the standard library
data := map[string]interface{}{"name": "example", "value": 123}
jsonData, err := sonic.Marshal(data)
err = sonic.Unmarshal(jsonData, &result)
```

For valyala/fastjson:
```go
import "github.com/valyala/fastjson"

// Different approach - optimized for parsing
var p fastjson.Parser
v, err := p.ParseBytes(jsonData)
name := v.GetStringBytes("name")
value := v.GetInt("value")

// For creating JSON, you'd typically format it manually
jsonStr := fmt.Sprintf(`{"name":"%s","value":%d}`, name, value)
```

## Conclusion

Each library has its place depending on your needs. If you want the easiest upgrade with good performance gains, go with goccy/go-json. If you need maximum performance and don't mind the larger binary size, try bytedance/sonic. If your application does more reading than writing and you want small binaries, valyala/fastjson is excellent, though you'll need to adapt to its different API.