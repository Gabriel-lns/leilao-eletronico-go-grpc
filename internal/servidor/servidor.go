// Package servidor implementa o objeto remoto que gerencia o leilão.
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

// item guarda o estado de um produto. Cada item possui o seu próprio mutex,
// de modo que lances em itens diferentes não se bloqueiam mutuamente.
type item struct {
	mu          sync.Mutex
	id          int32
	nome        string
	descricao   string
	precoMinimo float64
	lanceAtual  float64
	lider       string
	liderIP     string
	encerrado   bool
}

// snapshot copia o estado do item sob lock (leitura consistente).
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

// Servidor implementa pb.LeilaoServer.
type Servidor struct {
	pb.UnimplementedLeilaoServer

	mu        sync.RWMutex // protege itens, proximoID, iniciado, fim e encerrado
	itens     []*item
	porID     map[int32]*item
	proximoID int32
	duracao   time.Duration
	iniciado  bool
	fim       time.Time
	encerrado bool
}

// Novo cria um servidor de leilão cuja rodada dura 'duracao' (5 min no enunciado).
// O cronômetro começa a contar no cadastro do primeiro item.
func Novo(duracao time.Duration) *Servidor {
	return &Servidor{
		porID:     make(map[int32]*item),
		proximoID: 1,
		duracao:   duracao,
	}
}

// ipDoCliente extrai o IP remoto da conexão gRPC.
func ipDoCliente(ctx context.Context) string {
	p, ok := peer.FromContext(ctx)
	if !ok || p.Addr == nil {
		return "desconhecido"
	}
	host, _, err := net.SplitHostPort(p.Addr.String())
	if err != nil {
		return p.Addr.String()
	}
	return host
}

// CadastrarItem registra um novo produto.
func (s *Servidor) CadastrarItem(ctx context.Context, req *pb.CadastrarItemRequest) (*pb.CadastrarItemResponse, error) {
	if req.GetNome() == "" {
		return nil, status.Error(codes.InvalidArgument, "o nome do item é obrigatório")
	}
	if math.IsNaN(req.GetPrecoMinimo()) || math.IsInf(req.GetPrecoMinimo(), 0) || req.GetPrecoMinimo() <= 0 {
		return nil, status.Error(codes.InvalidArgument, "o preço mínimo deve ser um número finito maior que zero")
	}

	s.mu.Lock()
	defer s.mu.Unlock()

	if s.encerrado {
		return nil, status.Error(codes.FailedPrecondition, "o leilão já foi encerrado; não é possível cadastrar itens")
	}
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

// ListarItens devolve o estado atual de todos os itens.
func (s *Servidor) ListarItens(ctx context.Context, _ *pb.ListarItensRequest) (*pb.ListarItensResponse, error) {
	s.mu.RLock()
	itens := append([]*item(nil), s.itens...)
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
	for _, it := range itens {
		resp.Itens = append(resp.Itens, it.snapshot())
	}
	return resp, nil
}

// RegistrarLance valida e registra um lance de forma atômica por item.
func (s *Servidor) RegistrarLance(ctx context.Context, req *pb.RegistrarLanceRequest) (*pb.RegistrarLanceResponse, error) {
	if req.GetClienteNome() == "" {
		return nil, status.Error(codes.InvalidArgument, "o nome do cliente é obrigatório")
	}
	if math.IsNaN(req.GetValor()) || math.IsInf(req.GetValor(), 0) || req.GetValor() <= 0 {
		return nil, status.Error(codes.InvalidArgument, "o valor do lance deve ser um número finito e positivo")
	}

	s.mu.RLock()
	it, ok := s.porID[req.GetItemId()]
	s.mu.RUnlock()
	if !ok {
		return nil, status.Errorf(codes.NotFound, "item #%d não existe", req.GetItemId())
	}

	ip := ipDoCliente(ctx)

	// ---- seção crítica: verificação + atualização são indivisíveis ----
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

	it.lanceAtual = req.GetValor()
	it.lider = req.GetClienteNome()
	it.liderIP = ip
	log.Printf("item #%d: novo lance R$ %.2f de %s (%s)", it.id, it.lanceAtual, it.lider, ip)

	return &pb.RegistrarLanceResponse{
		LanceAtual: it.lanceAtual,
		Mensagem:   fmt.Sprintf("lance aceito: você lidera o item #%d", it.id),
	}, nil
}

// Encerrar fecha a rodada e declara os vencedores. É idempotente.
func (s *Servidor) Encerrar() {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.encerrado {
		return
	}
	s.encerrado = true

	// Mantém s.mu durante o loop seguindo a ordem canônica servidor -> item,
	// eliminando a micro-janela entre encerramento global e por item.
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

// ObterResultado devolve os arrematantes; só é válido após o encerramento.
func (s *Servidor) ObterResultado(ctx context.Context, _ *pb.ObterResultadoRequest) (*pb.ObterResultadoResponse, error) {
	l, _ := s.ListarItens(ctx, &pb.ListarItensRequest{})
	if !l.LeilaoEncerrado {
		return nil, status.Error(codes.FailedPrecondition, "o leilão ainda está em andamento")
	}
	return &pb.ObterResultadoResponse{Itens: l.Itens}, nil
}
