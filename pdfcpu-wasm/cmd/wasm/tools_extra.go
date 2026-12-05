package main

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"math"
	"strconv"
	"strings"

	"github.com/pdfcpu/pdfcpu/pkg/api"
	"github.com/pdfcpu/pdfcpu/pkg/pdfcpu"
	"github.com/pdfcpu/pdfcpu/pkg/pdfcpu/model"
	"github.com/pdfcpu/pdfcpu/pkg/pdfcpu/types"
)

func strParam(params map[string]interface{}, key string) string {
	v, _ := params[key].(string)
	return v
}

func intParam(params map[string]interface{}, key string, fallback int) int {
	if v, ok := params[key].(float64); ok {
		return int(v)
	}
	return fallback
}

func floatParam(params map[string]interface{}, key string, fallback float64) float64 {
	if v, ok := params[key].(float64); ok {
		return v
	}
	return fallback
}

func boolParam(params map[string]interface{}, key string) bool {
	v, _ := params[key].(bool)
	return v
}

func parsePageSelection(raw string) []string {
	parts := strings.Split(raw, ",")
	var out []string
	for _, p := range parts {
		if trimmed := strings.TrimSpace(p); trimmed != "" {
			out = append(out, trimmed)
		}
	}
	return out
}

func positionAnchor(pos int) string {
	switch pos {
	case 1:
		return "tl"
	case 2:
		return "tc"
	case 3:
		return "tr"
	case 4:
		return "l"
	case 5:
		return "c"
	case 6:
		return "r"
	case 7:
		return "bl"
	case 8:
		return "bc"
	case 9:
		return "br"
	default:
		return "c"
	}
}

func splitOp(req *OpRequest, out *bytes.Buffer) ([]OutputFileDesc, map[string]interface{}, error) {
	rs := req.InputReaders()[0]
	conf := baseConf()
	method := strParam(req.Params, "method")

	switch method {
	case "byPageCount", "byChapters", "byDocCount":
		span := 1
		switch method {
		case "byPageCount":
			n, err := strconv.Atoi(strings.TrimSpace(strParam(req.Params, "splitValue")))
			if err != nil || n <= 0 {
				return nil, nil, errors.New("split: splitValue deve ser um número inteiro positivo")
			}
			span = n
		case "byChapters":
			span = 0
		case "byDocCount":
			docCount, err := strconv.Atoi(strings.TrimSpace(strParam(req.Params, "splitValue")))
			if err != nil || docCount <= 0 {
				return nil, nil, errors.New("split: splitValue deve ser um número inteiro positivo")
			}
			pageCount, err := api.PageCount(rs, conf)
			if err != nil {
				return nil, nil, err
			}
			if _, err := rs.Seek(0, io.SeekStart); err != nil {
				return nil, nil, err
			}
			span = int(math.Ceil(float64(pageCount) / float64(docCount)))
			if span < 1 {
				span = 1
			}
		}

		spans, err := api.SplitRaw(rs, span, conf)
		if err != nil {
			return nil, nil, err
		}

		descs := make([]OutputFileDesc, 0, len(spans))
		for i, sp := range spans {
			start := out.Len()
			if _, err := io.Copy(out, sp.Reader); err != nil {
				return nil, nil, err
			}
			descs = append(descs, OutputFileDesc{
				Name:   fmt.Sprintf("split_%d_p%d-%d.pdf", i+1, sp.From, sp.Thru),
				Mime:   "application/pdf",
				Offset: start,
				Length: out.Len() - start,
			})
		}
		return descs, map[string]interface{}{"partCount": len(descs)}, nil

	case "byPages":
		pagesRaw := strings.TrimSpace(strParam(req.Params, "pages"))
		if pagesRaw == "" {
			return nil, nil, errors.New("split: informe os números das páginas para dividir")
		}
		ctx, err := api.ReadAndValidate(rs, conf)
		if err != nil {
			return nil, nil, err
		}
		pageCount := ctx.PageCount

		if strings.EqualFold(pagesRaw, "all") {
			if _, err := rs.Seek(0, io.SeekStart); err != nil {
				return nil, nil, err
			}
			spans, err := api.SplitRaw(rs, 1, conf)
			if err != nil {
				return nil, nil, err
			}
			descs := make([]OutputFileDesc, 0, len(spans))
			for i, sp := range spans {
				start := out.Len()
				if _, err := io.Copy(out, sp.Reader); err != nil {
					return nil, nil, err
				}
				descs = append(descs, OutputFileDesc{
					Name:   fmt.Sprintf("page_%d.pdf", i+1),
					Mime:   "application/pdf",
					Offset: start,
					Length: out.Len() - start,
				})
			}
			return descs, map[string]interface{}{"partCount": len(descs)}, nil
		}

		var splitPts []int
		for _, tok := range parsePageSelection(pagesRaw) {
			n, err := strconv.Atoi(tok)
			if err != nil || n < 1 || n > pageCount {
				return nil, nil, fmt.Errorf("split: página inválida %q (total: %d)", tok, pageCount)
			}
			splitPts = append(splitPts, n)
		}

		// Build contiguous ranges [start..pt] and trailing [last+1..pageCount]
		type pageRange struct{ from, thru int }
		var ranges []pageRange
		prev := 1
		for _, pt := range splitPts {
			if pt >= prev {
				ranges = append(ranges, pageRange{prev, pt})
				prev = pt + 1
			}
		}
		if prev <= pageCount {
			ranges = append(ranges, pageRange{prev, pageCount})
		}

		descs := make([]OutputFileDesc, 0, len(ranges))
		for i, r := range ranges {
			if _, err := rs.Seek(0, io.SeekStart); err != nil {
				return nil, nil, err
			}
			start := out.Len()
			sel := []string{fmt.Sprintf("%d-%d", r.from, r.thru)}
			if err := api.Collect(rs, out, sel, conf); err != nil {
				return nil, nil, err
			}
			descs = append(descs, OutputFileDesc{
				Name:   fmt.Sprintf("split_%d_p%d-%d.pdf", i+1, r.from, r.thru),
				Mime:   "application/pdf",
				Offset: start,
				Length: out.Len() - start,
			})
		}
		return descs, map[string]interface{}{"partCount": len(descs)}, nil

	default:
		return nil, nil, fmt.Errorf("split: método %q ainda não suportado em WASM (disponíveis: byPages, byPageCount, byDocCount, byChapters)", method)
	}
}

func collectPages(readers []io.ReadSeeker, params map[string]interface{}, out *bytes.Buffer) error {
	rs := readers[0]
	conf := baseConf()
	customMode := strParam(params, "customMode")
	pagesRaw := strParam(params, "pageNumbers")

	var selected []string
	if customMode == "" || customMode == "DUPLICATE" {
		selected = parsePageSelection(pagesRaw)
		if len(selected) == 0 {
			return errors.New("collectPages: pageNumbers é obrigatório")
		}
	} else {
		pageCount, err := api.PageCount(rs, conf)
		if err != nil {
			return err
		}
		if _, err := rs.Seek(0, io.SeekStart); err != nil {
			return err
		}
		switch customMode {
		case "REVERSE_ORDER":
			for p := pageCount; p >= 1; p-- {
				selected = append(selected, strconv.Itoa(p))
			}
		case "REMOVE_FIRST":
			if pageCount > 1 {
				selected = []string{fmt.Sprintf("2-%d", pageCount)}
			} else {
				selected = []string{"1"}
			}
		case "REMOVE_LAST":
			if pageCount > 1 {
				selected = []string{fmt.Sprintf("1-%d", pageCount-1)}
			} else {
				selected = []string{"1"}
			}
		case "ODD_EVEN_SPLIT":
			for p := 1; p <= pageCount; p += 2 {
				selected = append(selected, strconv.Itoa(p))
			}
			for p := 2; p <= pageCount; p += 2 {
				selected = append(selected, strconv.Itoa(p))
			}
		case "SIDE_EACH_PAGE":
			for p := 1; p <= pageCount; p++ {
				selected = append(selected, strconv.Itoa(p), strconv.Itoa(p))
			}
		default:
			selected = parsePageSelection(pagesRaw)
			if len(selected) == 0 {
				return fmt.Errorf("collectPages: modo desconhecido %q", customMode)
			}
		}
	}

	return api.Collect(rs, out, selected, conf)
}

func pageLayout(readers []io.ReadSeeker, params map[string]interface{}, out *bytes.Buffer) error {
	conf := baseConf()
	mode := strParam(params, "mode")
	pagesPerSheet := intParam(params, "pagesPerSheet", 4)
	cols := intParam(params, "cols", 1)
	rows := intParam(params, "rows", 1)

	if mode != "CUSTOM" {
		if pagesPerSheet < 1 {
			pagesPerSheet = 4
		}
		cols = int(math.Ceil(math.Sqrt(float64(pagesPerSheet))))
		rows = int(math.Ceil(float64(pagesPerSheet) / float64(cols)))
	}
	if cols < 1 {
		cols = 1
	}
	if rows < 1 {
		rows = 1
	}

	border := "off"
	if boolParam(params, "addBorder") {
		border = "on"
	}
	margin := int(floatParam(params, "innerMargin", 0))
	if margin < 0 {
		margin = 0
	}

	descParts := []string{
		fmt.Sprintf("border:%s", border),
		fmt.Sprintf("margin:%d", margin),
	}
	if strings.EqualFold(strParam(params, "orientation"), "LANDSCAPE") {
		descParts = append(descParts, "formsize:A4L")
	}

	nup, err := api.PDFGridConfig(rows, cols, strings.Join(descParts, ", "), conf)
	if err != nil {
		return fmt.Errorf("pageLayout: configuração inválida: %w", err)
	}

	return api.NUp(readers[0], out, nil, nil, nup, conf)
}

func changePermissions(readers []io.ReadSeeker, params map[string]interface{}, out *bytes.Buffer) error {
	rs := readers[0]
	conf := baseConf()
	conf.UserPW = strParam(params, "password")
	conf.OwnerPW = strParam(params, "ownerPassword")

	perms := model.PermissionsAll
	if boolParam(params, "preventPrinting") {
		perms &^= model.PermissionPrintRev2 | model.PermissionPrintRev3
	} else if boolParam(params, "preventPrintingFaithful") {
		perms &^= model.PermissionPrintRev3
	}
	if boolParam(params, "preventModify") {
		perms &^= model.PermissionModify
	}
	if boolParam(params, "preventExtractContent") {
		perms &^= model.PermissionExtract | model.PermissionExtractRev3
	}
	if boolParam(params, "preventExtractForAccessibility") {
		perms &^= model.PermissionExtractRev3
	}
	if boolParam(params, "preventModifyAnnotations") {
		perms &^= model.PermissionModAnnFillForm
	}
	if boolParam(params, "preventFillInForm") {
		perms &^= model.PermissionFillRev3
	}
	if boolParam(params, "preventAssembly") {
		perms &^= model.PermissionAssembleRev3
	}
	conf.Permissions = perms

	ctx, err := api.ReadContext(rs, conf)
	if err != nil {
		return err
	}
	if _, err := rs.Seek(0, io.SeekStart); err != nil {
		return err
	}
	if ctx.Encrypt != nil {
		return api.SetPermissions(rs, out, conf)
	}
	return api.Encrypt(rs, out, conf)
}

func changeMetadata(readers []io.ReadSeeker, params map[string]interface{}, out *bytes.Buffer) error {
	rs := readers[0]
	conf := baseConf()

	if boolParam(params, "deleteAll") {
		return api.RemoveProperties(rs, out, nil, conf)
	}

	props := map[string]string{}
	setIfPresent := func(paramKey, pdfKey string) {
		if v := strings.TrimSpace(strParam(params, paramKey)); v != "" {
			props[pdfKey] = v
		}
	}
	setIfPresent("title", "Title")
	setIfPresent("author", "Author")
	setIfPresent("subject", "Subject")
	setIfPresent("keywords", "Keywords")
	setIfPresent("creator", "Creator")
	setIfPresent("producer", "Producer")
	setIfPresent("creationDate", "CreationDate")
	setIfPresent("modificationDate", "ModDate")
	if trapped := strings.TrimSpace(strParam(params, "trapped")); trapped != "" && !strings.EqualFold(trapped, "Unknown") {
		props["Trapped"] = trapped
	}

	if customRaw, ok := params["customMetadata"].([]interface{}); ok {
		for _, item := range customRaw {
			if m, ok := item.(map[string]interface{}); ok {
				k := strings.TrimSpace(strParam(m, "key"))
				v := strParam(m, "value")
				if k != "" {
					props[k] = v
				}
			}
		}
	}

	return api.AddProperties(rs, out, props, conf)
}

type bookmarkPayload struct {
	Title      string            `json:"title"`
	PageNumber int               `json:"pageNumber"`
	Children   []bookmarkPayload `json:"children,omitempty"`
}

func toBookmarkPayloads(bms []pdfcpu.Bookmark) []bookmarkPayload {
	out := make([]bookmarkPayload, 0, len(bms))
	for _, bm := range bms {
		page := bm.PageFrom
		if page < 1 {
			page = 1
		}
		out = append(out, bookmarkPayload{
			Title:      bm.Title,
			PageNumber: page,
			Children:   toBookmarkPayloads(bm.Kids),
		})
	}
	return out
}

func fromBookmarkPayloads(items []bookmarkPayload) []pdfcpu.Bookmark {
	out := make([]pdfcpu.Bookmark, 0, len(items))
	for _, item := range items {
		page := item.PageNumber
		if page < 1 {
			page = 1
		}
		out = append(out, pdfcpu.Bookmark{
			Title:    item.Title,
			PageFrom: page,
			Kids:     fromBookmarkPayloads(item.Children),
		})
	}
	return out
}

func extractBookmarks(readers []io.ReadSeeker, _ map[string]interface{}, out *bytes.Buffer) error {
	bms, err := api.Bookmarks(readers[0], baseConf())
	if err != nil {
		if errors.Is(err, api.ErrNoOutlines) {
			out.WriteString("[]")
			return nil
		}
		return err
	}
	jsonBytes, err := json.Marshal(toBookmarkPayloads(bms))
	if err != nil {
		return err
	}
	out.Write(jsonBytes)
	return nil
}

func addBookmarks(readers []io.ReadSeeker, params map[string]interface{}, out *bytes.Buffer) error {
	raw, err := json.Marshal(params["bookmarks"])
	if err != nil {
		return err
	}
	var payloads []bookmarkPayload
	if err := json.Unmarshal(raw, &payloads); err != nil {
		return fmt.Errorf("addBookmarks: payload inválido: %w", err)
	}
	replace := true
	if v, ok := params["replaceExisting"].(bool); ok {
		replace = v
	}
	return api.AddBookmarks(readers[0], out, fromBookmarkPayloads(payloads), replace, baseConf())
}

func overlayPdfsOp(req *OpRequest, out *bytes.Buffer) ([]OutputFileDesc, map[string]interface{}, error) {
	inputs := req.InputFiles()
	overlays := req.FilesByRole("overlay")
	if len(overlays) == 0 {
		return nil, nil, errors.New("overlayPdfs: arquivo de sobreposição (role=overlay) é obrigatório")
	}

	onTop := intParam(req.Params, "overlayPosition", 0) == 0
	wm, err := api.PDFWatermarkForReadSeeker(overlays[0].Reader, 0, "scale:1.0 rel, rot:0", onTop, false, types.POINTS)
	if err != nil {
		return nil, nil, fmt.Errorf("overlayPdfs: %w", err)
	}

	if err := api.AddWatermarks(inputs[0].Reader, out, nil, wm, baseConf()); err != nil {
		return nil, nil, err
	}

	return []OutputFileDesc{{
		Name:   "overlayed_output.pdf",
		Mime:   "application/pdf",
		Offset: 0,
		Length: out.Len(),
	}}, nil, nil
}

func marginOffset(margin string) int {
	switch margin {
	case "small":
		return 15
	case "large":
		return 45
	case "x-large":
		return 65
	default:
		return 28
	}
}

func addPageNumbers(readers []io.ReadSeeker, params map[string]interface{}, out *bytes.Buffer) error {
	conf := baseConf()
	pos := positionAnchor(intParam(params, "position", 8))
	fontSize := intParam(params, "fontSize", 12)
	if fontSize < 1 {
		fontSize = 12
	}

	fontName := "Times-Roman"
	switch strParam(params, "fontType") {
	case "Helvetica":
		fontName = "Helvetica"
	case "Courier":
		fontName = "Courier"
	}

	text := strings.TrimSpace(strParam(params, "customText"))
	if text == "" {
		text = "%p"
	} else {
		text = strings.ReplaceAll(text, "{n}", "%p")
		text = strings.ReplaceAll(text, "{total}", "%P")
	}

	m := marginOffset(strParam(params, "customMargin"))
	var dx, dy int
	if strings.Contains(pos, "l") {
		dx = m
	} else if strings.Contains(pos, "r") {
		dx = -m
	}
	if strings.Contains(pos, "t") {
		dy = -m
	} else if strings.Contains(pos, "b") {
		dy = m
	}

	desc := fmt.Sprintf("fontname:%s, points:%d, pos:%s, offset:%d %d, scale:1 abs, rot:0", fontName, fontSize, pos, dx, dy)
	wm, err := api.TextWatermark(text, desc, true, false, types.POINTS)
	if err != nil {
		return fmt.Errorf("addPageNumbers: %w", err)
	}

	pages := parsePageSelection(strParam(params, "pagesToNumber"))
	return api.AddWatermarks(readers[0], out, pages, wm, conf)
}

func addStampOp(req *OpRequest, out *bytes.Buffer) ([]OutputFileDesc, map[string]interface{}, error) {
	conf := baseConf()
	inputs := req.InputFiles()
	stampType := strParam(req.Params, "stampType")
	if stampType == "" {
		stampType = "text"
	}

	pos := positionAnchor(intParam(req.Params, "position", 5))
	rot := int(floatParam(req.Params, "rotation", 0))
	opacity := floatParam(req.Params, "opacity", 50) / 100.0
	if opacity < 0 {
		opacity = 0
	} else if opacity > 1 {
		opacity = 1
	}

	var wm *model.Watermark
	var err error

	if stampType == "image" {
		imgFile, ok := req.FileByRole("stamp")
		if !ok {
			return nil, nil, errors.New("addStamp: imagem de carimbo (role=stamp) é obrigatória")
		}
		desc := fmt.Sprintf("pos:%s, rot:%d, opacity:%.2f, scale:0.25 rel", pos, rot, opacity)
		wm, err = api.ImageWatermarkForReader(imgFile.Reader, desc, true, false, types.POINTS)
	} else {
		text := strParam(req.Params, "stampText")
		if strings.TrimSpace(text) == "" {
			return nil, nil, errors.New("addStamp: stampText é obrigatório")
		}
		fontSize := intParam(req.Params, "fontSize", 40)
		colorHex := strParam(req.Params, "customColor")
		if colorHex == "" {
			colorHex = "#d3d3d3"
		}
		desc := fmt.Sprintf("points:%d, pos:%s, rot:%d, opacity:%.2f, fillcolor:%s, scale:1 abs", fontSize, pos, rot, opacity, colorHex)
		wm, err = api.TextWatermark(text, desc, true, false, types.POINTS)
	}
	if err != nil {
		return nil, nil, fmt.Errorf("addStamp: %w", err)
	}

	pages := parsePageSelection(strParam(req.Params, "pageNumbers"))
	if err := api.AddWatermarks(inputs[0].Reader, out, pages, wm, conf); err != nil {
		return nil, nil, err
	}

	return []OutputFileDesc{{
		Name:   "stamped_output.pdf",
		Mime:   "application/pdf",
		Offset: 0,
		Length: out.Len(),
	}}, nil, nil
}

func addAttachmentsOp(req *OpRequest, out *bytes.Buffer) ([]OutputFileDesc, map[string]interface{}, error) {
	conf := baseConf()
	inputs := req.InputFiles()
	attachments := req.FilesByRole("attachment")
	if len(attachments) == 0 {
		return nil, nil, errors.New("addAttachments: ao menos um anexo (role=attachment) é obrigatório")
	}

	ctx, err := api.ReadAndValidate(inputs[0].Reader, conf)
	if err != nil {
		return nil, nil, err
	}

	coll := boolParam(req.Params, "collection")
	for _, att := range attachments {
		a := model.Attachment{
			Reader:   att.Reader,
			FileName: att.Name,
			Desc:     att.Mime,
		}
		if err := ctx.AddAttachment(a, coll); err != nil {
			return nil, nil, fmt.Errorf("addAttachments (%s): %w", att.Name, err)
		}
	}

	if err := api.Write(ctx, out, conf); err != nil {
		return nil, nil, err
	}

	return []OutputFileDesc{{
		Name:   "attached_output.pdf",
		Mime:   "application/pdf",
		Offset: 0,
		Length: out.Len(),
	}}, nil, nil
}

const minimalBlankPDF = `%PDF-1.4
1 0 obj << /Type /Catalog /Pages 2 0 R >> endobj
2 0 obj << /Type /Pages /Kids [3 0 R] /Count 1 >> endobj
3 0 obj << /Type /Page /Parent 2 0 R /MediaBox [0 0 595 842] >> endobj
xref
0 4
0000000000 65535 f 
0000000009 00000 n 
0000000058 00000 n 
0000000115 00000 n 
trailer << /Size 4 /Root 1 0 R >>
startxref
185
%%EOF
`

func createPortfolioOp(req *OpRequest, out *bytes.Buffer) ([]OutputFileDesc, map[string]interface{}, error) {
	conf := baseConf()
	inputs := req.InputFiles()
	if len(inputs) == 0 {
		return nil, nil, errors.New("createPortfolio: ao menos um arquivo é obrigatório")
	}

	ctx, err := api.ReadAndValidate(strings.NewReader(minimalBlankPDF), conf)
	if err != nil {
		return nil, nil, err
	}

	for _, f := range inputs {
		a := model.Attachment{
			Reader:   f.Reader,
			FileName: f.Name,
			Desc:     f.Mime,
		}
		if err := ctx.AddAttachment(a, true); err != nil {
			return nil, nil, fmt.Errorf("createPortfolio (%s): %w", f.Name, err)
		}
	}

	if err := api.Write(ctx, out, conf); err != nil {
		return nil, nil, err
	}

	return []OutputFileDesc{{
		Name:   "portfolio.pdf",
		Mime:   "application/pdf",
		Offset: 0,
		Length: out.Len(),
	}}, nil, nil
}

func importImagesOp(req *OpRequest, out *bytes.Buffer) ([]OutputFileDesc, map[string]interface{}, error) {
	conf := baseConf()
	inputs := req.InputFiles()
	imgs := make([]io.Reader, len(inputs))
	for i, f := range inputs {
		imgs[i] = f.Reader
	}

	imp, err := api.Import("pos:full, scale:1.0", types.POINTS)
	if err != nil {
		return nil, nil, err
	}

	if err := api.ImportImages(nil, out, imgs, imp, conf); err != nil {
		return nil, nil, err
	}

	return []OutputFileDesc{{
		Name:   "images_converted.pdf",
		Mime:   "application/pdf",
		Offset: 0,
		Length: out.Len(),
	}}, nil, nil
}
