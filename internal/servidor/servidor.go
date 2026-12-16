// Package servidor implementa o objeto remoto que gerencia o estado do leilão,
// garantindo concorrência segura (thread-safety), temporização centralizada e
// tratamento de exceções remotas via códigos de status gRPC.
package servidor

import (
	"context"
	"fmt"
	"log"
	"math"
	"net"
	"sync"
	"time"

	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/peer"
	"google.golang.org/grpc/status"

	"leilao/pb"
)

// item guarda o estado de um único produto em memória.
// Cada item possui seu próprio sync.Mutex (trava individual), evitando que uma
// disputa intensa por um produto bloqueie lances em outros produtos.
type item struct {
	mu          sync.Mutex // trava exclusiva para leitura/escrita deste item
	id          int32
	nome        string
	descricao   string
	precoMinimo float64
	lanceAtual  float64
	lider       string
	liderIP     string
	encerrado   bool
}

// snapshot tira uma "fotografia" consistente do item sob trava.
// O defer garante que a trava seja sempre liberada ao sair da função.
func (it *item) snapshot() *pb.Item {
	it.mu.Lock()
	defer it.mu.Unlock()
	return &pb.Item{
		Id:          it.id,
		Nome:        it.nome,
		Descricao:   it.descricao,
		PrecoMinimo: it.precoMinimo,
		LanceAtual:  it.lanceAtual,
		Lider:       it.lider,
		LiderIp:     it.liderIP,
		Encerrado:   it.encerrado,
	}
}

// Servidor implementa a interface pb.LeilaoServer gerada pelo protoc.
// Usa uma trava geral de leitura/escrita (sync.RWMutex) para o catálogo global:
// vários clientes podem listar ao mesmo tempo (RLock), mas cadastros e
// encerramento adquirem escrita exclusiva (Lock).
type Servidor struct {
	pb.UnimplementedLeilaoServer

	mu        sync.RWMutex    // trava geral: protege catálogo, IDs e estado da rodada
	itens     []*item         // lista ordenada dos itens cadastrados
	porID     map[int32]*item // índice O(1) para localizar um item rapidamente pelo ID
	proximoID int32           // gerador sequencial de IDs (1, 2, 3...)
	duracao   time.Duration   // duração da rodada (5 minutos por padrão)
	iniciado  bool            // indica se o cronômetro já foi disparado
	fim       time.Time       // instante exato de encerramento no relógio do servidor
	encerrado bool            // indica se a rodada já foi finalizada
}

// Novo instancia um servidor pronto para receber cadastros.
// O cronômetro da rodada começa a contar apenas quando o 1º item é cadastrado.
func Novo(duracao time.Duration) *Servidor {
	return &Servidor{
		porID:     make(map[int32]*item),
		proximoID: 1,
		duracao:   duracao,
	}
}

// ipDoCliente extrai o endereço IP real diretamente da conexão TCP do gRPC.
// Isso impede que um cliente informe um IP falso na requisição.
func ipDoCliente(ctx context.Context) string {
	p, ok := peer.FromContext(ctx)
	if !ok || p.Addr == nil {
		// Chamadas diretas em testes unitários sem rede não possuem peer TCP.
		return "desconhecido"
	}
	host, _, err := net.SplitHostPort(p.Addr.String())
	if err != nil {
		return p.Addr.String()
	}
	return host
}

// CadastrarItem valida e registra um novo produto no catálogo do leilão.
func (s *Servidor) CadastrarItem(ctx context.Context, req *pb.CadastrarItemRequest) (*pb.CadastrarItemResponse, error) {
	// Validações de entrada feitas antes de adquirir qualquer trava.
	if req.GetNome() == "" {
		return nil, status.Error(codes.InvalidArgument, "o nome do item é obrigatório")
	}
	if math.IsNaN(req.GetPrecoMinimo()) || math.IsInf(req.GetPrecoMinimo(), 0) || req.GetPrecoMinimo() <= 0 {
		return nil, status.Error(codes.InvalidArgument, "o preço mínimo deve ser um número finito e maior que zero")
	}

	// Trava exclusiva no servidor para modificar catálogo e estado da rodada.
	s.mu.Lock()
	defer s.mu.Unlock()

	if s.encerrado {
		return nil, status.Error(codes.FailedPrecondition, "o leilão já foi encerrado; não é possível cadastrar itens")
	}
	// Primeiro cadastro inicia o cronômetro centralizado de 5 minutos.
	if !s.iniciado {
		s.iniciado = true
		s.fim = time.Now().Add(s.duracao)
		time.AfterFunc(s.duracao, s.Encerrar)
		log.Printf("rodada iniciada; encerra em %s", s.duracao)
	}

	it := &item{
		id:          s.proximoID,
		nome:        req.GetNome(),
		descricao:   req.GetDescricao(),
		precoMinimo: req.GetPrecoMinimo(),
	}
	s.proximoID++
	s.itens = append(s.itens, it)
	s.porID[it.id] = it

	log.Printf("item #%d cadastrado: %q (mínimo R$ %.2f)", it.id, it.nome, it.precoMinimo)
	return &pb.CadastrarItemResponse{ItemId: it.id}, nil
}

// ListarItens devolve todos os produtos com maior lance atual e tempo restante.
func (s *Servidor) ListarItens(ctx context.Context, _ *pb.ListarItensRequest) (*pb.ListarItensResponse, error) {
	// RLock permite múltiplas listagens simultâneas sem bloquear outros leitores.
	s.mu.RLock()
	itens := append([]*item(nil), s.itens...) // cópia rasa para liberar s.mu logo
	encerrado := s.encerrado
	restante := 0
	if s.iniciado && !encerrado {
		if d := time.Until(s.fim); d > 0 {
			restante = int(d.Seconds())
		}
	}
	s.mu.RUnlock()

	resp := &pb.ListarItensResponse{
		LeilaoEncerrado:   encerrado,
		SegundosRestantes: int32(restante),
	}
	// Coleta o snapshot consistente de cada item individualmente.
	for _, it := range itens {
		resp.Itens = append(resp.Itens, it.snapshot())
	}
	return resp, nil
}

// RegistrarLance valida e registra um lance de forma atômica por item.
// Resolve os 2 desafios técnicos: concorrência (Mutex por item) e exceções gRPC.
func (s *Servidor) RegistrarLance(ctx context.Context, req *pb.RegistrarLanceRequest) (*pb.RegistrarLanceResponse, error) {
	// 1. Validação básica dos parâmetros recebidos.
	if req.GetClienteNome() == "" {
		return nil, status.Error(codes.InvalidArgument, "o nome do cliente é obrigatório")
	}
	if math.IsNaN(req.GetValor()) || math.IsInf(req.GetValor(), 0) || req.GetValor() <= 0 {
		return nil, status.Error(codes.InvalidArgument, "o valor do lance deve ser um número finito e positivo")
	}

	// 2. Localiza o item sob leitura compartilhada e libera a trava geral logo.
	s.mu.RLock()
	it, ok := s.porID[req.GetItemId()]
	s.mu.RUnlock()
	if !ok {
		return nil, status.Errorf(codes.NotFound, "item #%d não existe", req.GetItemId())
	}

	// 3. Captura o IP real do comprador a partir da conexão TCP.
	ip := ipDoCliente(ctx)

	// 4. Seção crítica do item: verificar e atualizar acontecem de forma
	// indivisível. Se dois clientes enviarem o mesmo valor ao mesmo tempo, o
	// primeiro atualiza e o segundo já encontra lanceAtual atualizado (Aborted).
	it.mu.Lock()
	defer it.mu.Unlock()

	if it.encerrado {
		return nil, status.Errorf(codes.FailedPrecondition, "o leilão do item #%d já foi encerrado", it.id)
	}
	if req.GetValor() < it.precoMinimo {
		return nil, status.Errorf(codes.InvalidArgument,
			"lance de R$ %.2f abaixo do preço mínimo (R$ %.2f)", req.GetValor(), it.precoMinimo)
	}
	if req.GetValor() <= it.lanceAtual {
		return nil, status.Errorf(codes.Aborted,
			"lance de R$ %.2f não supera o lance atual de R$ %.2f", req.GetValor(), it.lanceAtual)
	}

	// Lance válido: atualiza o líder e o valor atual do produto.
	it.lanceAtual = req.GetValor()
	it.lider = req.GetClienteNome()
	it.liderIP = ip
	log.Printf("item #%d: novo lance R$ %.2f de %s (%s)", it.id, it.lanceAtual, it.lider, ip)

	return &pb.RegistrarLanceResponse{
		LanceAtual: it.lanceAtual,
		Mensagem:   fmt.Sprintf("lance aceito: você lidera o item #%d", it.id),
	}, nil
}

// Encerrar finaliza a rodada e declara os vencedores no log do servidor.
// É idempotente: chamadas repetidas após o encerramento não causam efeito.
func (s *Servidor) Encerrar() {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.encerrado {
		return
	}
	s.encerrado = true

	// Mantém s.mu travado enquanto fecha cada item seguindo a ordem fixa
	// servidor -> item (zero risco de deadlock) e elimina qualquer janela
	// entre o encerramento global e o encerramento individual dos produtos.
	for _, it := range s.itens {
		it.mu.Lock()
		it.encerrado = true
		if it.lider == "" {
			log.Printf("item #%d (%s): encerrado SEM lances", it.id, it.nome)
		} else {
			log.Printf("item #%d (%s): vencedor %s (%s) com R$ %.2f", it.id, it.nome, it.lider, it.liderIP, it.lanceAtual)
		}
		it.mu.Unlock()
	}
	log.Println("leilão encerrado")
}

// ObterResultado devolve os arrematantes de cada item após o fim da rodada.
// Se o leilão ainda estiver aberto, retorna FailedPrecondition.
func (s *Servidor) ObterResultado(ctx context.Context, _ *pb.ObterResultadoRequest) (*pb.ObterResultadoResponse, error) {
	l, _ := s.ListarItens(ctx, &pb.ListarItensRequest{})
	if !l.LeilaoEncerrado {
		return nil, status.Error(codes.FailedPrecondition, "o leilão ainda está em andamento")
	}
	return &pb.ObterResultadoResponse{Itens: l.Itens}, nil
}
