package proxy

import (
	"fmt"
	"net"
	"net/http"
	"net/http/httputil"
	"net/url"
	"strings"
	"time"

	"go.uber.org/zap"
)

type HTTPProxy struct {
	targetURL *url.URL
	proxy     *httputil.ReverseProxy
	log       *zap.Logger
}

func NewHTTPProxy(log *zap.Logger, targetURL string) (*HTTPProxy, error) {
	target, err := url.Parse(targetURL)
	if err != nil {
		return nil, fmt.Errorf("parse target URL: %w", err)
	}

	// Настраиваем транспорт с таймаутами
	transport := &http.Transport{
		DialContext: (&net.Dialer{
			Timeout:   10 * time.Second,
			KeepAlive: 30 * time.Second,
		}).DialContext,
		MaxIdleConns:          100,
		IdleConnTimeout:       90 * time.Second,
		TLSHandshakeTimeout:   10 * time.Second,
		ExpectContinueTimeout: 1 * time.Second,
		ResponseHeaderTimeout: 30 * time.Second,
	}

	proxy := httputil.NewSingleHostReverseProxy(target)
	proxy.Transport = transport

	// Кастомный Director для надёжной модификации пути
	originalDirector := proxy.Director
	proxy.Director = func(req *http.Request) {
		originalDirector(req)
		// Убираем /api из пути перед отправкой на backend
		req.URL.Path = strings.TrimPrefix(req.URL.Path, "/api")
		req.URL.RawPath = strings.TrimPrefix(req.URL.RawPath, "/api")
		req.Host = target.Host
	}

	// Обработчик ошибок проксирования
	proxy.ErrorHandler = func(w http.ResponseWriter, r *http.Request, err error) {
		log.Error(
			"Proxy error",
			zap.String("method", r.Method),
			zap.String("path", r.URL.Path),
			zap.Error(err),
		)
		w.WriteHeader(http.StatusBadGateway)
		w.Write([]byte(`{"error":"backend service unavailable"}`))
	}

	return &HTTPProxy{
		targetURL: target,
		proxy:     proxy,
		log:       log,
	}, nil
}

func (p *HTTPProxy) ProxyHandler() http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		start := time.Now()

		originalMethod := r.Method
		originalPath := r.URL.Path
		clientIP := r.RemoteAddr

		rw := &responseWriterWrapper{
			ResponseWriter: w,
			statusCode:     http.StatusOK,
		}

		p.log.Info(
			"Proxying request",
			zap.String("client", clientIP),
			zap.String("method", originalMethod),
			zap.String("original_path", originalPath),
		)

		p.proxy.ServeHTTP(rw, r)

		p.log.Info(
			"Proxy completed",
			zap.String("method", originalMethod),
			zap.String("path", originalPath),
			zap.Int("status", rw.statusCode),
			zap.Duration("duration", time.Since(start)),
		)
	})
}

// Wrapper для перехвата статуса ответа
type responseWriterWrapper struct {
	http.ResponseWriter
	statusCode int
	written    bool
}

func (rw *responseWriterWrapper) WriteHeader(code int) {
	if !rw.written {
		rw.statusCode = code
		rw.written = true
		rw.ResponseWriter.WriteHeader(code)
	}
}

func (rw *responseWriterWrapper) Write(b []byte) (int, error) {
	if !rw.written {
		rw.written = true
	}
	return rw.ResponseWriter.Write(b)
}
