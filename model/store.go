package model

import (
	"sync"
	"sync/atomic"
)

type Store struct {
	Mu      sync.RWMutex
	Urls    map[string]URLRecord
	Counter atomic.Int64
}

type URLRecord struct {
	URL      string
	Accesses int64
}

func NewStore() *Store {
	return &Store{Urls: make(map[string]URLRecord)}
}

func (s *Store) Set(code, longURL string) {
	s.Mu.Lock()
	defer s.Mu.Unlock()
	s.Urls[code] = URLRecord{URL: longURL, Accesses: 0}
}

func (s *Store) Get(code string) (string, bool) {
	s.Mu.Lock()
	defer s.Mu.Unlock()
	rec, ok := s.Urls[code]
	if ok {
		rec.Accesses++
		s.Urls[code] = rec
		return rec.URL, true
	}
	return "", false
}

func (s *Store) Delete(code string) bool {
	s.Mu.Lock()
	defer s.Mu.Unlock()
	_, ok := s.Urls[code]
	if ok {
		delete(s.Urls, code)
	}
	return ok
}

type ListItem struct {
	Code     string `json:"code"`
	URL      string `json:"url"`
	Accesses int64  `json:"accesses"`
}

func (s *Store) List() []ListItem {
	s.Mu.RLock()
	defer s.Mu.RUnlock()
	out := make([]ListItem, 0, len(s.Urls))
	for code, rec := range s.Urls {
		out = append(out, ListItem{
			Code:     code,
			URL:      rec.URL,
			Accesses: rec.Accesses,
		})
	}
	return out
}

type Request struct {
	URLs []string `json:"urls"`
}

type URLResponse struct {
	ShortURL string `json:"short_url,omitempty"`
	Error    string `json:"error,omitempty"`
}

type Response struct {
	Results []URLResponse `json:"results,omitempty"`
	LongURL string        `json:"long_url,omitempty"`
	Error   string        `json:"error,omitempty"`
}
