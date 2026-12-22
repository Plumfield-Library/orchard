package main

import (
	"encoding/json"
	"log"
	"os"

	"github.com/Plumfield-Library/orchard/internals/constants"

	"github.com/invopop/jsonschema"
)

func main() {
	r := &jsonschema.Reflector{}
	// go generate runs from internal/config, so "./" is that package
	if err := r.AddGoComments("Plumfield-Library/orchard/internals/constants", "./"); err != nil {
		log.Fatal(err)
	}
	b, err := json.MarshalIndent(r.Reflect(&constants.Config{}), "", "  ")
	if err != nil {
		log.Fatal(err)
	}
	if err := os.WriteFile("../../config.schema.json", append(b, '\n'), 0o644); err != nil {
		log.Fatal(err)
	}
}
