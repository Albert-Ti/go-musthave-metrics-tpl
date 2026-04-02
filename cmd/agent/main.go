package main

import (
	"fmt"
	"net/http"
	"runtime"
)

func main() {
	mstats := &runtime.MemStats{}

	fmt.Println(mstats.Alloc)

	response, err := http.Get("http://localhost:8080/update/gauge/test/123.123")
	if err != nil {
		fmt.Println(err)
	}
	fmt.Printf("Status Code: %d\r\n", response.StatusCode)
	for k, v := range response.Header {
		// заголовок может иметь несколько значений,
		// но для простоты запросим только первое
		fmt.Printf("%s: %v\r\n", k, v[0])
	}
}
