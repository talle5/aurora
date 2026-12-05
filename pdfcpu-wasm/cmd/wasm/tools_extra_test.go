package main

import (
	"bytes"
	"encoding/json"
	"image"
	"image/color"
	"image/png"
	"testing"
)

func makeTestPNG(t *testing.T) []byte {
	t.Helper()
	img := image.NewRGBA(image.Rect(0, 0, 16, 16))
	img.Set(0, 0, color.RGBA{R: 255, A: 255})
	var buf bytes.Buffer
	if err := png.Encode(&buf, img); err != nil {
		t.Fatalf("png encode failed: %v", err)
	}
	return buf.Bytes()
}

func makeMultiPageTestPDF(t *testing.T, pages int) []byte {
	t.Helper()
	arena := NewBufferArena()
	pngBytes := makeTestPNG(t)
	slab := arena.AcquireInput(len(pngBytes) * pages)
	descs := make([]InputFileDesc, pages)
	off := 0
	for i := 0; i < pages; i++ {
		copy(slab[off:], pngBytes)
		descs[i] = InputFileDesc{
			Role:   "input",
			Name:   "img.png",
			Mime:   "image/png",
			Offset: off,
			Length: len(pngBytes),
		}
		off += len(pngBytes)
	}
	raw, _ := json.Marshal(ExecRequest{Op: "importImages", Files: descs})
	res, err := executeRequest(arena, string(raw))
	if err != nil {
		t.Fatalf("importImages failed: %v", err)
	}
	out := append([]byte(nil), arena.activeOut[res.Files[0].Offset:res.Files[0].Offset+res.Files[0].Length]...)
	arena.Release()
	return out
}

func runSinglePdfOp(t *testing.T, op string, pdfBytes []byte, params map[string]interface{}) []byte {
	t.Helper()
	arena := NewBufferArena()
	slab := arena.AcquireInput(len(pdfBytes))
	copy(slab, pdfBytes)
	raw, _ := json.Marshal(ExecRequest{
		Op:     op,
		Files:  []InputFileDesc{{Role: "input", Name: "doc.pdf", Mime: "application/pdf", Offset: 0, Length: len(pdfBytes)}},
		Params: params,
	})
	res, err := executeRequest(arena, string(raw))
	if err != nil {
		t.Fatalf("%s failed: %v", op, err)
	}
	if len(res.Files) == 0 {
		t.Fatalf("%s returned 0 files", op)
	}
	out := append([]byte(nil), arena.activeOut[res.Files[0].Offset:res.Files[0].Offset+res.Files[0].Length]...)
	arena.Release()
	return out
}

func TestExtraPdfcpuOperationsEndToEnd(t *testing.T) {
	pdf3 := makeMultiPageTestPDF(t, 3)

	// 1. split byPageCount
	{
		arena := NewBufferArena()
		slab := arena.AcquireInput(len(pdf3))
		copy(slab, pdf3)
		raw, _ := json.Marshal(ExecRequest{
			Op:     "split",
			Files:  []InputFileDesc{{Role: "input", Name: "doc.pdf", Mime: "application/pdf", Offset: 0, Length: len(pdf3)}},
			Params: map[string]interface{}{"method": "byPageCount", "splitValue": "1"},
		})
		res, err := executeRequest(arena, string(raw))
		if err != nil {
			t.Fatalf("split failed: %v", err)
		}
		if len(res.Files) != 3 {
			t.Fatalf("expected 3 split files, got %d", len(res.Files))
		}
		arena.Release()
	}

	// 2. collectPages (reverse order)
	_ = runSinglePdfOp(t, "collectPages", pdf3, map[string]interface{}{
		"customMode": "REVERSE_ORDER",
	})

	// 3. pageLayout (2-up)
	_ = runSinglePdfOp(t, "pageLayout", pdf3, map[string]interface{}{
		"mode":          "DEFAULT",
		"pagesPerSheet": 2,
		"addBorder":     true,
	})

	// 4. changeMetadata
	_ = runSinglePdfOp(t, "changeMetadata", pdf3, map[string]interface{}{
		"title":  "Aurora Test",
		"author": "Talles",
	})

	// 5. addBookmarks + extractBookmarks
	withBm := runSinglePdfOp(t, "addBookmarks", pdf3, map[string]interface{}{
		"replaceExisting": true,
		"bookmarks": []map[string]interface{}{
			{"title": "Cap 1", "pageNumber": 1},
			{"title": "Cap 2", "pageNumber": 2},
		},
	})
	bmJSON := runSinglePdfOp(t, "extractBookmarks", withBm, nil)
	if !bytes.Contains(bmJSON, []byte("Cap 1")) {
		t.Fatalf("expected extracted bookmarks to contain Cap 1, got %s", string(bmJSON))
	}

	// 6. addPageNumbers + addStamp + changePermissions
	_ = runSinglePdfOp(t, "addPageNumbers", pdf3, map[string]interface{}{
		"position": 8,
		"fontSize": 12,
		"fontType": "Helvetica",
	})
	_ = runSinglePdfOp(t, "addStamp", pdf3, map[string]interface{}{
		"stampType": "text",
		"stampText": "CONFIDENCIAL",
		"opacity":   50,
	})
	_ = runSinglePdfOp(t, "changePermissions", pdf3, map[string]interface{}{
		"ownerPassword":  "secret",
		"preventPrinting": true,
	})

	// 7. createPortfolio + addAttachments + overlayPdfs
	_ = runSinglePdfOp(t, "createPortfolio", pdf3, nil)
	{
		arena := NewBufferArena()
		att := []byte("hello attachment")
		slab := arena.AcquireInput(len(pdf3) + len(att))
		copy(slab, pdf3)
		copy(slab[len(pdf3):], att)
		raw, _ := json.Marshal(ExecRequest{
			Op: "addAttachments",
			Files: []InputFileDesc{
				{Role: "input", Name: "doc.pdf", Mime: "application/pdf", Offset: 0, Length: len(pdf3)},
				{Role: "attachment", Name: "note.txt", Mime: "text/plain", Offset: len(pdf3), Length: len(att)},
			},
		})
		if _, err := executeRequest(arena, string(raw)); err != nil {
			t.Fatalf("addAttachments failed: %v", err)
		}
		arena.Release()
	}
	{
		arena := NewBufferArena()
		slab := arena.AcquireInput(len(pdf3) * 2)
		copy(slab, pdf3)
		copy(slab[len(pdf3):], pdf3)
		raw, _ := json.Marshal(ExecRequest{
			Op: "overlayPdfs",
			Files: []InputFileDesc{
				{Role: "input", Name: "base.pdf", Mime: "application/pdf", Offset: 0, Length: len(pdf3)},
				{Role: "overlay", Name: "over.pdf", Mime: "application/pdf", Offset: len(pdf3), Length: len(pdf3)},
			},
			Params: map[string]interface{}{"overlayPosition": 0},
		})
		if _, err := executeRequest(arena, string(raw)); err != nil {
			t.Fatalf("overlayPdfs failed: %v", err)
		}
		arena.Release()
	}
}
