package main

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"slices"
	"strings"

	"github.com/pdfcpu/pdfcpu/pkg/api"
	"github.com/pdfcpu/pdfcpu/pkg/pdfcpu"
	"github.com/pdfcpu/pdfcpu/pkg/pdfcpu/model"
	"github.com/pdfcpu/pdfcpu/pkg/pdfcpu/types"
)

func merge(readers []io.ReadSeeker, _ map[string]interface{}, out *bytes.Buffer) error {
	return api.MergeRaw(readers, out, false, baseConf())
}

func rotate(readers []io.ReadSeeker, params map[string]interface{}, out *bytes.Buffer) error {
	rotation := 90
	if r, ok := params["rotation"].(float64); ok {
		rotation = int(r)
	}
	if rotation%90 != 0 {
		return fmt.Errorf("rotação deve ser múltiplo de 90, recebeu %d", rotation)
	}

	return api.Rotate(readers[0], out, rotation, nil, baseConf())
}

func optimize(readers []io.ReadSeeker, _ map[string]interface{}, out *bytes.Buffer) error {
	return api.Optimize(readers[0], out, baseConf())
}

func crop(readers []io.ReadSeeker, params map[string]interface{}, out *bytes.Buffer) error {
	var x, y, w, h float64
	if v, ok := params["x"].(float64); ok {
		x = v
	}
	if v, ok := params["y"].(float64); ok {
		y = v
	}
	if v, ok := params["width"].(float64); ok {
		w = v
	}
	if v, ok := params["height"].(float64); ok {
		h = v
	}
	cropRegion := &model.Box{
		Rect: types.NewRectangle(x, y, x+w, y+h),
	}
	return api.Crop(readers[0], out, []string{"1-"}, cropRegion, baseConf())
}

func validate(readers []io.ReadSeeker, params map[string]interface{}, out *bytes.Buffer) error {
	conf := baseConf()
	conf.Cmd = model.VALIDATESIGNATURES

	validateAll := false
	if v, ok := params["validateAll"].(bool); ok {
		validateAll = v
	}

	if err := pdfcpu.LoadCertificates(); err != nil {
		return fmt.Errorf("erro ao carregar certificados: %v", err)
	}

	f := readers[0]
	fAt, ok := f.(io.ReaderAt)
	if !ok {
		return fmt.Errorf("arquivo não suporta leitura aleatória (io.ReaderAt)")
	}

	ctx, err := api.ReadContext(f, conf)
	if err != nil {
		return err
	}
	if err := api.ValidateContext(ctx); err != nil {
		return err
	}
	if err := api.OptimizeContext(ctx); err != nil {
		return err
	}

	if len(ctx.Signatures) == 0 && !ctx.SignatureExist && !ctx.AppendOnly {
		out.Write([]byte("[]"))
		return nil
	}

	results, err := pdfcpu.ValidateSignatures(fAt, ctx, validateAll)
	if err != nil {
		return err
	}

	jsonBytes, err := json.Marshal(results)
	if err != nil {
		return fmt.Errorf("falha ao serializar JSON: %v", err)
	}

	out.Write(jsonBytes)
	return nil
}

func encrypt(readers []io.ReadSeeker, params map[string]interface{}, out *bytes.Buffer) error {
	viewPass, _ := params["password"].(string)
	ownerPass, _ := params["ownerPassword"].(string)
	return Rencrypt(readers[0], out, viewPass, nil, ownerPass, nil)
}

func Rencrypt(readers io.ReadSeeker, out *bytes.Buffer, viewPass string, newviewPass *string, ownerPass string, newOwnerPass *string) error {
	conf := baseConf()
	conf.UserPW = viewPass
	conf.OwnerPW = ownerPass

	if newOwnerPass != nil && newviewPass != nil {
		conf.UserPWNew = newviewPass
		conf.OwnerPWNew = newOwnerPass
	}

	return api.Encrypt(readers, out, conf)
}

func UnlockForm(readers []io.ReadSeeker, _ map[string]interface{}, out *bytes.Buffer) error {
	return api.UnlockFormFields(readers[0], out, nil, baseConf())
}

func Zoom(readers []io.ReadSeeker, params map[string]interface{}, out *bytes.Buffer) error {
	escala, ok := params["scaleFactor"].(float64)
	if !ok || escala <= 0 {
		return errors.New("zoom: scaleFactor numérico positivo é obrigatório")
	}
	zoom := model.Zoom{
		Factor: escala,
	}
	return api.Zoom(readers[0], out, nil, &zoom, baseConf())
}

func RemovePages(readers []io.ReadSeeker, params map[string]interface{}, out *bytes.Buffer) error {
	pages, ok := params["pageNumbers"].(string)
	if !ok || strings.TrimSpace(pages) == "" {
		return errors.New("removePages: pageNumbers é obrigatório")
	}
	listOfPages := strings.Split(pages, ",")
	return api.RemovePages(readers[0], out, listOfPages, baseConf())
}

func RemoveSignatures(readers []io.ReadSeeker, _ map[string]interface{}, out *bytes.Buffer) error {
	return api.RemoveSignatures(readers[0], out, baseConf())
}

func AddWaterMarkOp(req *OpRequest, out *bytes.Buffer) ([]OutputFileDesc, map[string]interface{}, error) {
	inputs := req.InputFiles()
	onTop := true
	update := false

	desc := ""
	if v, ok := req.Params["desc"].(string); ok {
		desc = v
	}

	var wm *model.Watermark
	var err error

	if wmImg, ok := req.FileByRole("watermark"); ok {
		wm, err = api.ImageWatermarkForReader(wmImg.Reader, desc, onTop, update, types.POINTS)
	} else {
		watermarkText, _ := req.Params["watermarkText"].(string)
		if watermarkText == "" {
			return nil, nil, errors.New("addWatermark: watermarkText ou imagem é obrigatório")
		}
		wm, err = api.TextWatermark(watermarkText, desc, onTop, update, types.POINTS)
	}
	if err != nil {
		return nil, nil, fmt.Errorf("addWatermark: descrição inválida: %w", err)
	}

	if err := api.AddWatermarks(inputs[0].Reader, out, nil, wm, baseConf()); err != nil {
		return nil, nil, err
	}

	return []OutputFileDesc{{
		Name:   "watermarked_output.pdf",
		Mime:   "application/pdf",
		Offset: 0,
		Length: out.Len(),
	}}, nil, nil
}

func resolveImageFormat(fileType string) (ext string, mime string) {
	switch strings.ToLower(strings.TrimSpace(fileType)) {
	case "png":
		return "png", "image/png"
	case "jpg", "jpeg":
		return "jpg", "image/jpeg"
	case "tif", "tiff":
		return "tif", "image/tiff"
	case "webp":
		return "webp", "image/webp"
	case "jp2":
		return "jp2", "image/jp2"
	default:
		fallback := strings.ToLower(strings.TrimSpace(fileType))
		if fallback == "" {
			fallback = "bin"
		}
		return fallback, "application/octet-stream"
	}
}

func extractImagesOp(req *OpRequest, out *bytes.Buffer) ([]OutputFileDesc, map[string]interface{}, error) {
	imagesPerPage, err := api.ExtractImagesRaw(req.InputReaders()[0], nil, baseConf())
	if err != nil {
		return nil, nil, err
	}

	var descs []OutputFileDesc
	idx := 0
	for pageIdx, pageImages := range imagesPerPage {
		keys := make([]int, 0, len(pageImages))
		for k := range pageImages {
			keys = append(keys, k)
		}
		slices.Sort(keys)

		for _, objNr := range keys {
			img := pageImages[objNr]
			start := out.Len()
			if _, err := io.Copy(out, img); err != nil {
				return nil, nil, err
			}
			idx++
			pageNr := img.PageNr
			if pageNr <= 0 {
				pageNr = pageIdx + 1
			}
			ext, mime := resolveImageFormat(img.FileType)
			descs = append(descs, OutputFileDesc{
				Name:   fmt.Sprintf("page_%d_img_%d.%s", pageNr, idx, ext),
				Mime:   mime,
				Offset: start,
				Length: out.Len() - start,
			})
		}
	}

	return descs, map[string]interface{}{"imageCount": len(descs)}, nil
}

func RemovePass(readers []io.ReadSeeker, params map[string]interface{}, out *bytes.Buffer) error {
	pass, _ := params["password"].(string)
	conf := baseConf()
	conf.OwnerPW = pass
	conf.UserPW = pass
	return api.Decrypt(readers[0], out, conf)
}

func GetInfo(readers []io.ReadSeeker, _ map[string]interface{}, out *bytes.Buffer) error {
	pdfInfo, err := api.PDFInfo(readers[0], "magicname.pdf", nil, true, baseConf())
	if err != nil {
		return err
	}

	result, err := json.Marshal(pdfInfo)
	if err != nil {
		return err
	}

	out.Write(result)
	return nil
}

func Booklet(readers []io.ReadSeeker, params map[string]interface{}, out *bytes.Buffer) error {
	conf := baseConf()

	pagesPerSheet := 2
	if v, ok := params["pagesPerSheet"].(float64); ok {
		pagesPerSheet = int(v)
	}

	var desc string
	if v, ok := params["desc"].(string); ok {
		desc = v
	}

	nup, err := api.PDFBookletConfig(pagesPerSheet, desc, conf)
	if err != nil {
		return fmt.Errorf("booklet: configuração inválida: %w", err)
	}

	return api.Booklet(readers[0], out, nil, nil, nup, conf)
}

func SinglePage(readers []io.ReadSeeker, _ map[string]interface{}, out *bytes.Buffer) error {
	conf := baseConf()
	conf.Cmd = model.NUP

	ctx, err := api.ReadAndValidate(readers[0], conf)
	if err != nil {
		return fmt.Errorf("singlePage: falha ao ler PDF: %w", err)
	}

	if ctx.PageCount <= 1 {
		return api.Write(ctx, out, conf)
	}

	nup, err := api.PDFGridConfig(ctx.PageCount, 1, "border:off, margin:0", conf)
	if err != nil {
		return fmt.Errorf("singlePage: falha ao configurar grid: %w", err)
	}

	pages, err := api.PagesForPageSelection(ctx.PageCount, nil, true, true)
	if err != nil {
		return fmt.Errorf("singlePage: falha ao selecionar páginas: %w", err)
	}

	if err := pdfcpu.NUpFromPDF(ctx, pages, nup); err != nil {
		return fmt.Errorf("singlePage: falha ao combinar páginas: %w", err)
	}

	return api.Write(ctx, out, conf)
}
