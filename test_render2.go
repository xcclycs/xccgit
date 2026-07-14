package main

import (
	"bytes"
	"fmt"
	"html/template"
)

func main() {
	// Test: template.HTML containing JSON object
	tmpl := template.Must(template.New("test").Parse(`<script>
var s = {{.}};
console.log("apiKey:", s.apiKey);
</script>`))
	var buf bytes.Buffer
	tmpl.Execute(&buf, template.HTML(`{"apiKey": "test-key", "baseUrl": "https://api.example.com", "model": "gpt-4"}`))
	fmt.Println("Test (HTML with JSON object):")
	fmt.Println(buf.String())
	fmt.Println("---")
	fmt.Printf("Length: %d\n", buf.Len())
}
