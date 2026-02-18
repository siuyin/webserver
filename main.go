package main

import (
	"fmt"
	"log"
	"net/http"

	"github.com/siuyin/dflt"
)

func main() {
	port := dflt.EnvString("PORT", "8080")
	dir := dflt.EnvString("DIR", ".")
	log.Printf("PORT=%s, DIR=%q", port, dir)
	log.Fatal(http.ListenAndServe(fmt.Sprintf(":%s", port), http.FileServer(http.Dir(dir))))
}
