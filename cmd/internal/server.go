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
			fmt.Println("MISS")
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
			fmt.Println("HIT")
			ResponseJSON(w, resp, "HIT")
		}
	})

	return http.ListenAndServe(":"+strconv.Itoa(port), handler) // abre a porta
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
