# Roteiro de Apresentação — Sistemas Distribuídos
## 5.9 Go com gRPC — Sistema de Leilão Eletrônico

---

## 1. Mapa Rápido de Tempo (5 a 7 minutos)

- **Abertura (30 s):** O desafio do leilão distribuído e a escolha por Go + gRPC.
- **Bloco 1 — Arquitetura e Contrato (1 min 30 s):** Cliente-servidor, `leilao.proto`, HTTP/2, Protocol Buffers e `protoc`.
- **Bloco 2 — Concorrência e Exceções Remotas (2 min):** Travas em dois níveis, prazo central, IP pelo servidor e erros gRPC.
- **Bloco 3 — Resultados Reais, Demo e Fechamento (1 min 30 s):** Figuras 1, 2 e 3, demo ao vivo, limitações e melhorias.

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

## 3. "Cola" de Bolso + Comandos da Demo ao Vivo

### 10 Pontos-Chave
1. **Ambiente:** Ubuntu 22.04, Go 1.27.5 e gRPC sobre HTTP/2 + Protocol Buffers.
2. **Contrato:** `leilao.proto` define 4 operações (cadastrar, listar, dar lance e resultado).
3. **Código gerado:** `protoc` gera a comunicação entre cliente e servidor em Go.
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

## 4. Cinco Perguntas Prováveis da Professora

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
