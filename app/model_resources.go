package main

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"time"
)

// Model assets, verified downloads and acquisition progress.
type resource struct {
	name, sum string
	size      int64
}

var defaultResources = []resource{
	{"Qwen3.5-4B-Q4_K_M.gguf", "00fe7986ff5f6b463e62455821146049db6f9313603938a70800d1fb69ef11a4", 2740937888},
	{"mmproj-F16.gguf", "cd88edcf8d031894960bb0c9c5b9b7e1fea6ebee02b9f7ce925a00d12891f864", 672423616},
}

const defaultModelBase = "https://huggingface.co/unsloth/Qwen3.5-4B-GGUF/resolve/e87f176479d0855a907a41277aca2f8ee7a09523/"

func modelProfile() (string, string, []resource) {
	return modelProfileFor("configured")
}

func modelProfileFor(selection string) (string, string, []resource) {
	if selection == "configured" {
		selection = os.Getenv("LOCAL_RENAMER_MODEL_PROFILE")
	}
	if selection == "off" {
		return "Off", "", nil
	}
	if selection == "qwen3.5-9b" {
		return "Qwen3.5-9B", "https://huggingface.co/unsloth/Qwen3.5-9B-GGUF/resolve/99a1b2185534379e6e8b5ec869da25d3e7b3f73c/", []resource{
			{"Qwen3.5-9B-Q4_K_M.gguf", "03b74727a860a56338e042c4420bb3f04b2fec5734175f4cb9fa853daf52b7e8", 5680522464},
			{"mmproj-Qwen3.5-9B-F16.gguf", "f70dc3509053962b0d0d3ee8a7eacebf5d60aa560cad78254ae8698516ae029f", 918166080},
		}
	}
	if selection == "qwen2.5-vl-3b" {
		return "Qwen2.5-VL-3B", "https://huggingface.co/ggml-org/Qwen2.5-VL-3B-Instruct-GGUF/resolve/5037fcf163dd95d1e41d1974465f0898ed108ca2/", []resource{
			{"Qwen2.5-VL-3B-Instruct-Q4_K_M.gguf", "d02fe9b69ad8cadbbd228e387667af66612c44bed29ffc8eb1e7caf9ac486c12", 1929901056},
			{"mmproj-Qwen2.5-VL-3B-Instruct-Q8_0.gguf", "980c9b2f78c04e6cff93d277ada09e768394f112d75db3b4e9dea8a69f9fb904", 844757728},
		}
	}
	return "Qwen3.5-4B", defaultModelBase, defaultResources
}

func modelFileAvailable(path string, r resource) bool {
	info, err := os.Stat(path)
	return err == nil && info.Mode().IsRegular() && info.Size() == r.size
}
func modelReadyFor(dir, selection string) bool {
	_, _, resources := modelProfileFor(selection)
	for _, r := range resources {
		if !modelFileAvailable(filepath.Join(dir, r.name), r) {
			return false
		}
	}
	return true
}
func (a *application) download() error {
	a.mu.Lock()
	defer a.mu.Unlock()
	if a.v.Busy || a.v.Closing {
		return errors.New("The app is busy or closing")
	}
	selection := a.activeSettings().AI.Model
	if modelReadyFor(a.modelDir, selection) {
		return nil
	}
	ctx := a.begin("download")
	a.v.Downloaded = 0
	go func() {
		err := fetchModelsFor(ctx, a.modelDir, selection, func(n int64) { a.mu.Lock(); a.v.Downloaded = n; a.mu.Unlock() })
		if errors.Is(err, context.Canceled) {
			err = nil
		}
		a.finish(err)
	}()
	return nil
}

func fetchModelsFor(ctx context.Context, dir, selection string, progress func(int64)) error {
	if err := os.MkdirAll(dir, 0700); err != nil {
		return err
	}
	_, base, resources := modelProfileFor(selection)
	var downloaded int64
	for _, r := range resources {
		out := filepath.Join(dir, r.name)
		if !modelFileAvailable(out, r) {
			if err := fetchModel(ctx, dir, base, r, downloaded, progress); err != nil {
				return err
			}
		}
		downloaded += r.size
		progress(downloaded)
	}
	return nil
}

type progressWriter struct {
	count    int64
	progress func(int64)
	next     int64
}

func (p *progressWriter) Write(data []byte) (int, error) {
	p.count += int64(len(data))
	if p.count >= p.next {
		p.progress(p.count)
		p.next = p.count + 4<<20
	}
	return len(data), nil
}

var downloadTransport = func() *http.Transport {
	transport := http.DefaultTransport.(*http.Transport).Clone()
	transport.ResponseHeaderTimeout = 45 * time.Second
	return transport
}()

type deadlineReader struct {
	reader io.Reader
	idle   *time.Timer
}

func (r deadlineReader) Read(p []byte) (int, error) {
	n, err := r.reader.Read(p)
	if n > 0 {
		r.idle.Reset(60 * time.Second)
	}
	return n, err
}
func fetchModel(ctx context.Context, dir, base string, r resource, offset int64, progress func(int64)) error {
	ctx, cancel := context.WithCancelCause(ctx)
	defer cancel(nil)
	remoteName := r.name
	if remoteName == "mmproj-Qwen3.5-9B-F16.gguf" {
		remoteName = "mmproj-F16.gguf"
	}
	req, err := http.NewRequestWithContext(ctx, "GET", base+remoteName+"?download=true", nil)
	if err != nil {
		return err
	}
	resp, err := (&http.Client{Timeout: 2 * time.Hour, Transport: downloadTransport}).Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	if resp.StatusCode != 200 {
		return fmt.Errorf("model download returned HTTP %d", resp.StatusCode)
	}
	f, err := os.CreateTemp(dir, "model-download-*.part")
	if err != nil {
		return err
	}
	defer os.Remove(f.Name())
	hash := sha256.New()
	counter := &progressWriter{count: offset, progress: progress, next: offset}
	idle := time.AfterFunc(60*time.Second, func() {
		cancel(errors.New("The model download stopped receiving data for one minute. Retry the download."))
	})
	defer idle.Stop()
	n, writeErr := io.Copy(io.MultiWriter(f, hash, counter), io.LimitReader(deadlineReader{resp.Body, idle}, r.size+1))
	if cause := context.Cause(ctx); writeErr != nil && cause != nil {
		writeErr = cause
	}
	closeErr := f.Close()
	if writeErr != nil || closeErr != nil {
		return errors.Join(writeErr, closeErr)
	}
	if n != r.size || hex.EncodeToString(hash.Sum(nil)) != r.sum {
		return errors.New("download checksum or file size did not match")
	}
	return os.Rename(f.Name(), filepath.Join(dir, r.name))
}
