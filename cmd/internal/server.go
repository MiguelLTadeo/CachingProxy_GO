package internal

import (
	"fmt"
	"io"
	"net/http"
	"strconv"
)

func InitServer(port int, origin string, c *Cache) error {

	handler := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		key := r.URL.RequestURI()

		// só GET passa pelo cache; os outros métodos vão direto para a origem
		if r.Method != http.MethodGet {
			originResp, err := forward(r, origin)
			if err != nil {
				http.Error(w, "origem indisponível", http.StatusBadGateway)
				return
			}
			defer originResp.Body.Close()

			copyHeaders(w.Header(), originResp.Header)
			w.Header().Set("X-Cache", "BYPASS")
			w.WriteHeader(originResp.StatusCode)
			io.Copy(w, originResp.Body)
			return
		}

		if resp, ok := c.Get(key); ok {
			ResponseJSON(w, resp, "HIT")
			return
		}

		originResp, err := forward(r, origin)
		if err != nil {
			http.Error(w, "origem indisponível", http.StatusBadGateway)
			return
		}
		defer originResp.Body.Close()

		// só guarda respostas de sucesso; erros da origem não ficam presos no cache
		if originResp.StatusCode < 200 || originResp.StatusCode > 299 {
			copyHeaders(w.Header(), originResp.Header)
			w.Header().Set("X-Cache", "MISS")
			w.WriteHeader(originResp.StatusCode)
			io.Copy(w, originResp.Body)
			return
		}

		response := c.Set(key, originResp)
		if response == nil {
			http.Error(w, "erro ao ler resposta", http.StatusBadGateway)
			return
		}

		ResponseJSON(w, *response, "MISS")
	})

	mux := http.NewServeMux()

	mux.HandleFunc("DELETE /__cache", func(w http.ResponseWriter, r *http.Request) {
		c.ClearCache()
		fmt.Fprintln(w, "cache limpo")
	})

	mux.Handle("/", handler)

	return http.ListenAndServe(":"+strconv.Itoa(port), mux) // abre a porta
}

// forward repassa a requisição do cliente para a origem, com método, corpo e cabeçalhos.
func forward(r *http.Request, origin string) (*http.Response, error) {
	req, err := http.NewRequestWithContext(r.Context(), r.Method, origin+r.URL.RequestURI(), r.Body)
	if err != nil {
		return nil, err
	}
	copyHeaders(req.Header, r.Header)
	return http.DefaultClient.Do(req)
}

func copyHeaders(dst, src http.Header) {
	for nome, valores := range src {
		for _, v := range valores {
			dst.Add(nome, v)
		}
	}
}

func ResponseJSON(w http.ResponseWriter, resp Response, xcache string) {
	copyHeaders(w.Header(), resp.Header)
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

	if originResp.StatusCode != http.StatusOK {
		return fmt.Errorf("proxy respondeu %s ao limpar o cache", originResp.Status)
	}
	return nil
}
