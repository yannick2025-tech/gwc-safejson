# gwc-safejson

`gwc-safejson` is a small Go module that provides a thread-safe wrapper around the standard `encoding/json` library.

## Features

- **Thread-safe:** Uses a `sync.RWMutex` to ensure that JSON operations are safe for concurrent use.
- **Simple API:** Provides `Marshal` and `Unmarshal` functions that mirror the standard library's API.

## Installation

```bash
go get github.com/yannick2025-tech/gwc-safejson
```

## Usage

```go
package main

import (
	"fmt"
	"github.com/yannick2025-tech/gwc-safejson"
)

type MyData struct {
	Name string `json:"name"`
	Age  int    `json:"age"`
}

func main() {
	data := MyData{
		Name: "John Doe",
		Age:  30,
	}

	// Marshal the data
	jsonData, err := safejson.Marshal(data)
	if err != nil {
		panic(err)
	}

	fmt.Println(string(jsonData))

	// Unmarshal the data
	var newData MyData
	if err := safejson.Unmarshal(jsonData, &newData); err != nil {
		panic(err)
	}

	fmt.Printf("%+v\n", newData)
}
```

## License

This project is licensed under the Apache 2.0 License. See the [LICENSE](LICENSE) file for details.

```