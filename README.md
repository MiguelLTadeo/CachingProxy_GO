Projeto do roadmap.sh: https://roadmap.sh/projects/caching-server

# CachingProxy_GO

Servidor proxy com cache, escrito em Go. Ele recebe as requisições HTTP, encaminha para um servidor de origem e guarda as respostas em memória. Quando a mesma URL é pedida de novo, a resposta sai direto do cache, sem chamar a origem.

## Instalação

Requer Go 1.27 ou mais recente.

```bash
git clone https://github.com/MiguelLTadeo/CachingProxy_GO.git
cd CachingProxy_GO
go build -o caching-proxy .
```

## Uso

### Iniciar o proxy

```bash
./caching-proxy --port <porta> --origin <url>
```

| Flag | Atalho | Padrão | Descrição |
|------|--------|--------|-----------|
| `--port` | `-p` | `3000` | Porta em que o proxy escuta |
| `--origin` | `-o` | — | URL do servidor de origem (obrigatória) |
| `--clear-cache` | — | `false` | Limpa o cache do proxy em execução e sai |

Exemplo:

```bash
./caching-proxy --port 3000 --origin http://dummyjson.com
```

Uma requisição para `http://localhost:3000/products` é encaminhada para `http://dummyjson.com/products`.

### Ver se a resposta veio do cache

Toda resposta traz o cabeçalho `X-Cache`:

- `X-Cache: MISS`: a resposta veio do servidor de origem. Se for de sucesso (status 2xx), foi guardada no cache.
- `X-Cache: HIT`: a resposta veio do cache.
- `X-Cache: BYPASS`: a requisição não é `GET` (por exemplo `POST` ou `DELETE`) e foi direto para a origem, sem passar pelo cache.

```bash
curl -i http://localhost:3000/products   # X-Cache: MISS
curl -i http://localhost:3000/products   # X-Cache: HIT
```

### Limpar o cache

Com o proxy rodando, em outro terminal:

```bash
./caching-proxy --clear-cache --port 3000
```

Isso envia um `DELETE` para `http://localhost:3000/__cache`, que esvazia o cache do proxy. Se nenhum proxy estiver rodando nessa porta, o comando mostra o erro e sai com código 1. Também dá para chamar a rota direto:

```bash
curl -X DELETE http://localhost:3000/__cache
```

## Como funciona

1. **Linha de comando** (`cmd/root.go`): usa [Cobra](https://github.com/spf13/cobra) para ler as flags. Sem `--clear-cache`, valida a porta e a origem, cria um cache de até 100 entradas e sobe o servidor. Com `--clear-cache`, só chama a rota de limpeza do proxy que já está rodando.

2. **Servidor** (`cmd/internal/server.go`): registra duas rotas.
   - `DELETE /__cache`: limpa o cache.
   - `/`: recebe as outras requisições. Usa o caminho e a query da URL (por exemplo `/products?limit=10`) como chave do cache.
     - Só requisições `GET` usam o cache. Os outros métodos são repassados para a origem e a resposta volta sem ser guardada.
     - **HIT**: se a chave já está no cache, devolve o status, os cabeçalhos e o corpo guardados.
     - **MISS**: senão, repassa a requisição para `origem + caminho`, com o método, o corpo e os cabeçalhos do cliente (como `Authorization`). Só respostas de sucesso (2xx) são guardadas; erros da origem chegam ao cliente mas não ficam no cache. Se a origem não responder, devolve `502 Bad Gateway`.

3. **Cache** (`cmd/internal/cache.go`): um mapa em memória protegido por mutex, que guarda URL, cabeçalhos, corpo, status e o horário do último uso de cada resposta. Quando chega ao limite de entradas, remove a menos usada recentemente (LRU) antes de inserir uma nova. O corpo da resposta é lido antes de travar o cache, então uma origem lenta não segura as outras requisições.

O cache fica só na memória: some quando o proxy é encerrado.

## Estrutura

```
.
├── main.go                 # ponto de entrada
└── cmd/
    ├── root.go             # comando e flags (Cobra)
    └── internal/
        ├── server.go       # servidor HTTP e rotas
        └── cache.go        # cache em memória com LRU
```
