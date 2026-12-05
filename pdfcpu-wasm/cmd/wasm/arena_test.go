package main

import (
	"bytes"
	"encoding/json"
	"strings"
	"testing"
)

func TestBufferArenaReuseAndHighWaterMark(t *testing.T) {
	arena := NewBufferArena()

	if cap(arena.inBuf) != initialSlabCap {
		t.Fatalf("expected initial inBuf cap %d, got %d", initialSlabCap, cap(arena.inBuf))
	}

	// Acquiring <= initialSlabCap reuses pre-allocated backing array
	s1 := arena.AcquireInput(1024)
	if len(s1) != 1024 || cap(s1) != initialSlabCap {
		t.Fatalf("unexpected slice shape len=%d cap=%d", len(s1), cap(s1))
	}
	ptr1 := &s1[0]

	arena.Release()
	s2 := arena.AcquireInput(2048)
	if &s2[0] != ptr1 {
		t.Fatal("expected small AcquireInput after Release to reuse the same slab backing array")
	}

	// Acquiring > maxRetainedCap grows temporarily and is reclaimed on Release
	huge := maxRetainedCap + 1024
	s3 := arena.AcquireInput(huge)
	if len(s3) != huge || cap(s3) < huge {
		t.Fatalf("expected huge allocation >= %d, got cap=%d", huge, cap(s3))
	}

	out := arena.PrepareOut(maxRetainedCap + 2048)
	if out.Cap() < maxRetainedCap+2048 {
		t.Fatalf("expected outBuf to grow >= %d, got %d", maxRetainedCap+2048, out.Cap())
	}

	arena.Release()
	if cap(arena.inBuf) != initialSlabCap {
		t.Fatalf("expected oversized inBuf to be reclaimed to %d, got %d", initialSlabCap, cap(arena.inBuf))
	}
	if arena.outBuf.Cap() > maxRetainedCap {
		t.Fatalf("expected oversized outBuf to be reclaimed <= %d, got %d", maxRetainedCap, arena.outBuf.Cap())
	}
}

func TestExecuteRequestBoundsAndValidation(t *testing.T) {
	arena := NewBufferArena()
	in := arena.AcquireInput(10)
	copy(in, "0123456789")

	cases := []struct {
		name    string
		req     ExecRequest
		wantErr string
	}{
		{
			name:    "unknown op",
			req:     ExecRequest{Op: "nonexistent"},
			wantErr: "operação desconhecida",
		},
		{
			name: "negative offset",
			req: ExecRequest{
				Op:    "rotate",
				Files: []InputFileDesc{{Role: "input", Name: "a.pdf", Offset: -1, Length: 5}},
			},
			wantErr: "fora dos limites",
		},
		{
			name: "out of bounds length",
			req: ExecRequest{
				Op:    "rotate",
				Files: []InputFileDesc{{Role: "input", Name: "a.pdf", Offset: 6, Length: 5}},
			},
			wantErr: "fora dos limites",
		},
		{
			name: "insufficient files for merge",
			req: ExecRequest{
				Op:    "merge",
				Files: []InputFileDesc{{Role: "input", Name: "a.pdf", Offset: 0, Length: 5}},
			},
			wantErr: "pelo menos 2 arquivo(s)",
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			raw, _ := json.Marshal(tc.req)
			_, err := executeRequest(arena, string(raw))
			if err == nil || !strings.Contains(err.Error(), tc.wantErr) {
				t.Fatalf("expected error containing %q, got %v", tc.wantErr, err)
			}
		})
	}
}

func TestExecutePipelinePingPongAndAuxFiles(t *testing.T) {
	arena := NewBufferArena()
	payload := []byte("HELLO")
	aux := []byte("|AUX")
	slab := arena.AcquireInput(len(payload) + len(aux))
	copy(slab, payload)
	copy(slab[len(payload):], aux)

	mockReg := map[string]Api{
		"stepAppendAux": {
			Name:     "stepAppendAux",
			MinFiles: 1,
			Fn: func(req *OpRequest, out *bytes.Buffer) ([]OutputFileDesc, map[string]interface{}, error) {
				inFiles := req.InputFiles()
				wm, ok := req.FileByRole("watermark")
				if !ok {
					t.Fatal("expected auxiliary watermark file to persist across pipeline steps")
				}
				suffix, _ := req.Params["suffix"].(string)
				out.Write(inFiles[0].Data)
				out.Write(wm.Data)
				out.WriteString(suffix)
				return []OutputFileDesc{{Name: "step.pdf", Mime: "application/pdf", Offset: 0, Length: out.Len()}}, nil, nil
			},
		},
	}

	req := PipelineRequest{
		Files: []InputFileDesc{
			{Role: "input", Name: "doc.pdf", Mime: "application/pdf", Offset: 0, Length: len(payload)},
			{Role: "watermark", Name: "wm.png", Mime: "image/png", Offset: len(payload), Length: len(aux)},
		},
		Steps: []PipelineStep{
			{Op: "stepAppendAux", Params: map[string]interface{}{"suffix": "-1"}},
			{Op: "stepAppendAux", Params: map[string]interface{}{"suffix": "-2"}},
			{Op: "stepAppendAux", Params: map[string]interface{}{"suffix": "-3"}},
		},
	}

	raw, _ := json.Marshal(req)
	res, err := executePipelineWithRegistry(mockReg, arena, string(raw))
	if err != nil {
		t.Fatalf("pipeline failed: %v", err)
	}
	if len(res.Files) != 1 || res.Ptr == 0 {
		t.Fatalf("unexpected pipeline response: %+v", res)
	}

	got := string(arena.activeOut[res.Files[0].Offset : res.Files[0].Offset+res.Files[0].Length])
	want := "HELLO|AUX-1|AUX-2|AUX-3"
	if got != want {
		t.Fatalf("got %q, want %q", got, want)
	}
}
