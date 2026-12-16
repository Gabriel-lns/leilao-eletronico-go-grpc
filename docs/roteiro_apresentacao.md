# Roteiro de Apresentação — Sistemas Distribuídos
## 5.9 Go com gRPC — Sistema de Leilão Eletrônico

---

## 1. Mapa Rápido de Tempo (7 a 10 minutos com código | 5 min sem código)

- **Abertura (30 s):** O desafio do leilão distribuído e a escolha por Go + gRPC.
- **Bloco 1 — Arquitetura e Contrato (1 min 30 s):** Cliente-servidor, `leilao.proto`, HTTP/2, Protocol Buffers e `protoc`.
- **Bloco 2 — Concorrência e Exceções Remotas (2 min):** Travas em dois níveis, prazo central, IP pelo servidor e erros gRPC.
- **Bloco 3 — Explicação do Código no VS Code (2 a 3 min):** Passagem rápida arquivo por arquivo (`proto`, `pb`, `servidor.go`, `cmd/server`, `cmd/client` e `servidor_test.go`).
- **Bloco 4 — Resultados Reais, Demo e Fechamento (1 min 30 s):** Figuras 1, 2 e 3, demo ao vivo, limitações e melhorias.

---

## 2. Roteiro de Fala Bloco a Bloco

### Abertura (30 segundos)

**Fala sugerida:**
> "Pessoal, na seção 5.9 fizemos um **leilão eletrônico distribuído** em **Go com gRPC**, no **Ubuntu 22.04** com **Go 1.27.5**. Em um leilão real, vários compradores disputam o mesmo item juntos: não pode haver empate aceito nem lance fora do prazo. Escolhemos Go pelas *goroutines* e gRPC pelas chamadas remotas rápidas, com contrato claro e erros padronizados."

**Analogia:** É como uma sala de leilão com várias placas levantadas juntas — sem um leiloeiro organizado, dois compradores achariam que venceram o mesmo lote.

**Apoio visual (Slide 1):**
- Título: *5.9 Go com gRPC — Leilão Eletrônico*.
- Ambiente: `Ubuntu 22.04` + `Go 1.27.5` + `gRPC`.

---

### Bloco 1 — Arquitetura Cliente-Servidor e Contrato gRPC (1 min 30 s)

**Fala sugerida:**
> "Usamos o modelo **cliente-servidor**: o servidor guarda o estado do leilão e os clientes se conectam pela rede. Tudo parte do contrato `leilao.proto`, que define quatro operações: cadastrar item, listar itens, registrar lance e consultar o resultado final.
>
> O compilador `protoc` gera automaticamente o código de comunicação em Go para cliente e servidor. Assim, o cliente chama uma operação remota quase como uma função local, enquanto o gRPC envia os dados de forma compacta sobre **HTTP/2** com **Protocol Buffers**."

**Analogia:** O `leilao.proto` é a planta baixa da obra: cliente e servidor seguem exatamente o mesmo contrato sem adivinhar formatos.

**Apoio visual (Slide 2):**
- Fluxo: `leilao.proto` → `protoc` → `Código Go` → `Cliente ↔ HTTP/2 + Protobuf ↔ Servidor`.
- 4 operações: cadastrar, listar, registrar lance e resultado final.

---

### Bloco 2 — Concorrência e Exceções Remotas (2 minutos)

**Fala sugerida:**
> "O primeiro desafio é a **concorrência**. Cada pedido chega em sua própria *goroutine*, então centenas de lances podem disputar o mesmo item ao mesmo tempo. Usamos **dois níveis de trava**: uma trava geral para a lista de itens e uma trava individual por produto. Assim, validar e atualizar o maior lance ocorre com segurança sem bloquear disputas em outros itens.
>
> O servidor também rejeita valores inválidos e controla o prazo da rodada (5 minutos padrão, ajustável para testes) no próprio relógio central, encerrando todos os produtos juntos ao fim do tempo.
>
> O segundo desafio são as **exceções remotas**. Como Go não usa `try/catch`, o servidor devolve códigos padronizados do gRPC com mensagens claras: `InvalidArgument` (valor inválido ou abaixo do mínimo), `NotFound` (item inexistente), `Aborted` (lance menor ou igual ao atual) e `FailedPrecondition` (leilão encerrado). Além disso, o servidor captura o IP real do comprador diretamente pela conexão de rede, evitando fraudes."

**Analogia:** A trava por item funciona como guichês separados — enquanto o guichê do Notebook resolve uma disputa, o do Monitor segue atendendo.

**Apoio visual (Slide 3):**
- Concorrência: *Trava geral (lista)* + *Trava por produto* + *Relógio central (5 min)*.
- Erros gRPC: `InvalidArgument`, `NotFound`, `Aborted`, `FailedPrecondition` + IP real pelo servidor.

---

### Bloco 3 — Resultados Reais, Demo e Fechamento (1 min 30 s)

**Fala sugerida:**
> "Validamos tudo com quatro testes sob `go test -race`: 200 lances idênticos simultâneos (1 aceito e 199 `Aborted`), 301 lances paralelos convergindo em R$ 400,00, validação dos erros e integração gRPC real em `127.0.0.1`. Em 20 rodadas seguidas (`-count=20`), tudo passou em 1,436 s sem conflitos de acesso.
>
> No teste real com `Ana`, `Bruno` e `Carla`, validamos cadastros, lances crescentes e as recusas `Aborted`, `InvalidArgument` e `FailedPrecondition` após o encerramento, com `Ana (127.0.0.1)` arrematando o Notebook por R$ 1.300,00.
>
> As limitações são dados só em memória, ponto flutuante para moeda, ausência de TLS e consulta manual. Em produção, usaríamos banco de dados, valores em centavos, TLS e atualização em tempo real pelo servidor. Vamos à demo ao vivo!"

**Analogia:** Rodar `go test -race -count=20` é um teste de estresse em uma ponte passando centenas de carros juntos para provar que nada cede.

**Apoio visual (Slide 4):**
- **Figura 1:** Print real dos testes `go test -race` (4/4 aprovados e 20 rodadas em 1,436 s).
- **Figura 2:** Print real do log do servidor durante a rodada com `Ana`, `Bruno` e `Carla`.
- **Figura 3:** Print real dos clientes com erros remotos e declaração dos arrematantes.

---

## 3. Explicação Completa do Código (Arquivo por Arquivo)

Use esta seção ao abrir o projeto no VS Code para explicar cada arquivo com segurança e naturalidade.

### 3.1 `proto/leilao.proto` — O contrato do serviço
- **O que tem no arquivo:** Define `syntax = "proto3"`, o pacote `leilao` e o serviço `Leilao` com os 4 métodos remotos (`CadastrarItem`, `ListarItens`, `RegistrarLance` e `ObterResultado`). Também define a mensagem `Item` com 8 campos (`id`, `nome`, `descricao`, `preco_minimo`, `lance_atual`, `lider`, `lider_ip` e `encerrado`) e os pares de requisição/resposta de cada operação.
- **Detalhe importante:** Em `RegistrarLanceRequest` só existem `cliente_nome`, `item_id` e `valor` — **não existe campo de IP**, pois o servidor extrai o IP real direto da conexão de rede.
- **Como explicar apontando na tela:** *"Tudo começa aqui no `leilao.proto`. Ele funciona como o contrato oficial entre cliente e servidor: define as quatro operações do leilão e o formato dos dados. Reparem que o cliente não envia o próprio IP no lance — o servidor descobre o IP direto pela conexão para evitar fraude."*

### 3.2 `pb/leilao.pb.go` e `pb/leilao_grpc.pb.go` — Código gerado automaticamente
- **O que tem nos arquivos:** Código Go gerado pelo compilador `protoc` a partir do `leilao.proto`. O primeiro arquivo traz as estruturas das mensagens (como `Item` e `RegistrarLanceRequest`); o segundo traz as interfaces de servidor (`LeilaoServer`) e cliente (`LeilaoClient`) que cuidam de empacotar e enviar tudo via HTTP/2.
- **Regra prática:** Esses arquivos **nunca são editados à mão** — se o contrato mudar, roda-se o `protoc` (ou `make proto`) novamente.
- **Como explicar apontando na tela:** *"A pasta `pb/` é gerada automaticamente pelo `protoc`. A gente não escreve esse código na mão: ele cria toda a ponte de rede para o cliente chamar `RegistrarLance` como se fosse uma função comum."*

### 3.3 `internal/servidor/servidor.go` — O coração do sistema
Este é o arquivo mais importante da apresentação. Ele concentra o estado do leilão, as travas de concorrência, o temporizador e os erros remotos:

- **Estrutura `item` e função `snapshot()`:** Cada produto guarda seus dados (`id`, `nome`, `descricao`, `precoMinimo`, `lanceAtual`, `lider`, `liderIP`, `encerrado`) e **sua própria trava individual** (`mu`). A função `snapshot()` trava o item, faz uma cópia consistente dos dados e destrava, garantindo leituras seguras na listagem.
- **Estrutura `Servidor` e função `Novo(duracao)`:** Guarda a lista de itens, um mapa `porID` (para achar qualquer item instantaneamente pelo ID), o próximo ID sequencial, a duração da rodada e as bandeiras `iniciado`, `fim` e `encerrado`. Tudo isso é protegido por uma trava geral de leitura/escrita (`mu`) que permite várias leituras ao mesmo tempo, mas escrita exclusiva.
- **Função `ipDoCliente(ctx)`:** Lê o endereço remoto da conexão TCP ativa no contexto da chamada gRPC e separa apenas o IP (removendo a porta).
- **Método `CadastrarItem`:** Valida se o nome foi informado e se o preço mínimo é um número válido maior que zero (recusa negativo, zero, `NaN` e infinito com `InvalidArgument`). Depois trava o servidor: se o leilão já acabou, retorna `FailedPrecondition`; se for o **primeiro item cadastrado**, marca o horário final e agenda o encerramento automático após 5 minutos (ou o tempo passado em `-duracao`). Por fim, cria o item e devolve o ID.
- **Método `ListarItens`:** Faz uma leitura compartilhada (sem travar outros leitores) para copiar a lista de itens e calcular quantos segundos faltam para encerrar; depois libera a trava do servidor e chama `snapshot()` de cada item.
- **Método `RegistrarLance`:** Valida nome e valor (também bloqueando `NaN` e infinito). Busca o item no mapa sob leitura compartilhada (se não existir, retorna `NotFound`) e **libera a trava geral do servidor**. Em seguida, obtém o IP real da conexão e **trava apenas o item disputado**: dentro dessa seção protegida, confere se o item encerrou (`FailedPrecondition`), se o valor está abaixo do mínimo (`InvalidArgument`) e se é menor ou igual ao lance atual (`Aborted`). Passando em tudo, atualiza `lanceAtual`, `lider` e `liderIP` de uma só vez.
- **Método `Encerrar()`:** É seguro contra chamadas repetidas (idempotente). Mantém a trava do servidor enquanto percorre e trava cada item na mesma ordem fixa (`servidor → item`), evitando travamento cruzado, marca todos como encerrados e imprime no log o vencedor (ou "encerrado SEM lances").
- **Método `ObterResultado`:** Verifica se a rodada já terminou; se ainda estiver aberta, devolve `FailedPrecondition`; se já encerrou, devolve a lista com o arrematante de cada item.
- **Como explicar apontando na tela:** *"Aqui no `servidor.go` está toda a lógica. O ponto principal é o `RegistrarLance`: a gente libera a trava geral do servidor e trava apenas o item disputado. Assim, conferir se o lance é maior e gravar o novo líder acontecem juntos sem deixar dois lances iguais passarem — e sem bloquear quem está disputando outro produto."*

### 3.4 `cmd/server/main.go` — Inicialização do servidor
- **O que tem no arquivo:** Lê duas opções de linha de comando: `-addr` (endereço/porta, padrão `:50051`) e `-duracao` (tempo da rodada, padrão `5m`). Abre a porta TCP, cria o servidor gRPC, registra o nosso serviço de leilão (`servidor.Novo(*dur)`) e fica escutando conexões.
- **Como explicar apontando na tela:** *"O `cmd/server/main.go` é bem enxuto: ele lê a porta e a duração da rodada — que podemos reduzir para `30s` na demonstração —, abre a porta TCP `50051` e coloca o servidor gRPC no ar."*

### 3.5 `cmd/client/main.go` — Cliente interativo de console
- **O que tem no arquivo:** Lê `-addr` (padrão `localhost:50051`) e `-nome` (ou pergunta o nome no terminal). Abre a conexão gRPC com o servidor e define um limite de **5 segundos por operação** para o programa não ficar travado caso o servidor esteja fora do ar. Exibe um menu em loop com 4 ações (`1` Listar itens, `2` Dar lance, `3` Cadastrar item, `4` Resultado final e `0` Sair).
- **Tratamento de erros na tela:** A função `mostrarErro` lê o código e a mensagem devolvidos pelo gRPC e mostra de forma amigável (ex.: `✗ Erro remoto [Aborted]: ...`). Se o erro for `FailedPrecondition` durante um lance, o cliente já chama `listar` automaticamente para exibir os vencedores.
- **Como explicar apontando na tela:** *"O cliente é um menu simples de terminal. Cada chamada tem limite de 5 segundos para não congelar se o servidor cair, e quando o servidor rejeita um lance, o cliente lê o código gRPC e mostra o motivo exato na tela."*

### 3.6 `internal/servidor/servidor_test.go` — Os 4 testes automatizados
- **`TestLancesIdenticosConcorrentes`:** Cria 200 *goroutines* paradas esperando um sinal em um canal (`<-start`). Quando o canal é fechado (`close(start)`), todas disparam juntas um lance de R$ 500 no mesmo item. O teste exige exatamente **1 aceito** e **199 recusados com `Aborted`**.
- **`TestMaiorLanceVence`:** Dispara 301 *goroutines* em paralelo enviando lances de R$ 100 a R$ 400 em ordem imprevisível. No final, exige que o lance vencedor seja exatamente **R$ 400**.
- **`TestExcecoes`:** Testa todos os erros obrigatórios (`InvalidArgument` abaixo do mínimo, `Aborted` em lance igual, `NotFound` em item inexistente, `FailedPrecondition` após `Encerrar()`) e valida o arrematante em `ObterResultado`.
- **`TestIntegracaoGRPCReal`:** Sobe um servidor gRPC real em `127.0.0.1` e conecta um cliente real pela rede, validando comunicação HTTP/2 + Protocol Buffers, rejeição de valores `NaN`/infinito, códigos de erro remotos e captura real do IP `127.0.0.1`.
- **Como explicar apontando na tela:** *"Nos testes, o destaque é o `TestLancesIdenticosConcorrentes`: a gente segura 200 rotinas em um canal e solta todas no mesmo instante dando R$ 500 — só uma pode vencer. E o `TestIntegracaoGRPCReal` sobe um servidor de verdade na porta local para provar que a rede e a captura do IP `127.0.0.1` funcionam de ponta a ponta."*

### 3.7 Scripts de apoio (`testar.sh`, `testar-estresse.sh`, `demo.sh`, `servidor.sh`, `cliente.sh` e `Makefile`)
- **Para que servem:** Apenas automatizam a compilação, os testes com `-race` e a execução da demonstração em um único comando, detectando o Go local automaticamente sem exigir configuração manual no terminal durante a apresentação.

---

## 4. "Cola" de Bolso + Comandos da Demo ao Vivo

### 10 Pontos-Chave
1. **Ambiente:** Ubuntu 22.04, Go 1.27.5 e gRPC sobre HTTP/2 + Protocol Buffers.
2. **Contrato:** `leilao.proto` define 4 operações (cadastrar, listar, dar lance e resultado).
3. **Código gerado:** `protoc` gera a comunicação entre cliente e servidor em Go (`pb/`).
4. **Concorrência:** Cada pedido roda em uma *goroutine*, com trava geral + trava por item.
5. **Prazo central:** Relógio de 5 minutos fica no servidor e encerra todos os itens juntos.
6. **Erros gRPC:** `InvalidArgument`, `NotFound`, `Aborted` e `FailedPrecondition`.
7. **IP seguro:** Capturado diretamente da conexão pelo servidor, sem confiar no cliente.
8. **Testes (Figura 1):** `go test -race` passou 4/4 testes e 20 rodadas em 1,436 s.
9. **Cenário real (Figuras 2 e 3):** `Ana (127.0.0.1)` venceu o Notebook por R$ 1.300,00.
10. **Melhorias:** Banco de dados, valores em centavos, TLS e atualização em tempo real.

### Comandos Prontos para a Demo em Sala
```bash
cd leilao-eletronico-go-grpc

# 1. Testes automatizados (4 testes com -race)
./testar.sh

# 2. Teste de estresse (20 rodadas seguidas)
./testar-estresse.sh

# 3. Demo automática completa (~10 segundos)
./demo.sh

# 4. Demo manual ao vivo (em terminais separados)
./servidor.sh 30s
./cliente.sh Ana
./cliente.sh Bruno
```

---

## 5. Cinco Perguntas Prováveis da Professora

**1. Qual a diferença prática entre gRPC, RMI e REST?**
O RMI é voltado a Java; o REST costuma usar texto JSON sobre HTTP/1.1 sem contrato rígido nativo; já o gRPC funciona entre várias linguagens, trafega dados compactos sobre HTTP/2 e gera o código de comunicação a partir do `leilao.proto`.

**2. Por que usar uma trava por item em vez de uma trava única no servidor?**
Uma trava única bloquearia o servidor inteiro a cada lance. A trava por produto protege a disputa de um item sem travar lances simultâneos em outros produtos.

**3. Como Go trata erros remotos sem `try/catch`?**
Em Go, as funções devolvem o erro diretamente no retorno. No gRPC, o servidor envia um código padronizado (`Aborted`, `InvalidArgument`, etc.) com mensagem clara para o cliente exibir.

**4. Por que o servidor captura o IP em vez de o cliente enviar?**
Porque o cliente poderia falsificar o valor. Ler o IP diretamente da conexão de rede no servidor garante autenticidade do endereço do arrematante.

**5. Quais as limitações do protótipo e o que mudaria em produção?**
Dados só em memória, ponto flutuante para moeda, ausência de TLS e consulta manual. Em produção, usaríamos banco de dados, inteiros em centavos, TLS e envio automático de novos lances pelo servidor.
