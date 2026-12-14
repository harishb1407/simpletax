package services

import (
	"context"
	"os"

	"github.com/pdfcpu/pdfcpu/pkg/api"
	"github.com/pdfcpu/pdfcpu/pkg/pdfcpu/model"
)

// preparePDFForTextExtract rewrites some substitute W-2 PDFs so text extraction works.
// Returns the path to read and a cleanup func when a temp file was created.
func preparePDFForTextExtract(path string) (readPath string, cleanup func(), err error) {
	cleanup = func() {}
	readPath = path

	tmp, err := os.CreateTemp("", "simpletax-w2-*.pdf")
	if err != nil {
		return path, cleanup, nil
	}
	tmp.Close()

	conf := model.NewDefaultConfiguration()
	if err := api.OptimizeFile(context.Background(), path, tmp.Name(), conf, nil); err != nil {
		_ = os.Remove(tmp.Name())
		return path, cleanup, nil
	}

	return tmp.Name(), func() { _ = os.Remove(tmp.Name()) }, nil
}