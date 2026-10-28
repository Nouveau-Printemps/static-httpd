package main

import (
	"errors"
	"log"
	"mime"
	"net/http"
	"os"
	"strings"
	"sync"
	"time"
)

type cachedContent struct {
	content []byte
	typ     string
	last    time.Time
}

type FileServer struct {
	root         *os.Root
	log          *log.Logger
	mu           sync.RWMutex
	max          uint
	notFoundFile string
	cache        map[string]*cachedContent
}

func (fs *FileServer) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	p := strings.TrimPrefix(r.URL.Path, "/")
	if p == "" {
		p = "index.html"
	}
	fs.mu.RLock()
	c, ok := fs.cache[p]
	fs.mu.RUnlock()
	if ok {
		w.Header().Set("Content-Type", c.typ)
		w.Write(c.content)
		c.last = time.Now()
		return
	}
	b, err := fs.root.ReadFile(p)
	if errors.Is(err, os.ErrNotExist) {
		w.WriteHeader(http.StatusNotFound)
		if fs.notFoundFile != "" {
			p = fs.notFoundFile
			b, err = fs.root.ReadFile(fs.notFoundFile)
		} else {
			return
		}
	}
	if err != nil {
		w.WriteHeader(http.StatusInternalServerError)
		fs.log.Println("path", p, "error", err.Error())
		return
	}
	i := strings.LastIndex(p, ".")
	var contentType string
	if i != -1 {
		contentType = mime.TypeByExtension(p[i:])
	} else {
		contentType = http.DetectContentType(b)
	}
	w.Header().Set("Content-Type", contentType)
	w.Write(b)
	go func() {
		fs.mu.Lock()
		defer fs.mu.Unlock()
		fs.cache[p] = &cachedContent{
			content: b,
			typ:     contentType,
			last:    time.Now(),
		}
	}()
}
