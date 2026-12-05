package main

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"time"

	"github.com/pdfcpu/pdfcpu/pkg/pdfcpu/model"
)

const protocolVersion = 2

var operationRegistry = buildRegistry()

func baseConf() *model.Configuration {
	conf := mutableConf
	conf.CreationDate = time.Now().Format("2006-01-02 15:04")
	return &conf
}

type legacyOperation func(readers []io.ReadSeeker, params map[string]interface{}, out *bytes.Buffer) error

func singleOutputOp(defaultName, mime string, fn legacyOperation) OpFunc {
	return func(req *OpRequest, out *bytes.Buffer) ([]OutputFileDesc, map[string]interface{}, error) {
		if err := fn(req.InputReaders(), req.Params, out); err != nil {
			return nil, nil, err
		}
		return []OutputFileDesc{
			{
				Name:   defaultName,
				Mime:   mime,
				Offset: 0,
				Length: out.Len(),
			},
		}, nil, nil
	}
}

func singlePdfOp(defaultName string, fn legacyOperation) OpFunc {
	return singleOutputOp(defaultName, "application/pdf", fn)
}

func singleJsonOp(defaultName string, fn legacyOperation) OpFunc {
	return singleOutputOp(defaultName, "application/json", fn)
}

func buildRegistry() map[string]Api {
	apis := []Api{
		{Name: "merge", MinFiles: 2, MultiFile: false, Fn: singlePdfOp("merged_output.pdf", merge)},
		{Name: "rotate", MinFiles: 1, MultiFile: false, Fn: singlePdfOp("rotated_output.pdf", rotate)},
		{Name: "optimize", MinFiles: 1, MultiFile: false, Fn: singlePdfOp("compressed_output.pdf", optimize)},
		{Name: "crop", MinFiles: 1, MultiFile: false, Fn: singlePdfOp("cropped_output.pdf", crop)},
		{Name: "validateSignatures", MinFiles: 1, MultiFile: false, Fn: singleJsonOp("validation.json", validate)},
		{Name: "encrypt", MinFiles: 1, MultiFile: false, Fn: singlePdfOp("protected_output.pdf", encrypt)},
		{Name: "unlockForm", MinFiles: 1, MultiFile: false, Fn: singlePdfOp("unlocked_output.pdf", UnlockForm)},
		{Name: "zoom", MinFiles: 1, MultiFile: false, Fn: singlePdfOp("scaled_output.pdf", Zoom)},
		{Name: "removeSignatures", MinFiles: 1, MultiFile: false, Fn: singlePdfOp("unsigned_output.pdf", RemoveSignatures)},
		{Name: "removePages", MinFiles: 1, MultiFile: false, Fn: singlePdfOp("removed_pages_output.pdf", RemovePages)},
		{Name: "extractImages", MinFiles: 1, MultiFile: true, Fn: extractImagesOp},
		{Name: "addWaterMark", MinFiles: 1, MultiFile: false, Fn: AddWaterMarkOp},
		{Name: "removePassword", MinFiles: 1, MultiFile: false, Fn: singlePdfOp("decrypted_output.pdf", RemovePass)},
		{Name: "getInfo", MinFiles: 1, MultiFile: false, Fn: singleJsonOp("info.json", GetInfo)},
		{Name: "booklet", MinFiles: 1, MultiFile: false, Fn: singlePdfOp("booklet_output.pdf", Booklet)},
		{Name: "singlePage", MinFiles: 1, MultiFile: false, Fn: singlePdfOp("single_page_output.pdf", SinglePage)},
		{Name: "split", MinFiles: 1, MultiFile: true, Fn: splitOp},
		{Name: "collectPages", MinFiles: 1, MultiFile: false, Fn: singlePdfOp("rearranged_output.pdf", collectPages)},
		{Name: "pageLayout", MinFiles: 1, MultiFile: false, Fn: singlePdfOp("layout_output.pdf", pageLayout)},
		{Name: "changePermissions", MinFiles: 1, MultiFile: false, Fn: singlePdfOp("permissions_output.pdf", changePermissions)},
		{Name: "changeMetadata", MinFiles: 1, MultiFile: false, Fn: singlePdfOp("metadata_output.pdf", changeMetadata)},
		{Name: "extractBookmarks", MinFiles: 1, MultiFile: false, Fn: singleJsonOp("bookmarks.json", extractBookmarks)},
		{Name: "addBookmarks", MinFiles: 1, MultiFile: false, Fn: singlePdfOp("bookmarks_output.pdf", addBookmarks)},
		{Name: "overlayPdfs", MinFiles: 1, MultiFile: false, Fn: overlayPdfsOp},
		{Name: "addPageNumbers", MinFiles: 1, MultiFile: false, Fn: singlePdfOp("numbered_output.pdf", addPageNumbers)},
		{Name: "addStamp", MinFiles: 1, MultiFile: false, Fn: addStampOp},
		{Name: "addAttachments", MinFiles: 1, MultiFile: false, Fn: addAttachmentsOp},
		{Name: "createPortfolio", MinFiles: 1, MultiFile: false, Fn: createPortfolioOp},
		{Name: "importImages", MinFiles: 1, MultiFile: false, Fn: importImagesOp},
	}

	reg := make(map[string]Api, len(apis))
	for _, apiEntry := range apis {
		reg[apiEntry.Name] = apiEntry
	}
	return reg
}

func buildManifest(reg map[string]Api) WasmManifest {
	ops := make(map[string]ManifestEntry, len(reg))
	for name, entry := range reg {
		ops[name] = ManifestEntry{
			MinFiles:  entry.MinFiles,
			MultiFile: entry.MultiFile,
		}
	}
	return WasmManifest{
		ProtocolVersion: protocolVersion,
		Operations:      ops,
	}
}

func sliceInputFiles(inBuf []byte, descs []InputFileDesc) ([]InputFile, int, error) {
	files := make([]InputFile, len(descs))
	totalInputBytes := 0
	for i, d := range descs {
		if d.Offset < 0 || d.Length < 0 || d.Offset+d.Length > len(inBuf) {
			return nil, 0, fmt.Errorf("arquivo %d (%q) fora dos limites do buffer (offset=%d length=%d slab=%d)", i, d.Name, d.Offset, d.Length, len(inBuf))
		}
		role := d.Role
		if role == "" {
			role = "input"
		}
		data := inBuf[d.Offset : d.Offset+d.Length]
		files[i] = InputFile{
			Role:   role,
			Name:   d.Name,
			Mime:   d.Mime,
			Data:   data,
			Reader: bytes.NewReader(data),
		}
		if role == "input" {
			totalInputBytes += d.Length
		}
	}
	return files, totalInputBytes, nil
}

func estimateOutCapacity(totalInputBytes int) int {
	return totalInputBytes + totalInputBytes/10 + 4096
}

func executeRequest(arena *BufferArena, rawReq string) (ExecResponse, error) {
	return executeRequestWithRegistry(operationRegistry, arena, rawReq)
}

func executeRequestWithRegistry(reg map[string]Api, arena *BufferArena, rawReq string) (ExecResponse, error) {
	var req ExecRequest
	if err := json.Unmarshal([]byte(rawReq), &req); err != nil {
		return ExecResponse{}, fmt.Errorf("request JSON inválido: %w", err)
	}

	apiEntry, ok := reg[req.Op]
	if !ok {
		return ExecResponse{}, fmt.Errorf("operação desconhecida: %q", req.Op)
	}

	files, totalInputBytes, err := sliceInputFiles(arena.InputBytes(), req.Files)
	if err != nil {
		return ExecResponse{}, err
	}

	opReq := &OpRequest{
		Files:  files,
		Params: req.Params,
	}
	if opReq.Params == nil {
		opReq.Params = map[string]interface{}{}
	}

	if len(opReq.InputFiles()) < apiEntry.MinFiles {
		return ExecResponse{}, fmt.Errorf("%s: são necessários pelo menos %d arquivo(s)", req.Op, apiEntry.MinFiles)
	}

	out := arena.PrepareOut(estimateOutCapacity(totalInputBytes))
	outDescs, meta, err := apiEntry.Fn(opReq, out)
	if err != nil {
		return ExecResponse{}, fmt.Errorf("%s: %w", req.Op, err)
	}

	ptr := arena.PinOutput(out.Bytes())
	return ExecResponse{
		Ptr:   uint64(ptr),
		Files: outDescs,
		Meta:  meta,
	}, nil
}

func executePipeline(arena *BufferArena, rawReq string) (ExecResponse, error) {
	return executePipelineWithRegistry(operationRegistry, arena, rawReq)
}

func executePipelineWithRegistry(reg map[string]Api, arena *BufferArena, rawReq string) (ExecResponse, error) {
	var req PipelineRequest
	if err := json.Unmarshal([]byte(rawReq), &req); err != nil {
		return ExecResponse{}, fmt.Errorf("pipeline JSON inválido: %w", err)
	}
	if len(req.Steps) == 0 {
		return ExecResponse{}, errors.New("pipeline: lista de etapas vazia")
	}

	allFiles, _, err := sliceInputFiles(arena.InputBytes(), req.Files)
	if err != nil {
		return ExecResponse{}, err
	}

	var currentInputs []InputFile
	var auxFiles []InputFile
	for _, f := range allFiles {
		if f.Role == "" || f.Role == "input" {
			currentInputs = append(currentInputs, f)
		} else {
			auxFiles = append(auxFiles, f)
		}
	}

	var lastBuf *bytes.Buffer
	var lastDescs []OutputFileDesc
	var lastMeta map[string]interface{}

	for i, step := range req.Steps {
		apiEntry, ok := reg[step.Op]
		if !ok {
			return ExecResponse{}, fmt.Errorf("pipeline step %d: operação desconhecida %q", i, step.Op)
		}
		if len(currentInputs) < apiEntry.MinFiles {
			return ExecResponse{}, fmt.Errorf("pipeline step %d (%s): são necessários pelo menos %d arquivo(s)", i, step.Op, apiEntry.MinFiles)
		}

		stepInputBytes := 0
		for _, f := range currentInputs {
			stepInputBytes += len(f.Data)
		}

		var targetBuf *bytes.Buffer
		if i%2 == 0 {
			targetBuf = arena.PrepareOut(estimateOutCapacity(stepInputBytes))
		} else {
			targetBuf = arena.PrepareScratch(estimateOutCapacity(stepInputBytes))
		}

		combined := make([]InputFile, 0, len(currentInputs)+len(auxFiles))
		combined = append(combined, currentInputs...)
		combined = append(combined, auxFiles...)

		params := step.Params
		if params == nil {
			params = map[string]interface{}{}
		}

		outDescs, meta, err := apiEntry.Fn(&OpRequest{Files: combined, Params: params}, targetBuf)
		if err != nil {
			return ExecResponse{}, fmt.Errorf("pipeline step %d (%s): %w", i, step.Op, err)
		}

		bufBytes := targetBuf.Bytes()
		nextInputs := make([]InputFile, len(outDescs))
		for j, od := range outDescs {
			if od.Offset < 0 || od.Length < 0 || od.Offset+od.Length > len(bufBytes) {
				return ExecResponse{}, fmt.Errorf("pipeline step %d (%s): saída %d fora dos limites", i, step.Op, j)
			}
			data := bufBytes[od.Offset : od.Offset+od.Length]
			nextInputs[j] = InputFile{
				Role:   "input",
				Name:   od.Name,
				Mime:   od.Mime,
				Data:   data,
				Reader: bytes.NewReader(data),
			}
		}

		currentInputs = nextInputs
		lastBuf = targetBuf
		lastDescs = outDescs
		lastMeta = meta
	}

	ptr := arena.PinOutput(lastBuf.Bytes())
	return ExecResponse{
		Ptr:   uint64(ptr),
		Files: lastDescs,
		Meta:  lastMeta,
	}, nil
}
