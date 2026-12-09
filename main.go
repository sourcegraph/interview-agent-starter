package main

import (
	"encoding/json"
	"flag"
	"fmt"
	"log"
	"net/http"
	"path/filepath"
)

type answerRequest struct {
	Question string `json:"question"`
}

func main() {
	root := flag.String("root", "./sample-repo", "Repository the agent can research")
	port := flag.Int("port", 48081, "Port to listen on")
	flag.Parse()

	absRoot, err := filepath.Abs(*root)
	if err != nil {
		log.Fatalf("resolve root: %v", err)
	}

	agent := newAgent(scriptedModel{}, newTools(absRoot))
	mux := http.NewServeMux()
	mux.HandleFunc("POST /answer", func(w http.ResponseWriter, r *http.Request) {
		var req answerRequest
		decoder := json.NewDecoder(http.MaxBytesReader(w, r.Body, 1<<20))
		if err := decoder.Decode(&req); err != nil || req.Question == "" {
			http.Error(w, `{"error":"a JSON question is required"}`, http.StatusBadRequest)
			return
		}

		result, err := agent.run(r.Context(), req.Question)
		if err != nil {
			http.Error(w, fmt.Sprintf(`{"error":%q}`, err.Error()), http.StatusInternalServerError)
			return
		}

		w.Header().Set("Content-Type", "application/json")
		if err := json.NewEncoder(w).Encode(result); err != nil {
			log.Printf("write response: %v", err)
		}
	})

	addr := fmt.Sprintf(":%d", *port)
	log.Printf("Listening on %s (root: %s)", addr, absRoot)
	log.Fatal(http.ListenAndServe(addr, mux))
}
