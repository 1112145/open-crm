package main

import (
	"io"
	"net/http"
	"sync"
)

// The metadata (identity, jobs, notifications and saved views) always comes
// from the current transaction. Share immutable record JSON only within one
// authorization scope, with a database stamp for cross-process invalidation.
type cacheKey struct{ workspace, user, team, role, stamp string }
type recordSet struct {
	rows string
	ids  map[string]bool
}

var recordCache = struct {
	sync.Mutex
	entries map[cacheKey]recordSet
}{entries: make(map[cacheKey]recordSet)}

func (a *app) records(stamp string) recordSet {
	k := cacheKey{a.w, a.person, a.team, a.role, stamp}
	recordCache.Lock()
	hit, ok := recordCache.entries[k]
	recordCache.Unlock()
	if ok && stamp != "" {
		return hit
	}
	rows := a.visible(" order by r.updated desc,r.id")
	ids := map[string]bool{}
	for _, r := range rows {
		if !r.b("archived") {
			ids[r.s("id")] = true
		}
	}
	cleanLinks(rows, ids)
	set := recordSet{encode(rows), ids}
	if stamp != "" && len(set.rows) < 8<<20 {
		recordCache.Lock()
		if len(recordCache.entries) >= 8 {
			clear(recordCache.entries)
		}
		recordCache.entries[k] = set
		recordCache.Unlock()
	}
	return set
}

type snapshot struct {
	meta M
	rows string
}

func (s snapshot) write(w http.ResponseWriter) {
	raw := encode(s.meta)
	w.Header().Set("Content-Type", "application/json")
	io.WriteString(w, raw[:len(raw)-1]+`,"rows":`)
	io.WriteString(w, s.rows)
	io.WriteString(w, "}")
}
