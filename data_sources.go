package main

import (
	"encoding/json"
	"os"
	"path"
	"strings"

	"go.yaml.in/yaml/v4"
)

type samTemplate struct {
	Resources map[string]struct {
		Type       string `yaml:"Type"`
		Properties struct {
			FunctionName string `yaml:"FunctionName"`
			Events       map[string]struct {
				Type       string `yaml:"Type"`
				Properties struct {
					EventBusName string `yaml:"EventBusName,omitempty"`
					InputPath    string `yaml:"InputPath,omitempty"`
					Pattern      any    `yaml:"Pattern,omitempty"`
				} `yaml:"Properties"`
			} `yaml:"Events"`
		} `yaml:"Properties"`
	} `yaml:"Resources"`
}

// file://eventpattern.json
func dataFromFile(filepath string) (string, error) {
	content, err := os.ReadFile(strings.TrimPrefix(filepath, "file://"))
	if err != nil {
		return "", err
	}

	return string(content), nil
}

// sam://template.yaml/FunctionName
func dataFromSAM(sampath string) (string, error) {
	function := path.Base(sampath)
	template := strings.TrimSuffix(strings.TrimPrefix(sampath, "sam://"), "/"+function)

	content, err := os.ReadFile(template)
	if err != nil {
		return "", err
	}

	// unmarshal SAM template
	var doc yaml.Node
	if err := yaml.Load(content, &doc, yaml.WithV2Defaults()); err != nil {
		return "", err
	}
	preserveSAMScalars(&doc)

	b := &samTemplate{}
	if err := doc.Load(b, yaml.WithV2Defaults()); err != nil {
		return "", err
	}

	// find EventBridgeRule and marshal to JSON
	var pattern []byte
	for _, e := range b.Resources[function].Properties.Events {
		if e.Type == "EventBridgeRule" {
			if pattern, err = json.Marshal(convertMap(e.Properties.Pattern)); err != nil {
				return "", err
			}
		}
	}

	return string(pattern), nil
}

// WithV2Defaults does not restore YAML v2 scalar resolution. Adjust values
// before decoding so quoted strings and the original timestamp text survive.
func preserveSAMScalars(n *yaml.Node) {
	if n.Kind == yaml.ScalarNode && n.Style == 0 {
		switch n.Value {
		case "y", "Y", "yes", "Yes", "YES", "on", "On", "ON":
			n.Tag, n.Value = "!!bool", "true"
		case "n", "N", "no", "No", "NO", "off", "Off", "OFF":
			n.Tag, n.Value = "!!bool", "false"
		default:
			if n.ShortTag() == "!!timestamp" {
				n.Tag = "!!str"
			}
		}
	}
	for i, child := range n.Content {
		if n.Kind == yaml.MappingNode && i%2 == 0 {
			continue // Keep mapping keys intact.
		}
		preserveSAMScalars(child)
	}
}

// convert map[any]any to map[string]any
func convertMap(i any) any {
	switch x := i.(type) {
	case map[any]any:
		m := map[string]any{}
		for k, v := range x {
			m[k.(string)] = convertMap(v)
		}
		return m

	case []any:
		for i, v := range x {
			x[i] = convertMap(v)
		}
	}

	return i
}
