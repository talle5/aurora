package main

import (
	"bytes"
	"io"

	"github.com/pdfcpu/pdfcpu/pkg/pdfcpu/model"
	"github.com/pdfcpu/pdfcpu/pkg/pdfcpu/types"
)

var mutableConf = model.Configuration{
	CreationDate:                    "",
	Version:                         "",
	CheckFileNameExt:                true,
	Reader15:                        true,
	DecodeAllStreams:                false,
	ValidationMode:                  1,
	ValidateLinks:                   false,
	Eol:                             types.EolLF,
	WriteObjectStream:               true,
	WriteXRefStream:                 true,
	EncryptUsingAES:                 true,
	EncryptKeyLength:                256,
	Permissions:                     63687,
	TimestampFormat:                 "2006-01-02 15:04",
	DateFormat:                      "2006-01-02",
	Optimize:                        true,
	OptimizeBeforeWriting:           true,
	OptimizeResourceDicts:           true,
	OptimizeDuplicateContentStreams: false,
	CreateBookmarks:                 true,
	MergeBookmarkMode:               "wrap",
	NeedAppearances:                 false,
	Offline:                         false,
	Timeout:                         5,
	PreferredCertRevocationChecker:  0,
	FormFieldListMaxColWidth:        0,
	Limits:                          model.DefaultResourceLimits(),
}

type InputFileDesc struct {
	Role   string `json:"role"`
	Name   string `json:"name"`
	Mime   string `json:"mime"`
	Offset int    `json:"offset"`
	Length int    `json:"length"`
}

type InputFile struct {
	Role   string
	Name   string
	Mime   string
	Data   []byte
	Reader io.ReadSeeker
}

type OutputFileDesc struct {
	Name   string `json:"name"`
	Mime   string `json:"mime"`
	Offset int    `json:"offset"`
	Length int    `json:"length"`
}

type ExecRequest struct {
	Op     string                 `json:"op"`
	Files  []InputFileDesc        `json:"files"`
	Params map[string]interface{} `json:"params"`
}

type ExecResponse struct {
	Ptr   uint64                 `json:"ptr"`
	Files []OutputFileDesc       `json:"files"`
	Meta  map[string]interface{} `json:"meta,omitempty"`
}

type PipelineStep struct {
	Op     string                 `json:"op"`
	Params map[string]interface{} `json:"params"`
}

type PipelineRequest struct {
	Files []InputFileDesc `json:"files"`
	Steps []PipelineStep  `json:"steps"`
}

type ManifestEntry struct {
	MinFiles  int  `json:"minFiles"`
	MultiFile bool `json:"multiFile"`
}

type WasmManifest struct {
	ProtocolVersion int                      `json:"protocolVersion"`
	Operations      map[string]ManifestEntry `json:"operations"`
}

type OpRequest struct {
	Files  []InputFile
	Params map[string]interface{}
}

func (r *OpRequest) InputFiles() []InputFile {
	var out []InputFile
	for _, f := range r.Files {
		if f.Role == "" || f.Role == "input" {
			out = append(out, f)
		}
	}
	return out
}

func (r *OpRequest) InputReaders() []io.ReadSeeker {
	inputs := r.InputFiles()
	readers := make([]io.ReadSeeker, len(inputs))
	for i, f := range inputs {
		readers[i] = f.Reader
	}
	return readers
}

func (r *OpRequest) FilesByRole(role string) []InputFile {
	var out []InputFile
	for _, f := range r.Files {
		if f.Role == role {
			out = append(out, f)
		}
	}
	return out
}

func (r *OpRequest) FileByRole(role string) (InputFile, bool) {
	for _, f := range r.Files {
		if f.Role == role {
			return f, true
		}
	}
	return InputFile{}, false
}

type OpFunc func(req *OpRequest, out *bytes.Buffer) ([]OutputFileDesc, map[string]interface{}, error)

type Api struct {
	Name      string
	MinFiles  int
	MultiFile bool
	Fn        OpFunc
}
