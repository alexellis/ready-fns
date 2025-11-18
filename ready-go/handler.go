package function

import (
	"fmt"
	"io"
	"log"
	"net/http"
	"sync/atomic"
	"time"
)

var (
	isReady atomic.Value
)

func init() {
	isReady.Store(false)

	go func() {

		log.Printf("Loading dataset for 5 secs")
		time.Sleep(time.Second * 5)

		isReady.Store(true)
		log.Printf("Function is now ready to receive requests")
	}()
}

func Handle(w http.ResponseWriter, r *http.Request) {
	var input []byte

	if r.Body != nil {
		defer r.Body.Close()
	}

	if r.URL.Path == "/ready" {
		if !isReady.Load().(bool) {
			w.WriteHeader(http.StatusInternalServerError)
			w.Write([]byte("Not Ready"))
			return
		}

		w.WriteHeader(http.StatusOK)
		w.Write([]byte("Ready"))
		return
	}

	if r.Body != nil {
		body, _ := io.ReadAll(r.Body)

		input = body
	}

	w.WriteHeader(http.StatusOK)
	w.Write([]byte(fmt.Sprintf("Body: %s", string(input))))
}
