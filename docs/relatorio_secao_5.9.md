## 5.9 Go com gRPC

### 5.9.1 Métodos e recursos

Esta seção tem como objetivo apresentar o desenvolvimento, na linguagem de programação Go (Donovan; Kernighan, 2015), de um sistema de leilão eletrônico centralizado no qual vários compradores (clientes) disputam, de forma remota e simultânea, itens cadastrados em um servidor. Para isso, o trabalho foi estruturado seguindo a arquitetura Cliente-Servidor, na qual há um servidor responsável por manter todo o estado em memória e N clientes *stateless* que consultam o servidor a cada operação. Foram utilizados mecanismos de concorrência (*thread-safety*), garantindo que lances simultâneos, inclusive de valores idênticos, não sejam aceitos ao mesmo tempo, além do tratamento de exceções remotas para lance menor ou igual ao atual e para item já encerrado. O Quadro 1 apresenta os recursos utilizados neste projeto.

**Quadro 1 – Recursos utilizados no projeto**

| Recurso | Finalidade |
| :--- | :--- |
| Ubuntu 22.04 | Sistema operacional utilizado |
| Go (version go1.27.5 linux/amd64) | Linguagem de implementação de servidor e cliente |
| `google.golang.org/grpc` | Biblioteca gRPC (servidor, cliente, status, codes, peer) |
| `google.golang.org/protobuf` | Runtime de Protocol Buffers |
| `protoc` | Compilador de arquivos `.proto` |
| `protoc-gen-go` e `protoc-gen-go-grpc` | Plugins que geram as mensagens e os stubs em Go |
| Pacotes padrão `sync`, `time`, `context`, `net`, `bufio`, `math` | Sincronização, temporização, prazos, extração de IP, interface de console e validação numérica |
| `go test -race` | Testes automatizados e detecção de corridas de dados |

*Fonte: Elaborado pelos autores (2026).*

#### 5.9.1.1 Fundamentação Teórica

**Chamada de procedimento remoto (RPC) e RMI:** A Chamada de Procedimento Remoto (RPC) permite que um programa execute funções em outro computador de forma parecida com uma chamada comum dentro do próprio programa, escondendo os detalhes da comunicação em rede (Birrell; Nelson, 1984; Tanenbaum; Van Steen, 2007). No modelo orientado a objetos, essa ideia é ampliada pela Invocação de Métodos Remotos (RMI), que permite acionar métodos de objetos em outras máquinas e repassar erros de volta ao chamador (Coulouris et al., 2013). Diferentemente de uma chamada local, porém, a comunicação pela rede está sujeita a atrasos, falhas parciais e vários clientes tentando alterar os mesmos dados ao mesmo tempo (Coulouris et al., 2013; Tanenbaum; Van Steen, 2007).

**gRPC e Protocol Buffers:** O gRPC é uma ferramenta moderna de código aberto para chamadas remotas que usa *Protocol Buffers* (Protobuf) para definir os serviços e estruturar as mensagens trocadas (gRPC, 2026a; Protocol Buffers, 2026). A partir de um arquivo de contrato `.proto`, o compilador `protoc` gera automaticamente o código de comunicação entre cliente e servidor, enquanto o uso do protocolo HTTP/2 permite trocar dados de forma compacta, rápida e com controle de tempo limite (gRPC, 2026a; Protocol Buffers, 2026). Como a linguagem Go não usa blocos `try/catch` e trata erros como valores retornados pelas funções, o gRPC devolve códigos padronizados de erro — como `InvalidArgument`, `NotFound`, `Aborted` e `FailedPrecondition` — acompanhados de mensagens claras (Donovan; Kernighan, 2015; gRPC, 2026b).

**Concorrência em Go:** A linguagem Go facilita o atendimento de vários clientes ao mesmo tempo por meio de rotinas leves chamadas *goroutines* e travas de acesso que impedem alterações conflitantes sobre o mesmo dado (Donovan; Kernighan, 2015). Em um servidor gRPC escrito em Go, cada requisição recebida roda em sua própria *goroutine*, o que exige proteger os dados compartilhados para evitar falhas de acesso simultâneo (Donovan; Kernighan, 2015; gRPC, 2026a). Para verificar se o programa está protegido contra esse tipo de conflito durante os testes, a própria linguagem oferece a ferramenta `go test -race` (The Go Programming Language, 2026).

#### 5.9.1.2 Arquitetura e implementação do sistema

O arquivo de contrato `leilao.proto` define as quatro operações disponíveis no serviço `Leilao`: cadastrar um item (`CadastrarItem`), listar os itens e o tempo restante (`ListarItens`), registrar um lance (`RegistrarLance`) e consultar o resultado final após o encerramento (`ObterResultado`) (gRPC, 2026a). Para evitar fraudes na identificação dos compradores, o próprio servidor identifica o endereço IP do cliente diretamente pela conexão de rede, sem depender de um IP informado pelo usuário.

Para evitar conflitos quando vários compradores enviam lances ao mesmo tempo, o servidor utiliza dois níveis de trava: uma trava geral protege o cadastro e a lista de itens da rodada, enquanto uma trava individual protege cada produto separadamente (Donovan; Kernighan, 2015). Dessa forma, a verificação e a atualização do maior lance de um item ocorrem com segurança e sem bloquear disputas em outros produtos. O servidor também recusa valores inválidos, controla o prazo de 5 minutos (ajustável para testes) a partir do primeiro item cadastrado e encerra todos os produtos de forma consistente ao término do tempo. Diante de qualquer irregularidade — como lance abaixo do mínimo, valor menor ou igual ao lance atual, item inexistente ou leilão já encerrado —, o servidor retorna um código de erro padronizado do gRPC (`InvalidArgument`, `Aborted`, `NotFound` ou `FailedPrecondition`), que o cliente exibe em uma mensagem clara ao usuário (gRPC, 2026b).

### 5.9.2 Resultados e discussões

A correção funcional e a ausência de condições de corrida foram validadas por quatro testes automatizados sob o detector `-race`, que instrumenta acessos concorrentes à memória em tempo de execução (The Go Programming Language, 2026). Na execução de `go test -race -v ./...`, o pacote `leilao/internal/servidor` passou integralmente em `1.046s` com zero *data races*: `TestLancesIdenticosConcorrentes` disparou 200 *goroutines* simultâneas com o mesmo lance (R$ 500,00), aceitando exatamente 1 e retornando `Aborted` às outras 199; `TestMaiorLanceVence` executou 301 lances paralelos (R$ 100,00 a R$ 400,00), convergindo corretamente ao vencedor de R$ 400,00; `TestExcecoes` validou todos os códigos de erro de domínio; e `TestIntegracaoGRPCReal` subiu um `grpc.Server` real em `127.0.0.1:0`, validando comunicação HTTP/2 + Protobuf, rejeição de `NaN`/`±Inf`, exceções remotas e captura real do IP `127.0.0.1`. Para verificar determinismo sob estresse, executou-se `go test -race -count=20 ./...`, obtendo `PASS` em `1.436s` sem falhas ou corridas nas 20 rodadas consecutivas, conforme ilustrado na Figura 1.

**Figura 1 – Execução dos testes automatizados com detector de corridas (`go test -race`)**

![Execução dos testes automatizados com detector de corridas (go test -race)](evidencias/print_1_testes_race.png)

*Fonte: Elaborado pelos autores (2026).*

Em seguida, conduziu-se um cenário funcional fim a fim sobre TCP real com `./bin/servidor -addr 127.0.0.1:50051 -duracao 8s` e três clientes independentes (`Ana`, `Bruno` e `Carla`). `Ana` cadastrou *Notebook* (mínimo R$ 1000,00) e *Monitor* (mínimo R$ 400,00); `Bruno` e `Carla` registraram lances válidos no *Notebook* (R$ 1100,00 e R$ 1200,00); `Ana` tentou empatar em R$ 1200,00 (recusado com `Aborted`) e elevou para R$ 1300,00; `Carla` tentou R$ 300,00 no *Monitor* (recusado com `InvalidArgument`); após 8 segundos, um lance tardio de `Bruno` foi recusado com `FailedPrecondition` e `ObterResultado` exibiu os arrematantes com IP real. A Figura 2 apresenta o registro completo da rodada no terminal do servidor, enquanto a Figura 3 evidencia a interação nos clientes, as exceções remotas retornadas pelo gRPC e a declaração final dos arrematantes.

**Figura 2 – Log do servidor gRPC durante a rodada de leilão com múltiplos clientes**

![Log do servidor gRPC durante a rodada de leilão com múltiplos clientes](evidencias/print_2_servidor_leilao.png)

*Fonte: Elaborado pelos autores (2026).*

**Figura 3 – Saída dos clientes evidenciando exceções remotas e declaração dos arrematantes**

![Saída dos clientes evidenciando exceções remotas e declaração dos arrematantes](evidencias/print_3_clientes_excecoes.png)

*Fonte: Elaborado pelos autores (2026).*

Na análise arquitetural, a trava granular por item superou o uso de um único *mutex* global ao evitar contenção entre produtos independentes, preservando a consistência da rodada (Donovan; Kernighan, 2015). Centralizar o relógio de encerramento no servidor eliminou problemas de dessincronização entre relógios físicos dos clientes (Coulouris et al., 2013; Tanenbaum; Van Steen, 2007). Comparado ao RMI tradicional, que frequentemente acopla cliente e servidor a uma única plataforma de linguagem, o gRPC favorece interoperabilidade multilíngue por contrato `.proto` e serialização binária compacta sobre HTTP/2 (Coulouris et al., 2013; gRPC, 2026a; Protocol Buffers, 2026). Por fim, como limitações do protótipo destacam-se o estado mantido apenas em memória, o uso de ponto flutuante (`double`) para valores monetários, o canal sem criptografia TLS e a atualização sob demanda (*polling*) pelo cliente; como melhorias futuras, recomendam-se *server streaming* do gRPC para notificação em tempo real de novos lances, persistência em banco de dados, representação monetária em centavos inteiros e comunicação protegida por TLS (gRPC, 2026a).

### 5.9.3 Referências

BIRRELL, Andrew D.; NELSON, Bruce Jay. Implementing Remote Procedure Calls. **ACM Transactions on Computer Systems**, v. 2, n. 1, p. 39-59, fev. 1984.

COULOURIS, George; DOLLIMORE, Jean; KINDBERG, Tim; BLAIR, Gordon. **Sistemas distribuídos**: conceitos e projeto. 5. ed. Porto Alegre: Bookman, 2013.

DONOVAN, Alan A. A.; KERNIGHAN, Brian W. **The Go Programming Language**. New York: Addison-Wesley, 2015.

GRPC. **Core concepts, architecture and lifecycle**. [S. l.]: Cloud Native Computing Foundation, 2026a. Disponível em: https://grpc.io/docs/what-is-grpc/core-concepts/. Acesso em: 16 dez. 2026.

GRPC. **Status codes and their use in gRPC**. [S. l.]: Cloud Native Computing Foundation, 2026b. Disponível em: https://grpc.io/docs/guides/status-codes/. Acesso em: 16 dez. 2026.

PROTOCOL BUFFERS. **Language Guide (proto3)**. [S. l.]: Google, 2026. Disponível em: https://protobuf.dev/programming-guides/proto3/. Acesso em: 16 dez. 2026.

TANENBAUM, Andrew S.; VAN STEEN, Maarten. **Sistemas distribuídos**: princípios e paradigmas. 2. ed. São Paulo: Pearson Prentice Hall, 2007.

THE GO PROGRAMMING LANGUAGE. **Data Race Detector**. [S. l.]: Google, 2026. Disponível em: https://go.dev/doc/articles/race_detector. Acesso em: 16 dez. 2026.
