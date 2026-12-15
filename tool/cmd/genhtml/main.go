package main

import (
	_ "embed"
	"encoding/json"
	"flag"
	"fmt"
	"os"
	"path/filepath"
)

//go:embed templates/matrix.html
var htmlTemplateMatrix string

// FeatureSupport represents the support status of a feature in an SDK
type FeatureSupport struct {
	Introduced *string `json:"introduced"`
	Deprecated *string `json:"deprecated"`
	Removed    *string `json:"removed"`
}

// FeatureInfo contains the name and description of a feature
type FeatureInfo struct {
	Name        string   `json:"name"`
	Description string   `json:"description"`
	SDKTypes    []string `json:"sdkTypes"`
}

func main() {
	outputPath := flag.String("output", "_site/index.html", "Output HTML file path")
	dataPath := flag.String("data", "products", "Path to products directory")
	flag.Parse()

	if err := run(*dataPath, *outputPath); err != nil {
		fmt.Fprintf(os.Stderr, "Error: %v\n", err)
		os.Exit(1)
	}
	fmt.Printf("Generated %s\n", *outputPath)
}

func run(dataPath, outputPath string) error {
	features, err := readFeaturesJSON(filepath.Join(dataPath, "features.json"))
	if err != nil {
		return fmt.Errorf("reading features.json: %w", err)
	}

	types, err := readTypesJSON(filepath.Join(dataPath, "types.json"))
	if err != nil {
		return fmt.Errorf("reading types.json: %w", err)
	}

	names, err := readNamesJSON(filepath.Join(dataPath, "names.json"))
	if err != nil {
		return fmt.Errorf("reading names.json: %w", err)
	}

	featureInfo, err := readFeatureInfoJSON(filepath.Join(dataPath, "feature_info.json"))
	if err != nil {
		return fmt.Errorf("reading feature_info.json: %w", err)
	}

	return generateMatrixView(features, types, names, featureInfo, outputPath)
}

func readFeaturesJSON(path string) (map[string]map[string]FeatureSupport, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	var result map[string]map[string]FeatureSupport
	if err := json.Unmarshal(data, &result); err != nil {
		return nil, err
	}
	return result, nil
}

func readTypesJSON(path string) (map[string]string, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	var result map[string]string
	if err := json.Unmarshal(data, &result); err != nil {
		return nil, err
	}
	return result, nil
}

func readNamesJSON(path string) (map[string]string, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	var result map[string]string
	if err := json.Unmarshal(data, &result); err != nil {
		return nil, err
	}
	return result, nil
}

func readFeatureInfoJSON(path string) (map[string]FeatureInfo, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	var result map[string]FeatureInfo
	if err := json.Unmarshal(data, &result); err != nil {
		return nil, err
	}
	return result, nil
}

