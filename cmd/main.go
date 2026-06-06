package main

import (
	"fmt"
	"log"
	"net/http"
	handler "url-shortner"
)

func hello(w http.ResponseWriter, r *http.Request) {
	fmt.Fprint(w, "Hello there!!")
}

func main() {

	mux := http.NewServeMux()
	// UrlMap := map[string]string{
	// "/urlshort-godoc": "https://godoc.org/github.com/gophercises/urlshort",
	// "/yaml-godoc":     "https://godoc.org/gopkg.in/yaml.v2",
	// }

	yaml := `
- path: /urlshort
  url: https://github.com/gophercises/urlshort
- path: /urlshort-final
  url: https://github.com/gophercises/urlshort/tree/solution
`

	mux.HandleFunc("/", hello)

	// mapHanndler := handler.MapHandler(UrlMap, mux)

	yamlHandler, err := handler.YamlHandler([]byte(yaml), mux)

	if err != nil {
		fmt.Println("Error", err)
		return
	}

	log.Println("Server Listening on port : 8080")
	// http.ListenAndServe(":8080", mapHanndler)
	http.ListenAndServe(":8080", yamlHandler)

}
