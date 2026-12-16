# Roteiro de Apresentação — Sistemas Distribuídos
## 5.9 Go com gRPC — Sistema de Leilão Eletrônico

---

## 1. Mapa Rápido de Tempo (7 a 10 minutos com código | 5 min sem código)

- **Abertura (30 s):** O desafio do leilão distribuído e a escolha por Go + gRPC.
- **Bloco 1 — Arquitetura e Contrato (1 min 30 s):** Cliente-servidor, `leilao.proto`, HTTP/2, Protocol Buffers e `protoc`.
- **Bloco 2 — Concorrência e Exceções Remotas (2 min):** Travas em dois níveis, prazo central, IP pelo servidor e erros gRPC.
- **Bloco 3 — Explicação Completa do Código (2 a 3 min):** Passagem pelos 9 prints do código (`proto`, `servidor.go`, `cmd/server`, `cmd/client` e `servidor_test.go`).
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

## 3. Explicação Completa do Código (Com Prints Linha a Linha)

Esta seção explica **100% do código-fonte do projeto** com prints reais numerados, permitindo acompanhar a explicação tanto pelo documento quanto no VS Code.

---

### 3.1 `proto/leilao.proto` — Contrato do Serviço RPC (linhas 1–55)

![Código de proto/leilao.proto (linhas 1 a 55)](evidencias/code_1_leilao_proto.png)

**Explicação linha a linha:**
- **Linhas 1–5 (`syntax`, `package`, `option go_package`):** Define o uso da versão `proto3` do Protocol Buffers, o pacote lógico `leilao` e o destino `leilao/pb` onde o compilador `protoc` salvará os arquivos Go gerados automaticamente.
- **Linhas 8–17 (`service Leilao`):** Declara os 4 métodos remotos que o servidor oferece e que qualquer cliente pode invocar pela rede: `CadastrarItem`, `ListarItens`, `RegistrarLance` e `ObterResultado`. Cada método recebe uma mensagem de entrada (`Request`) e devolve uma mensagem de resposta (`Response`).
- **Linhas 19–28 (`message Item`):** Estrutura de cada produto no leilão, com 8 campos numerados (os números `1..8` são usados na codificação binária compacta do Protobuf): `id`, `nome`, `descricao`, `preco_minimo`, `lance_atual` (começa em 0), `lider`, `lider_ip` e `encerrado`.
- **Linhas 30–35 (`CadastrarItemRequest` / `Response`):** O cliente envia nome, descrição e preço mínimo; o servidor devolve o `item_id` gerado.
- **Linhas 37–42 (`ListarItensRequest` / `Response`):** A requisição é vazia; o servidor devolve a lista de itens (`repeated Item`), se o leilão encerrou (`leilao_encerrado`) e quantos segundos faltam (`segundos_restantes`).
- **Linhas 44–52 (`RegistrarLanceRequest` / `Response`):** O cliente envia apenas `cliente_nome`, `item_id` e `valor`. **Repare que não existe campo de IP aqui:** o IP do comprador é capturado diretamente pelo servidor a partir da conexão TCP, evitando falsificação. Como resposta, o servidor confirma o novo `lance_atual` e uma `mensagem`.
- **Linhas 54–55 (`ObterResultadoRequest` / `Response`):** Consulta final após o encerramento, devolvendo todos os itens com os respectivos arrematantes.

**Fala resumida para a apresentação:**
> "Tudo começa no `leilao.proto`. Ele define as quatro operações do leilão e o formato exato de cada mensagem. Um detalhe importante nas linhas 44 a 48: o cliente não envia o próprio IP no lance — o servidor descobre o IP direto da conexão para impedir fraudes."

**Sobre a pasta `pb/` (`pb/leilao.pb.go` e `pb/leilao_grpc.pb.go`):**
Esses dois arquivos são gerados automaticamente pelo compilador `protoc` a partir do `leilao.proto` e **nunca são editados à mão**. O `leilao.pb.go` cria as estruturas Go das mensagens e o `leilao_grpc.pb.go` cria toda a ponte de rede cliente/servidor sobre HTTP/2.

---

### 3.2 `internal/servidor/servidor.go` — Parte 1: Estruturas, Construtor e IP Real (linhas 1–86)

![Código de internal/servidor/servidor.go — Parte 1 (linhas 1 a 86)](evidencias/code_2_servidor_estruturas.png)

**Explicação linha a linha:**
- **Linhas 1–18 (pacote e `import`):** Declara o pacote `servidor` e importa bibliotecas padrão do Go (`context`, `fmt`, `log`, `math`, `net`, `sync`, `time`), os pacotes do gRPC para códigos de erro e extração de IP (`codes`, `peer`, `status`) e o pacote gerado `leilao/pb`.
- **Linhas 22–32 (`type item struct`):** Representa um produto em memória. O campo mais importante é a **linha 23 (`mu sync.Mutex`)**: cada produto tem **sua própria trava individual**, permitindo que disputas em produtos diferentes aconteçam em paralelo sem se bloquearem.
- **Linhas 35–48 (`func (it *item) snapshot()`):** Faz uma cópia segura dos dados do item para devolver na listagem. Usa `it.mu.Lock()` na linha 36 e `defer it.mu.Unlock()` na linha 37 — o `defer` garante que a trava será liberada automaticamente quando a função terminar, evitando esquecimentos.
- **Linhas 51–62 (`type Servidor struct`):** Representa o servidor central do leilão. Incorpora `pb.UnimplementedLeilaoServer` (exigido pelo gRPC para compatibilidade futura) e guarda: uma **trava geral de leitura/escrita (`mu sync.RWMutex`)** na linha 54, o slice `itens` (mantém a ordem de cadastro), o mapa `porID` (busca instantânea pelo ID), o contador `proximoID`, a duração da rodada (`duracao`), o instante final (`fim`) e as bandeiras `iniciado` e `encerrado`.
- **Linhas 66–72 (`func Novo(duracao)`):** Construtor do servidor. Inicializa o mapa `porID`, começa os IDs em `1` e guarda a duração configurada (5 minutos por padrão).
- **Linhas 75–86 (`func ipDoCliente(ctx)`):** Extrai o IP real do comprador diretamente do contexto da conexão gRPC usando `peer.FromContext(ctx)`. Depois usa `net.SplitHostPort` para separar apenas o endereço IP (descartando a porta temporária da conexão). Se o método for chamado direto em teste unitário sem rede, devolve `"desconhecido"`.

**Fala resumida para a apresentação:**
> "Aqui na primeira parte do `servidor.go`, destacam-se dois pontos: cada produto tem sua própria trava (`sync.Mutex`) para não bloquear outros itens, e o servidor usa uma trava geral de leitura/escrita (`sync.RWMutex`) para o catálogo. Além disso, `ipDoCliente` lê o IP real direto da conexão TCP."

---

### 3.3 `internal/servidor/servidor.go` — Parte 2: Cadastro de Itens e Listagem (linhas 87–145)

![Código de internal/servidor/servidor.go — Parte 2 (linhas 87 a 145)](evidencias/code_3_servidor_cadastro_listagem.png)

**Explicação linha a linha:**
- **Linhas 88–94 (validações de `CadastrarItem`):** Antes mesmo de travar o servidor, valida os dados enviados pelo cliente: recusa nome vazio (linha 89) e recusa preço mínimo inválido — `NaN` (não-número), infinito positivo/negativo ou valor menor/igual a zero (linha 92) — retornando o erro gRPC `codes.InvalidArgument`.
- **Linhas 96–101 (trava exclusiva e checagem de encerramento):** Adquire a trava de escrita `s.mu.Lock()` (com `defer s.mu.Unlock()`). Se o leilão já tiver encerrado (`s.encerrado`), rejeita o cadastro com `codes.FailedPrecondition`.
- **Linhas 102–107 (disparo do cronômetro de 5 minutos):** No cadastro do **primeiro item** (`!s.iniciado`), marca `s.iniciado = true`, calcula o horário de término (`time.Now().Add(s.duracao)`) e agenda `time.AfterFunc(s.duracao, s.Encerrar)`. Quando o prazo expirar, o Go chamará `s.Encerrar()` automaticamente em segundo plano.
- **Linhas 109–121 (gravação do novo item):** Cria o `item` com o `proximoID`, incrementa o contador, adiciona tanto no slice `s.itens` quanto no mapa `s.porID`, registra no log do servidor e devolve o ID gerado.
- **Linhas 124–145 (`ListarItens`):** Usa `s.mu.RLock()` (leitura compartilhada — vários clientes podem listar ao mesmo tempo sem esperar uns pelos outros). Faz uma cópia rasa da lista de ponteiros (`append([]*item(nil), s.itens...)`), calcula quantos segundos restam até `s.fim` e **libera `s.mu.RUnlock()` imediatamente** na linha 136. Só então percorre a cópia chamando `it.snapshot()` em cada item, minimizando o tempo de bloqueio no servidor.

**Fala resumida para a apresentação:**
> "No `CadastrarItem`, validamos a entrada e, quando o primeiro produto entra, disparamos o cronômetro central de 5 minutos no próprio servidor. Já o `ListarItens` usa leitura compartilhada (`RLock`) para vários clientes consultarem juntos sem travar o servidor."

---

### 3.4 `internal/servidor/servidor.go` — Parte 3: Lances Concorrentes, Encerramento e Resultado (linhas 146–222)

![Código de internal/servidor/servidor.go — Parte 3 (linhas 146 a 222)](evidencias/code_4_servidor_lances_encerrar.png)

**Explicação linha a linha:**
- **Linhas 147–153 (validações iniciais de `RegistrarLance`):** Verifica se o nome do cliente foi enviado e se o valor é um número finito e positivo (`!NaN`, `!Inf`, `> 0`); caso contrário, devolve `InvalidArgument`.
- **Linhas 155–160 (busca rápida do item):** Usa `s.mu.RLock()` apenas para buscar `it, ok := s.porID[req.GetItemId()]` e libera `s.mu.RUnlock()` logo em seguida. Se o ID não existir, devolve `codes.NotFound`.
- **Linhas 162–166 (IP e trava individual do item):** Obtém o IP real (`ipDoCliente(ctx)`) e trava **somente aquele item** (`it.mu.Lock()` com `defer it.mu.Unlock()`). Como a trava geral do servidor já foi liberada, outros produtos continuam livres.
- **Linhas 168–178 (regras de negócio dentro da seção crítica):** Ainda com o item travado, testa em ordem:
  1. Item encerrado (`it.encerrado`) → devolve `codes.FailedPrecondition`;
  2. Valor abaixo do preço mínimo (`< it.precoMinimo`) → devolve `codes.InvalidArgument`;
  3. Valor menor ou igual ao lance atual (`<= it.lanceAtual`) → devolve `codes.Aborted` (outro comprador venceu a disputa antes).
- **Linhas 180–188 (atualização atômica):** Como a conferência e a gravação (`it.lanceAtual`, `it.lider`, `it.liderIP`) ocorrem dentro do mesmo `it.mu.Lock()`, **dois lances simultâneos do mesmo valor nunca passam juntos**: o primeiro atualiza e o segundo, ao entrar na trava, já vê o valor atualizado e recebe `Aborted`.
- **Linhas 192–213 (`Encerrar()`):** Adquire `s.mu.Lock()` com `defer s.mu.Unlock()`. Se já estiver encerrado (`if s.encerrado`), retorna na hora (operação idempotente). Marca `s.encerrado = true` e, **mantendo `s.mu` travado**, percorre cada item adquirindo `it.mu.Lock()`, marca `it.encerrado = true` e imprime no log o vencedor (ou "encerrado SEM lances"). Seguir sempre a ordem `servidor → item` impede *deadlocks* e garante que nenhum item fique aberto após o encerramento global.
- **Linhas 216–222 (`ObterResultado`):** Reaproveita `ListarItens`; se `LeilaoEncerrado` ainda for falso, retorna `FailedPrecondition`; caso contrário, devolve a lista final com todos os arrematantes.

**Fala resumida para a apresentação:**
> "Essa é a parte mais crítica do projeto: em `RegistrarLance`, travamos apenas o item disputado para que a validação e a gravação do novo líder sejam indivisíveis. E no `Encerrar()`, mantemos a trava do servidor enquanto fechamos cada item na mesma ordem fixa, evitando travamento cruzado e garantindo consistência total."

---

### 3.5 `cmd/server/main.go` — Inicialização do Servidor (linhas 1–30)

![Código de cmd/server/main.go (linhas 1 a 30)](evidencias/code_5_server_main.png)

**Explicação linha a linha:**
- **Linhas 15–18 (flags de configuração):** Lê os parâmetros de linha de comando `-addr` (padrão `:50051`) e `-duracao` (padrão `5m`, permitindo testar rapidamente com `-duracao 30s`).
- **Linhas 20–23 (`net.Listen`):** Abre o socket TCP na porta escolhida e encerra com erro fatal se a porta já estiver ocupada.
- **Linhas 24–29 (`grpc.NewServer` e `Serve`):** Instancia o servidor gRPC, registra nossa implementação (`pb.RegisterLeilaoServer(g, servidor.Novo(*dur))`), imprime no console que o servidor está pronto e inicia o loop de atendimento (`g.Serve(lis)`), onde o gRPC cria automaticamente uma *goroutine* para cada chamada recebida.

**Fala resumida para a apresentação:**
> "O `cmd/server/main.go` tem apenas 30 linhas: lê a porta e o tempo da rodada, abre o TCP em `:50051`, registra o nosso objeto remoto `Leilao` no servidor gRPC e começa a atender os compradores."

---

### 3.6 `cmd/client/main.go` — Parte 1: Utilitários e Listagem (linhas 1–73)

![Código de cmd/client/main.go — Parte 1 (linhas 1 a 73)](evidencias/code_6_client_helpers_listar.png)

**Explicação linha a linha:**
- **Linhas 22–32 (`ler` e `lerNumero`):** Criam um leitor de teclado (`bufio.NewReader(os.Stdin)`) e convertem valores digitados pelo usuário, aceitando vírgula ou ponto decimal (`strings.ReplaceAll(..., ",", ".")`).
- **Linhas 34–36 (`ctx()`):** Cria um contexto com **tempo limite de 5 segundos** (`context.WithTimeout`) usado em toda chamada RPC. Se o servidor cair ou a rede travar, o cliente cancela a operação em vez de ficar congelado.
- **Linhas 38–41 (`mostrarErro`):** Extrai o código padronizado e a mensagem do erro gRPC usando `status.FromError(err)` e imprime no formato `✗ Erro remoto [Codigo]: mensagem`.
- **Linhas 43–73 (`listar`):** Chama `c.ListarItens` com timeout de 5 segundos. Se o leilão já encerrou, imprime o cabeçalho de **ARREMATANTES**; se ainda estiver ativo, mostra o tempo restante formatado em `MM:SS`. Depois percorre os itens exibindo quatro estados possíveis: encerrado sem lances, arrematado (mostrando nome, IP e valor final), aberto sem lances ou aberto com o líder atual.

**Fala resumida para a apresentação:**
> "No cliente, a função `ctx()` coloca um limite de 5 segundos em toda chamada para o terminal nunca travar se o servidor cair, e `mostrarErro` decodifica o código gRPC devolvido pela rede para exibir uma mensagem clara ao usuário."

---

### 3.7 `cmd/client/main.go` — Parte 2: Ações do Comprador e Menu Principal (linhas 74–158)

![Código de cmd/client/main.go — Parte 2 (linhas 74 a 158)](evidencias/code_7_client_acoes_main.png)

**Explicação linha a linha:**
- **Linhas 75–100 (`lance`):** Primeiro chama `listar(c)` para o usuário ver os IDs e valores atualizados; se o leilão já encerrou ou não houver itens, retorna. Lê o ID e o valor do lance e envia `c.RegistrarLance`. Se o servidor retornar erro, chama `mostrarErro(err)` — e se o código for `codes.FailedPrecondition` (leilão encerrou), chama `listar(c)` automaticamente na linha 95 para já mostrar quem ganhou cada item.
- **Linhas 102–118 (`cadastrar`):** Lê nome, descrição e preço mínimo e envia `c.CadastrarItem`, exibindo o ID gerado pelo servidor.
- **Linhas 120–134 (`main` — conexão):** Lê as flags `-addr` (`localhost:50051`) e `-nome`, abre o canal gRPC sem TLS (ambiente acadêmico, `insecure.NewCredentials()`), garante o fechamento com `defer conn.Close()` e instancia o cliente tipado `pb.NewLeilaoClient(conn)`.
- **Linhas 136–157 (menu interativo):** Loop infinito exibindo as opções `1` (Listar), `2` (Dar lance), `3` (Cadastrar item), `4` (Resultado final via `ObterResultado`) e `0` (Sair).

**Fala resumida para a apresentação:**
> "Aqui temos as ações do menu: dar lance, cadastrar item e consultar o resultado final. Um detalhe legal na linha 94: se o cliente tentar dar um lance depois que o tempo acabou e receber `FailedPrecondition`, o próprio cliente já puxa e mostra a lista final dos arrematantes."

---

### 3.8 `internal/servidor/servidor_test.go` — Parte 1: Testes de Concorrência e Exceções (linhas 1–102)

![Código de internal/servidor/servidor_test.go — Parte 1 (linhas 1 a 102)](evidencias/code_8_testes_unitarios.png)

**Explicação linha a linha:**
- **Linhas 21–29 (`novoComItem`):** Função auxiliar que cria um servidor com 1 minuto de duração e já cadastra um item `"Notebook"` (mínimo R$ 100) para reaproveitar nos testes.
- **Linhas 32–57 (`TestLancesIdenticosConcorrentes`):** Teste principal do Desafio 1. Cria um canal fechado `start := make(chan struct{})` e lança **200 *goroutines*** que ficam paradas na linha 42 (`<-start`). Quando a linha 52 executa `close(start)`, todas as 200 são liberadas **no mesmo instante** enviando R$ 500 no mesmo item. Usamos contadores atômicos (`atomic.AddInt32`) e `sync.WaitGroup` para esperar todas terminarem; o teste só passa se houver exatamente **1 lance aceito** e **199 recusados com `codes.Aborted`**.
- **Linhas 60–75 (`TestMaiorLanceVence`):** Lança **301 *goroutines*** em paralelo enviando valores de R$ 100 até R$ 400 em ordem imprevisível. Ao final, exige que `LanceAtual` seja exatamente **R$ 400**, provando que um lance menor atrasado nunca sobrescreve um lance maior.
- **Linhas 77–102 (`TestExcecoes`):** Valida em sequência os 4 códigos de erro gRPC: R$ 50 abaixo do mínimo (`InvalidArgument`), R$ 150 válido, R$ 150 repetido (`Aborted`), item #99 inexistente (`NotFound`), chama `s.Encerrar()`, testa R$ 999 após o fim (`FailedPrecondition`) e confirma em `ObterResultado` que o líder vencedor foi `"a"`.

**Fala resumida para a apresentação:**
> "No `TestLancesIdenticosConcorrentes`, seguramos 200 rotinas em um canal e soltamos todas no mesmo microssegundo dando R$ 500 — só 1 pode vencer e as outras 199 precisam receber `Aborted`. Já o `TestMaiorLanceVence` dispara 301 valores em paralelo e prova que o maior (R$ 400) sempre prevalece."

---

### 3.9 `internal/servidor/servidor_test.go` — Parte 2: Teste de Integração gRPC Real via TCP (linhas 103–232)

![Código de internal/servidor/servidor_test.go — Parte 2 (linhas 103 a 232)](evidencias/code_9_teste_integracao.png)

**Explicação linha a linha:**
- **Linhas 104–127 (servidor e cliente reais na rede):** Diferente dos testes anteriores que chamam o servidor em memória, este teste abre uma porta TCP real em `127.0.0.1:0` (o `:0` pede ao sistema uma porta livre automática), sobe um `grpc.NewServer()` real em uma *goroutine* e conecta um `pb.NewLeilaoClient` de verdade pela rede com timeout de 5 segundos.
- **Linhas 129–159 (validações de cadastro, listagem e resultado precoce):** Envia `NaN`, `+Inf` e `-Inf` no cadastro exigindo `InvalidArgument`; cadastra `"Notebook"` (R$ 1000); verifica a listagem inicial e confirma que `ObterResultado` antes do fim devolve `FailedPrecondition`.
- **Linhas 161–204 (fluxo completo de lances e exceções pela rede):** Testa `NaN`/`±Inf` no lance (`InvalidArgument`), valor abaixo do mínimo R$ 500 (`InvalidArgument`), item inexistente #999 (`NotFound`), lance válido de Ana (R$ 1200), lance igual de Bruno (`Aborted`) e lance superior de Bruno (R$ 1500).
- **Linhas 206–214 (prova do IP real):** Lista os itens após os lances e verifica que `it.Lider == "Bruno"`, `it.LanceAtual == 1500` e **`it.LiderIp == "127.0.0.1"`** — provando que `peer.FromContext` capturou o IP real da conexão TCP.
- **Linhas 216–232 (encerramento e resultado final pela rede):** Chama `srv.Encerrar()`, confirma que o lance tardio de Carla (R$ 2000) devolve `FailedPrecondition`, e valida que `ObterResultado` retorna Bruno (`127.0.0.1`) como arrematante final.

**Fala resumida para a apresentação:**
> "Por fim, o `TestIntegracaoGRPCReal` sobe um servidor TCP de verdade em `127.0.0.1` e testa todo o fluxo pela rede com HTTP/2 e Protocol Buffers, validando inclusive a rejeição de `NaN`/infinito e a captura real do IP `127.0.0.1`."

---

### 3.10 Scripts de Apoio (`testar.sh`, `testar-estresse.sh`, `demo.sh`, `servidor.sh`, `cliente.sh` e `Makefile`)
Esses scripts não contêm lógica de negócio do leilão — servem apenas para facilitar a execução em um único comando durante a apresentação, localizando automaticamente o Go e compilando os binários se necessário.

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
