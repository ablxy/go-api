package gateway

import (
	"io"
	"net/http"
	"strings"
)

const (
	asrPath = "/v1/audio/transcriptions"
	ttsPath = "/v1/audio/speech"
)

type ProxyHandler struct {
	upstreamBaseURL string
	apiKey          string
	client          *http.Client
}

func NewProxyHandler(upstreamBaseURL, apiKey string, client *http.Client) *ProxyHandler {
	if client == nil {
		client = http.DefaultClient
	}
	return &ProxyHandler{
		upstreamBaseURL: strings.TrimRight(upstreamBaseURL, "/"),
		apiKey:          apiKey,
		client:          client,
	}
}

func (h *ProxyHandler) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	if !isAllowedPath(r.URL.Path) {
		http.NotFound(w, r)
		return
	}
	if r.Method != http.MethodPost {
		w.WriteHeader(http.StatusMethodNotAllowed)
		return
	}

	upstreamReq, err := http.NewRequestWithContext(r.Context(), http.MethodPost, h.upstreamBaseURL+r.URL.Path, r.Body)
	if err != nil {
		http.Error(w, "failed to build upstream request", http.StatusInternalServerError)
		return
	}
	copyHeaders(upstreamReq.Header, r.Header)
	upstreamReq.Header.Set("Authorization", "Bearer "+h.apiKey)

	resp, err := h.client.Do(upstreamReq)
	if err != nil {
		http.Error(w, "upstream request failed", http.StatusBadGateway)
		return
	}
	defer resp.Body.Close()

	copyHeaders(w.Header(), resp.Header)
	w.WriteHeader(resp.StatusCode)
	_, _ = io.Copy(w, resp.Body)
}

func isAllowedPath(path string) bool {
	return path == asrPath || path == ttsPath
}

func copyHeaders(dst, src http.Header) {
	for k, values := range src {
		for _, v := range values {
			dst.Add(k, v)
		}
	}
}
