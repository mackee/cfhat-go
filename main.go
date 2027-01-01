package main

import (
	"database/sql"
	"embed"
	"encoding/json"
	"fmt"
	"io"
	"log"
	"net/http"

	"github.com/mackee/go-sqlla/v3"
	"github.com/syumai/workers-go"
	"github.com/syumai/workers-go/cloudflare/d1"
)

//go:embed static
var static embed.FS

func main() {
	mux := http.NewServeMux()

	mux.HandleFunc("/message", wrapHandler(http.MethodPost, func(w http.ResponseWriter, req *http.Request) error {
		ctx := req.Context()
		db, err := connectDB()
		if err != nil {
			return fmt.Errorf("error connectDB: %w", err)
		}

		message := req.FormValue("message")
		if _, err := NewChatMessageSQL().Insert().
			ValueMessage(message).
			ExecContextWithoutSelect(ctx, db); err != nil {
			return fmt.Errorf("error Insert chat_message: %w", err)
		}

		http.Redirect(w, req, "/", http.StatusFound)
		return nil
	}))
	mux.HandleFunc("/messages", wrapHandler(http.MethodGet, func(w http.ResponseWriter, req *http.Request) error {
		ctx := req.Context()
		db, err := connectDB()
		if err != nil {
			return fmt.Errorf("error connectDB: %w", err)
		}
		messages, err := NewChatMessageSQL().Select().
			OrderByCreatedAt(sqlla.Desc).Limit(10).AllContext(ctx, db)
		if err != nil {
			return fmt.Errorf("error Select chat_message: %w", err)
		}
		type Message struct {
			Message   string `json:"message"`
			CreatedAt string `json:"created_at"`
		}

		ms := make([]Message, len(messages))
		for i, m := range messages {
			ms[i] = Message{
				Message:   m.Message,
				CreatedAt: m.CreatedAtStr(),
			}
		}

		d := struct {
			Messages []Message `json:"messages"`
		}{
			Messages: ms,
		}

		if err := json.NewEncoder(w).Encode(d); err != nil {
			return fmt.Errorf("error json.NewEncoder.Encode: %w", err)
		}
		return nil
	}))
	mux.HandleFunc("/", wrapHandler(http.MethodGet, func(w http.ResponseWriter, req *http.Request) error {
		h, err := static.Open("static/index.html")
		if err != nil {
			return fmt.Errorf("error static.Open: %w", err)
		}
		w.Header().Add("Content-Type", "text/html")
		if _, err := io.Copy(w, h); err != nil {
			return fmt.Errorf("error io.Copy: %w", err)
		}
		return nil
	}))

	workers.Serve(mux)
}

func wrapHandler(
	method string,
	fn func(w http.ResponseWriter, req *http.Request) error,
) func(w http.ResponseWriter, req *http.Request) {
	return func(w http.ResponseWriter, req *http.Request) {
		if req.Method != method {
			http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
			return
		}
		if err := fn(w, req); err != nil {
			log.Printf("error %s", err)
			http.Error(w, "Internal Server Error", http.StatusInternalServerError)
		}
	}
}

func connectDB() (*sql.DB, error) {
	conn, err := d1.OpenConnector("ChatDB")
	if err != nil {
		return nil, fmt.Errorf("error d1.OpenConnector: %w", err)
	}
	db := sql.OpenDB(conn)
	return db, nil
}
