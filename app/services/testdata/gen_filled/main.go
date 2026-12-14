//go:build ignore

package main

import (
	"context"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/pdfcpu/pdfcpu/pkg/api"
	"github.com/pdfcpu/pdfcpu/pkg/pdfcpu/model"
)

func main() {
	dir := filepath.Join("app", "services", "testdata")
	blank := filepath.Join(dir, "irs_fw2_blank.pdf")
	export := filepath.Join(dir, "irs_fw2_export.json")
	out := filepath.Join(dir, "irs_fw2_filled.pdf")

	patches := map[string]string{
		`CopyB[0].CopyB_Top[0].Col_Right[0].f2_10[0]`:                    "9800.00",
		`CopyB[0].CopyB_Top[0].Col_Right[0].f2_12[0]`:                    "5270.00",
		`CopyB[0].CopyB_Top[0].Col_Right[0].f2_14[0]`:                    "1232.50",
		`CopyB[0].CopyB_Top[0].Boxes15_ReadOrder[0].Box15_ReadOrder[0].f2_32[0]`: "CA",
		`CopyB[0].CopyB_Top[0].Box17_ReadOrder[0].f2_38[0]`:              "3900.00",
	}

	raw, err := os.ReadFile(export)
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
	var doc map[string]any
	if err := json.Unmarshal(raw, &doc); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
	forms, _ := doc["forms"].([]any)
	for _, f := range forms {
		fm, _ := f.(map[string]any)
		tfs, _ := fm["textfield"].([]any)
		for _, tf := range tfs {
			t, _ := tf.(map[string]any)
			name, _ := t["name"].(string)
			for suffix, val := range patches {
				if strings.HasSuffix(name, suffix) {
					t["value"] = val
				}
			}
		}
	}
	patched, err := json.Marshal(doc)
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
	tmpJSON := filepath.Join(dir, "irs_fw2_fill_patch.json")
	if err := os.WriteFile(tmpJSON, patched, 0o644); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
	conf := model.NewDefaultConfiguration()
	if err := api.FillFormFile(context.Background(), blank, tmpJSON, out, conf); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
	_ = os.Remove(tmpJSON)
	fmt.Println("wrote", out)
}