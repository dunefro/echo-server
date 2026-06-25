package main

import (
	"fmt"
	"log"
	"net/http"
	"strings"
)

const (
	minTotalHeaderSize = 128*1024 + 1 // 131073 bytes (>128 KB total)
	maxHeaderChunkSize = 64 * 1024     // keep each header line under curl's 100 KB limit
)

func echo(w http.ResponseWriter, r *http.Request) {
	log.Println(r.URL.Path)

	// Split across multiple headers so each line stays under client limits (~100 KB).
	remaining := minTotalHeaderSize
	for remaining > 0 {
		chunkSize := maxHeaderChunkSize
		if chunkSize > remaining {
			chunkSize = remaining
		}
		w.Header().Add("X-Large-Header", strings.Repeat("x", chunkSize))
		remaining -= chunkSize
	}

	echoText := strings.Replace(strings.Replace(r.URL.Path, "/", "", 1), "/", " ", -1)
	fmt.Fprint(w, echoText)
}
