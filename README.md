# 🔨 Sistema de Leilão Eletrônico Distribuído — Go + gRPC

<p align="center">
  <img src="https://img.shields.io/badge/Go-1.21%2B-00ADD8?style=for-the-badge&logo=go&logoColor=white" alt="Go" />
  <img src="https://img.shields.io/badge/gRPC-HTTP%2F2-244C5A?style=for-the-badge&logo=grpc&logoColor=white" alt="gRPC" />
  <img src="https://img.shields.io/badge/Protocol%20Buffers-proto3-4285F4?style=for-the-badge" alt="Protocol Buffers" />
  <img src="https://img.shields.io/badge/Concurrency-RWMutex%20%2B%20Mutex%20por%20Item-8A2BE2?style=for-the-badge" alt="Concurrency" />
  <img src="https://img.shields.io/badge/Tests-4%2F4%20Passed%20(-race)-success?style=for-the-badge" alt="Tests" />
  <img src="https://img.shields.io/badge/Stress%20Test-20%2F20%20Zero%20Races-brightgreen?style=for-the-badge" alt="Stress Test" />
  <img src="https://img.shields.io/badge/License-MIT-blue?style=for-the-badge" alt="License MIT" />
</p>

---

## 📌 Sobre o Projeto

O **Sistema de Leilão Eletrônico Distribuído** é uma aplicação cliente-servidor desenvolvida em **Go** com **gRPC** e **Protocol Buffers**, na qual múltiplos compradores disputam itens de forma remota e simultânea contra um servidor central que concentra e protege todo o estado da rodada.

Desenvolvido para a disciplina de **Sistemas Distribuídos** (Projeto B — Seção **5.9 Go com gRPC**), o projeto demonstra na prática como resolver os dois desafios centrais de sistemas distribuídos concorrentes baseados em RPC:

1. **Concorrência (*thread-safety*):** garantia estrita de que lances simultâneos — inclusive de valores idênticos — nunca sejam aceitos ao mesmo tempo nem corrompam o estado do item.
2. **Tratamento de exceções remotas:** propagação semântica de falhas de negócio pela rede via códigos padronizados de status gRPC.

> **Autor:** Gabriel Nunes  e Júlia Baptista
> **Instituição:** Instituto Federal Fluminense (IFF) — Campus Campos Centro  
> **Disciplina:** Sistemas Distribuídos (Profa. M. Sc. Maria Alciléia Alves Rocha)

---

## 🏛️ Arquitetura do Sistema

A arquitetura segue o modelo **Cliente-Servidor** com clientes *stateless* se comunicando via **gRPC sobre HTTP/2** com um servidor central em memória. Cada requisição recebida no servidor executa em sua própria *goroutine*, protegida por travamento em dois níveis e controlada por um temporizador centralizado de 5 minutos.

```mermaid
flowchart LR
    subgraph Clientes ["Clientes CLI (Stateless)"]
        C1["Cliente 1 (Ana)"]
        C2["Cliente 2 (Bruno)"]
        CN["Cliente N (Carla)"]
    end

    subgraph Rede ["Transporte gRPC"]
        PROTO["HTTP/2 + Protocol Buffers (leilao.proto)"]
    end

    subgraph Servidor ["Servidor de Leilão (Go — Estado em Memória)"]
        SRV["LeilaoServer (sync.RWMutex — catálogo e rodada)"]
        PEER["Extração de IP Real (peer.FromContext)"]
        TIMER["Temporizador Central (time.AfterFunc — 5 min)"]
        I1["Item #1 (sync.Mutex individual)"]
        I2["Item #2 (sync.Mutex individual)"]
    end

    C1 --> PROTO
    C2 --> PROTO
    CN --> PROTO
    PROTO --> SRV
    SRV --> PEER
    SRV --> TIMER
    SRV --> I1
    SRV --> I2
```

---

## 📜 Contrato RPC (`proto/leilao.proto`)

O contrato de serviço define quatro operações remotas unárias compiladas pelo `protoc` para gerar as mensagens e os clientes/servidores tipados em [`pb/`](pb/):

| Método RPC | Requisição | Resposta | Comportamento |
| :--- | :--- | :--- | :--- |
| **`CadastrarItem`** | `nome`, `descricao`, `preco_minimo` | `item_id` | Cadastra novo item com ID sequencial; o 1º cadastro inicia o cronômetro de 5 minutos. |
| **`ListarItens`** | *(vazia)* | `itens`, `leilao_encerrado`, `segundos_restantes` | Retorna todos os itens com maior lance atual, líder, tempo restante ou arrematante. |
| **`RegistrarLance`** | `cliente_nome`, `item_id`, `valor` | `lance_atual`, `mensagem` | Valida e atualiza o maior lance atomicamente; o IP real é obtido pelo servidor. |
| **`ObterResultado`** | *(vazia)* | `itens` | Disponível após o encerramento; devolve o arrematante (nome, IP e valor) de cada item. |

---

## 🎯 Solução dos Desafios Técnicos

### 1. Concorrência e *Thread-Safety* (Dois Níveis de Trava)
* **Localização:** [`internal/servidor/servidor.go`](internal/servidor/servidor.go)
* **Estratégia:** Um `sync.RWMutex` no servidor protege o catálogo de itens e o estado global da rodada (permitindo múltiplas leituras paralelas em `ListarItens`), enquanto cada produto possui seu próprio `sync.Mutex`.
* **Por que por item e não uma trava global?** A verificação e atualização do maior lance ocorrem de forma indivisível dentro da trava do item — resolvendo o problema clássico de *check-then-act* — sem bloquear disputas que acontecem simultaneamente em outros produtos.
* **Prevenção de *deadlock* e encerramento atômico:** O código respeita sempre a ordem única de aquisição `servidor -> item`. Ao expirar o prazo (5 minutos por padrão, configurável via `-duracao`), `Encerrar()` é idempotente e fecha o servidor e todos os itens sob a mesma hierarquia de travas, eliminando janelas de corrida. Valores `NaN`, infinitos ou não positivos são rejeitados na entrada.

### 2. Exceções Remotas em Go via Códigos de Status gRPC
Como a linguagem Go não utiliza `try/catch` e propaga erros como valores explícitos, cada regra violada é devolvida com um código padronizado do gRPC e interpretada no cliente por `status.FromError`:

| Situação | Código gRPC | Significado |
| :--- | :--- | :--- |
| Nome ausente, valor ≤ 0, `NaN`/`±Inf` ou abaixo do mínimo | **`InvalidArgument`** | Dados inválidos na requisição do cliente |
| ID de item desconhecido | **`NotFound`** | Item inexistente no catálogo |
| Lance menor ou igual ao lance atual | **`Aborted`** | Conflito de disputa; outro lance igual ou maior já foi aceito |
| Cadastro ou lance após o fim (ou resultado antes do fim) | **`FailedPrecondition`** | Operação incompatível com o estado atual do leilão |

### 3. Autenticidade do Endereço IP
O cliente **não envia** seu IP na mensagem `RegistrarLanceRequest`. O servidor extrai o endereço diretamente da conexão TCP ativa por meio de `peer.FromContext(ctx)`, impedindo que um comprador forje a própria origem.

---

## 🧪 Engenharia de Qualidade e Evidências Reais

A suíte automatizada em [`internal/servidor/servidor_test.go`](internal/servidor/servidor_test.go) valida concorrência, exceções e rede real com o detector de corridas do Go (`-race`):

| Teste | Cenário Validado | Resultado |
| :--- | :--- | :--- |
| **`TestLancesIdenticosConcorrentes`** | 200 *goroutines* simultâneas enviam R$ 500,00 para o mesmo item | **1 aceito** e **199 recusados (`Aborted`)** |
| **`TestMaiorLanceVence`** | 301 lances paralelos (R$ 100,00 a R$ 400,00) em ordem arbitrária | Converge sempre para **R$ 400,00** |
| **`TestExcecoes`** | Valida `InvalidArgument`, `Aborted`, `NotFound`, `FailedPrecondition` e resultado final | **100% PASS** |
| **`TestIntegracaoGRPCReal`** | Sobe `grpc.Server` real em `127.0.0.1:0` com cliente gRPC (HTTP/2 + Protobuf + `NaN`/`±Inf` + IP real) | **100% PASS** (`127.0.0.1` capturado) |

Além da execução padrão (`4/4 PASS` em `1.046s`), o teste de estresse com 20 rodadas consecutivas (`go test -race -count=20 ./...`) concluiu com **zero *data races*** em `1.436s`, e `go vet ./...` retornou **zero avisos**.

### Figura 1 — Suíte automatizada com detector de corridas (`go test -race`)
![Execução dos testes automatizados com detector de corridas](docs/evidencias/print_1_testes_race.png)

### Figura 2 — Log do servidor gRPC durante rodada com múltiplos clientes
![Log do servidor gRPC durante a rodada de leilão](docs/evidencias/print_2_servidor_leilao.png)

### Figura 3 — Interação nos clientes, exceções remotas e declaração dos arrematantes
![Saída dos clientes com exceções remotas e arrematantes](docs/evidencias/print_3_clientes_excecoes.png)

---

## 🚀 Como Executar

### Pré-requisitos
* **Go >= 1.21** ([go.dev/dl](https://go.dev/dl/))
* *(Opcional — apenas se quiser modificar `proto/leilao.proto`)*: `protoc`, `protoc-gen-go` e `protoc-gen-go-grpc` (os arquivos gerados em `pb/` já acompanham o repositório).

### 1. Clonar o Repositório
```bash
git clone https://github.com/Gabriel-lns/leilao-eletronico-go-grpc.git
cd leilao-eletronico-go-grpc
```

### 2. Executar Testes e Demonstração (Atalhos de 1 Comando)
```bash
# 1. Suíte completa de testes com detector de corridas (-race)
./testar.sh

# 2. Teste de estresse (20 execuções seguidas com -race)
./testar-estresse.sh

# 3. Demonstração automática completa (~10 segundos, com 3 clientes via TCP)
./demo.sh
```

### 3. Demonstração Manual Interativa (Terminais Separados)
```bash
# Terminal 1 — Servidor (padrão 30s para demo; use 5m para 5 minutos)
./servidor.sh 30s

# Terminal 2 — Cliente 1
./cliente.sh Ana

# Terminal 3 — Cliente 2
./cliente.sh Bruno
```
> Use a opção **3** do cliente para cadastrar o primeiro item e iniciar o cronômetro da rodada.

### 4. Comandos via `Makefile`
```bash
make build         # Gera pb/ (se protoc disponível) e compila bin/servidor e bin/cliente
make test          # Executa go test -race -v ./...
make test-stress   # Executa go test -race -count=20 ./...
make demo          # Executa a demonstração automática ponta a ponta
```

---

## 📂 Estrutura de Diretórios

```text
leilao-eletronico-go-grpc/
├── cmd/
│   ├── client/main.go                   # Cliente interativo de console (menu + tratamento de status gRPC)
│   └── server/main.go                   # Inicialização do servidor gRPC TCP (:50051, flag -duracao)
├── docs/
│   ├── evidencias/
│   │   ├── print_1_testes_race.png      # Print real: go test -race -v e -count=20
│   │   ├── print_2_servidor_leilao.png  # Print real: log do servidor durante a rodada
│   │   └── print_3_clientes_excecoes.png# Print real: clientes, exceções remotas e arrematantes
│   ├── relatorio_secao_5.9.md           # Relatório acadêmico da seção 5.9 (formato ABNT)
│   └── roteiro_apresentacao.md          # Roteiro de apresentação oral (5–7 min) com Q&A
├── internal/
│   └── servidor/
│       ├── servidor.go                  # Lógica do leilão, travas (RWMutex/Mutex), timer e exceções
│       └── servidor_test.go             # 4 testes automatizados (concorrência, exceções e TCP real)
├── pb/
│   ├── leilao.pb.go                     # Mensagens Protocol Buffers geradas pelo protoc
│   └── leilao_grpc.pb.go                # Interfaces cliente/servidor gRPC geradas pelo protoc
├── proto/
│   └── leilao.proto                     # Contrato do serviço RPC (proto3)
├── testar.sh                            # Atalho: 4 testes com -race
├── testar-estresse.sh                   # Atalho: 20 rodadas de estresse com -race
├── demo.sh                              # Atalho: demonstração automática completa via TCP
├── servidor.sh                          # Atalho: inicia servidor (compila se necessário)
├── cliente.sh                           # Atalho: inicia cliente CLI (compila se necessário)
├── Makefile                             # Automação de build, proto, testes e demo
├── go.mod / go.sum                      # Módulo Go e checksums das dependências
├── .gitignore                           # Exclusão de binários e arquivos temporários
├── LICENSE                              # Licença MIT
└── README.md                            # Documentação principal do projeto
```

---

## 📄 Documentação Complementar

* [Relatório Técnico — Seção 5.9 (ABNT)](docs/relatorio_secao_5.9.md)
* [Roteiro de Apresentação Oral e Perguntas Frequentes](docs/roteiro_apresentacao.md)

---

## 🔭 Limitações Conhecidas e Evoluções Futuras

* **Estado volátil em memória:** reiniciar o servidor limpa a rodada → *evolução:* persistência transacional em banco de dados (PostgreSQL/SQLite).
* **Ponto flutuante (`double`) para moeda:** simplificação didática → *evolução:* representar valores em inteiros de centavos (`int64`).
* **Comunicação sem TLS e sem autenticação:** canal inseguro adequado apenas a ambiente acadêmico → *evolução:* TLS mútuo (mTLS) e autenticação via *interceptors* gRPC.
* **Consulta sob demanda (*polling*):** clientes chamam `ListarItens` manualmente → *evolução:* *server streaming* do gRPC para notificar novos lances em tempo real.

---

## 📚 Referências

* BIRRELL, Andrew D.; NELSON, Bruce Jay. Implementing Remote Procedure Calls. **ACM Transactions on Computer Systems**, v. 2, n. 1, p. 39-59, fev. 1984.
* COULOURIS, George; DOLLIMORE, Jean; KINDBERG, Tim; BLAIR, Gordon. **Sistemas distribuídos**: conceitos e projeto. 5. ed. Porto Alegre: Bookman, 2013.
* DONOVAN, Alan A. A.; KERNIGHAN, Brian W. **The Go Programming Language**. New York: Addison-Wesley, 2015.
* GRPC. **Core concepts, architecture and lifecycle**. Cloud Native Computing Foundation, 2026. Disponível em: https://grpc.io/docs/what-is-grpc/core-concepts/.
* GRPC. **Status codes and their use in gRPC**. Cloud Native Computing Foundation, 2026. Disponível em: https://grpc.io/docs/guides/status-codes/.
* PROTOCOL BUFFERS. **Language Guide (proto3)**. Google, 2026. Disponível em: https://protobuf.dev/programming-guides/proto3/.
* TANENBAUM, Andrew S.; VAN STEEN, Maarten. **Sistemas distribuídos**: princípios e paradigmas. 2. ed. São Paulo: Pearson Prentice Hall, 2007.
* THE GO PROGRAMMING LANGUAGE. **Data Race Detector**. Google, 2026. Disponível em: https://go.dev/doc/articles/race_detector.

---

## 📝 Licença

Este projeto está licenciado sob a licença **MIT** — consulte o arquivo [LICENSE](LICENSE) para mais detalhes.
