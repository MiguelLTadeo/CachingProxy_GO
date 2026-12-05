package internal

import (
	"fmt"
	"net/http"
	"strconv"
)

func InitServer(port int, origin string, c *Cache) error {

	handler := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		resp, ok := c.Get(r.URL.RequestURI())
		if !ok {
			//MISS
			destino := origin + r.URL.RequestURI()
			req, err := http.NewRequest(r.Method, destino, r.Body)
			if err != nil {
				panic(err)
			}
			originResp, err := http.DefaultClient.Do(req)
			if err != nil {
				http.Error(w, "origem indisponível", http.StatusBadGateway)
				return
			}
			defer originResp.Body.Close()

			response := c.Set(r.URL.RequestURI(), originResp)

			if response == nil {
				http.Error(w, "erro ao ler resposta", http.StatusBadGateway)
				return
			}

			ResponseJSON(w, *response, "MISS")
		} else {
			//HIT
			ResponseJSON(w, resp, "HIT")
		}
	})

	mux := http.NewServeMux()

	mux.HandleFunc("DELETE /__cache", func(w http.ResponseWriter, r *http.Request) {
		c.ClearCache()
		fmt.Fprintln(w, "cache limpo")
	})

	mux.Handle("/", handler)

	return http.ListenAndServe(":"+strconv.Itoa(port), mux) // abre a porta
}

func ResponseJSON(w http.ResponseWriter, resp Response, xcache string) {
	for nome, valores := range resp.Header {
		for _, v := range valores {
			w.Header().Add(nome, v)
		}
	}
	w.Header().Set("X-Cache", xcache)
	w.WriteHeader(resp.StatusCode)
	w.Write(resp.Body)
}

func StopServer(port int) error {
	url := "http://localhost:" + strconv.Itoa(port) + "/__cache"

	req, err := http.NewRequest(http.MethodDelete, url, nil)
	if err != nil {
		return err
	}
	originResp, err := http.DefaultClient.Do(req)
	if err != nil {
		return err
	}
	defer originResp.Body.Close()
	return nil
}
