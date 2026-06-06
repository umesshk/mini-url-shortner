package handler

import (
	"fmt"
	"net/http"

	yaml "gopkg.in/yaml.v2"
)

func MapHandler(UrlMap map[string]string, fallback http.Handler) http.HandlerFunc {

	return func(w http.ResponseWriter, r *http.Request) {
		path := r.URL.Path
		if url, ok := UrlMap[path]; ok {
			http.Redirect(w, r, url, http.StatusFound)
			return
		}

		fallback.ServeHTTP(w, r)
	}

}

func YamlHandler(yamlData []byte, fallback http.Handler) (http.HandlerFunc, error) {

	yamlUrlMap := make(map[string]string)

	parsedData, err := ParseYaml(yamlData)

	if err != nil {
		fmt.Println("Error Parsing Data", err)
		return nil, err
	}

	for _, data := range parsedData {
		yamlUrlMap[data.Path] = data.Url
	}

	return MapHandler(yamlUrlMap, fallback), nil

}

func ParseYaml(data []byte) ([]UrlPath, error) {

	var parsedData []UrlPath

	err := yaml.Unmarshal(data, &parsedData)

	if err != nil {
		return nil, err
	}

	return parsedData, nil

}

type UrlPath struct {
	Path string `yaml:path`
	Url  string `yaml:url`
}
