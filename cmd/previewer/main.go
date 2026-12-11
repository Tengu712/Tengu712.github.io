package main

import (
	"fmt"
	"net/http"
	"os"
)

const addr = "localhost:8080"

func main() {
	fmt.Printf("listening http://%s/\n", addr)

	if err := http.ListenAndServe(addr, http.FileServerFS(os.DirFS("dist"))); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
