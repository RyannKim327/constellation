package dev

import (
	"bytes"
	"fmt"
	"io"
	"net"
	"net/http"
	"net/http/httputil"
	"net/url"
	"strconv"
	"strings"
	"sync"
	"time"
)

const (
	reloadPath    = "/__constellation_reload"
	reloadScript  = `<script>(function(){var s=new EventSource("` + reloadPath + `");s.addEventListener("reload",function(){location.reload()})})()</script>`
	maxInjectSize = 10 << 20 // 10 MiB
)

type reloadHub struct {
	mu      sync.Mutex
	clients map[chan struct{}]struct{}
}

func newReloadHub() *reloadHub {
	return &reloadHub{clients: make(map[chan struct{}]struct{})}
}

func (h *reloadHub) broadcast() {
	h.mu.Lock()
	defer h.mu.Unlock()
	for client := range h.clients {
		select {
		case client <- struct{}{}:
		default:
		}
	}
}

func (h *reloadHub) serveHTTP(w http.ResponseWriter, r *http.Request) {
	flusher, ok := w.(http.Flusher)
	if !ok {
		http.Error(w, "streaming unsupported", http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "text/event-stream")
	w.Header().Set("Cache-Control", "no-cache")
	w.Header().Set("Connection", "keep-alive")

	client := make(chan struct{}, 1)
	h.mu.Lock()
	h.clients[client] = struct{}{}
	h.mu.Unlock()
	defer func() {
		h.mu.Lock()
		delete(h.clients, client)
		h.mu.Unlock()
	}()

	fmt.Fprint(w, ": connected\n\n")
	flusher.Flush()

	keepAlive := time.NewTicker(15 * time.Second)
	defer keepAlive.Stop()

	for {
		select {
		case <-r.Context().Done():
			return
		case <-client:
			fmt.Fprint(w, "event: reload\ndata: {}\n\n")
			flusher.Flush()
		case <-keepAlive.C:
			fmt.Fprint(w, ": ping\n\n")
			flusher.Flush()
		}
	}
}

func newProxy(port string, hub *reloadHub) http.Handler {
	target := &url.URL{
		Scheme: "http",
		Host:   net.JoinHostPort("127.0.0.1", port),
	}

	proxy := httputil.NewSingleHostReverseProxy(target)
	proxy.ModifyResponse = injectReloadScript

	mux := http.NewServeMux()
	mux.HandleFunc(reloadPath, hub.serveHTTP)
	mux.Handle("/", proxy)
	return mux
}

func injectReloadScript(response *http.Response) error {
	contentType := strings.ToLower(response.Header.Get("Content-Type"))
	if !strings.Contains(contentType, "text/html") {
		return nil
	}
	// Event streams never end on their own and must be passed through
	// untouched. Encoded bodies (for example gzip) cannot be rewritten here.
	if strings.Contains(contentType, "text/event-stream") || response.Header.Get("Content-Encoding") != "" {
		return nil
	}
	if response.Body == nil || response.StatusCode == http.StatusNoContent || response.StatusCode == http.StatusNotModified {
		return nil
	}
	if response.ContentLength > maxInjectSize {
		return nil
	}

	body, err := io.ReadAll(io.LimitReader(response.Body, maxInjectSize+1))
	if err != nil {
		return err
	}
	if len(body) > maxInjectSize {
		// Put the bytes we already read back in front of the remaining body and
		// leave the response unchanged.
		response.Body = replayReadCloser{
			Reader: io.MultiReader(bytes.NewReader(body), response.Body),
			Closer: response.Body,
		}
		return nil
	}
	_ = response.Body.Close()

	var patched []byte
	if index := bytes.LastIndex(body, []byte("</body>")); index >= 0 {
		patched = make([]byte, 0, len(body)+len(reloadScript))
		patched = append(patched, body[:index]...)
		patched = append(patched, reloadScript...)
		patched = append(patched, body[index:]...)
	} else {
		patched = append(body, reloadScript...)
	}

	response.Body = io.NopCloser(bytes.NewReader(patched))
	response.ContentLength = int64(len(patched))
	response.Header.Set("Content-Length", strconv.Itoa(len(patched)))
	return nil
}

type replayReadCloser struct {
	io.Reader
	io.Closer
}
