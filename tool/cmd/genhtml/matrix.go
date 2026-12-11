package main

import (
	"encoding/json"
	"fmt"
	"html/template"
	"os"
	"sort"
)

// pocMapping is the proposed feature -> SDK types mapping (POC only).
type pocMapping struct {
	Status   string              `json:"status"`
	Features map[string][]string `json:"features"`
}

// MatrixSDK is one column of the matrix.
type MatrixSDK struct {
	ID   string `json:"id"`
	Name string `json:"name"`
	Type string `json:"type"`
}

// MatrixFeature is one row of the matrix.
type MatrixFeature struct {
	ID          string   `json:"id"`
	Name        string   `json:"name"`
	Description string   `json:"description"`
	SDKTypes    []string `json:"sdkTypes"`
	Group       string   `json:"group"`
}

// MatrixTab is one tab of the page. It lists the SDKs of its types and the
// features whose sdkTypes include one of those types.
type MatrixTab struct {
	ID    string   `json:"id"`
	Label string   `json:"label"`
	Types []string `json:"types"`
}

// MatrixCell is the support state the page needs. Deprecation is not shown.
type MatrixCell struct {
	Introduced *string `json:"introduced"`
	Removed    *string `json:"removed"`
}

// MatrixData is the payload embedded in matrix.html.
type MatrixData struct {
	Tabs     []MatrixTab                      `json:"tabs"`
	SDKs     []MatrixSDK                      `json:"sdks"`
	Features []MatrixFeature                  `json:"features"`
	Cells    map[string]map[string]MatrixCell `json:"cells"`
	Status   string                           `json:"mappingStatus"`
	Unmapped int                              `json:"unmapped"`
}

// matrixTabs is the tab order. A type that is in no tab is not shown.
var matrixTabs = []MatrixTab{
	{ID: "server-side", Label: "Server-side", Types: []string{"server-side"}},
	{ID: "client-side", Label: "Client-side", Types: []string{"client-side"}},
	{ID: "edge", Label: "Edge", Types: []string{"edge"}},
	{ID: "ai", Label: "AI", Types: []string{"ai", "ai-provider"}},
}

// matrixTypeOrder is the column order. Types not listed here sort last.
var matrixTypeOrder = []string{
	"server-side", "client-side", "edge", "ai", "ai-provider", "relay", "open-feature-provider",
}

func typeRank(t string) int {
	for i, o := range matrixTypeOrder {
		if o == t {
			return i
		}
	}
	return len(matrixTypeOrder)
}

// onAnyTab reports whether a feature with these SDK types appears on a tab.
func onAnyTab(sdkTypes []string) bool {
	for _, tab := range matrixTabs {
		for _, tt := range tab.Types {
			for _, st := range sdkTypes {
				if tt == st {
					return true
				}
			}
		}
	}
	return false
}

// featureGroup names the row section a feature belongs to. Sections only
// separate features that share a tab.
func featureGroup(sdkTypes []string) string {
	allAI := true
	for _, t := range sdkTypes {
		if t != "ai" && t != "ai-provider" {
			allAI = false
		}
	}
	switch {
	case allAI:
		return "AI"
	case len(sdkTypes) == 1:
		return "This type only"
	}
	return "Shared across types"
}

func groupRank(g string) int {
	switch g {
	case "Shared across types":
		return 0
	case "This type only":
		return 1
	}
	return 2
}

func buildMatrixData(
	features map[string]map[string]FeatureSupport,
	types map[string]string,
	names map[string]string,
	featureInfo map[string]FeatureInfo,
	mapping pocMapping,
) MatrixData {
	var sdks []MatrixSDK
	for id, t := range types {
		name := names[id]
		if name == "" {
			name = id
		}
		sdks = append(sdks, MatrixSDK{ID: id, Name: name, Type: t})
	}
	sort.Slice(sdks, func(i, j int) bool {
		if ri, rj := typeRank(sdks[i].Type), typeRank(sdks[j].Type); ri != rj {
			return ri < rj
		}
		if sdks[i].Type != sdks[j].Type {
			return sdks[i].Type < sdks[j].Type
		}
		return sdks[i].Name < sdks[j].Name
	})
	featureSet := map[string]bool{}
	for id := range featureInfo {
		featureSet[id] = true
	}
	for _, fs := range features {
		for id := range fs {
			featureSet[id] = true
		}
	}
	var rows []MatrixFeature
	unmapped := 0
	for id := range featureSet {
		info := featureInfo[id]
		if info.Name == "" {
			info.Name = id
		}
		st := mapping.Features[id]
		if !onAnyTab(st) {
			unmapped++
			continue
		}
		rows = append(rows, MatrixFeature{
			ID: id, Name: info.Name, Description: info.Description,
			SDKTypes: st, Group: featureGroup(st),
		})
	}
	sort.Slice(rows, func(i, j int) bool {
		if gi, gj := groupRank(rows[i].Group), groupRank(rows[j].Group); gi != gj {
			return gi < gj
		}
		return rows[i].Name < rows[j].Name
	})

	cells := map[string]map[string]MatrixCell{}
	for sdkID, fs := range features {
		if _, ok := types[sdkID]; !ok {
			continue
		}
		cells[sdkID] = map[string]MatrixCell{}
		for id, c := range fs {
			cells[sdkID][id] = MatrixCell{Introduced: c.Introduced, Removed: c.Removed}
		}
	}
	return MatrixData{Tabs: matrixTabs, Unmapped: unmapped, SDKs: sdks, Features: rows, Cells: cells, Status: mapping.Status}
}

func generateMatrixView(
	features map[string]map[string]FeatureSupport,
	types map[string]string,
	names map[string]string,
	featureInfo map[string]FeatureInfo,
	outputPath string,
) error {
	var mapping pocMapping
	raw := pocFeatureSDKTypesJSON
	if pocMappingPath != "" {
		var err error
		if raw, err = os.ReadFile(pocMappingPath); err != nil {
			return fmt.Errorf("reading POC feature type mapping: %w", err)
		}
	}
	if err := json.Unmarshal(raw, &mapping); err != nil {
		return fmt.Errorf("parsing POC feature type mapping: %w", err)
	}
	data := buildMatrixData(features, types, names, featureInfo, mapping)
	if data.Unmapped > 0 {
		fmt.Fprintf(os.Stderr, "matrix: %d features have no SDK type on any tab\n", data.Unmapped)
	}
	payload, err := json.Marshal(data)
	if err != nil {
		return fmt.Errorf("marshaling matrix data: %w", err)
	}
	tmpl, err := template.New("matrix").Parse(htmlTemplateMatrix)
	if err != nil {
		return fmt.Errorf("parsing template: %w", err)
	}
	outFile, err := os.Create(outputPath)
	if err != nil {
		return fmt.Errorf("creating output file: %w", err)
	}
	defer outFile.Close()
	return tmpl.Execute(outFile, struct{ DataJSON template.JS }{template.JS(payload)})
}
