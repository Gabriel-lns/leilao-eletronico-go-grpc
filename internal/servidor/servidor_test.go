package servidor

import (
	"context"
	"fmt"
	"math"
	"net"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"google.golang.org/grpc"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/credentials/insecure"
	"google.golang.org/grpc/status"

	"leilao/pb"
)

func novoComItem(t *testing.T) (*Servidor, int32) {
	t.Helper()
	s := Novo(time.Minute)
	r, err := s.CadastrarItem(context.Background(), &pb.CadastrarItemRequest{Nome: "Notebook", Descricao: "usado", PrecoMinimo: 100})
	if err != nil {
		t.Fatal(err)
	}
	return s, r.ItemId
}

// Lances idênticos e simultâneos: exatamente um pode ser aceito.
func TestLancesIdenticosConcorrentes(t *testing.T) {
	s, id := novoComItem(t)
	const n = 200
	var aceitos, recusados int32
	var wg sync.WaitGroup
	start := make(chan struct{})
	for i := 0; i < n; i++ {
		wg.Add(1)
		go func(i int) {
			defer wg.Done()
			<-start
			_, err := s.RegistrarLance(context.Background(), &pb.RegistrarLanceRequest{
				ClienteNome: fmt.Sprintf("c%d", i), ItemId: id, Valor: 500})
			if err == nil {
				atomic.AddInt32(&aceitos, 1)
			} else if status.Code(err) == codes.Aborted {
				atomic.AddInt32(&recusados, 1)
			}
		}(i)
	}
	close(start)
	wg.Wait()
	if aceitos != 1 || recusados != n-1 {
		t.Fatalf("esperado 1 aceito e %d recusados; obtido %d e %d", n-1, aceitos, recusados)
	}
}

// Lances crescentes em ordem arbitrária: o maior deve prevalecer.
func TestMaiorLanceVence(t *testing.T) {
	s, id := novoComItem(t)
	var wg sync.WaitGroup
	for v := 100; v <= 400; v++ {
		wg.Add(1)
		go func(v int) {
			defer wg.Done()
			s.RegistrarLance(context.Background(), &pb.RegistrarLanceRequest{ClienteNome: "x", ItemId: id, Valor: float64(v)})
		}(v)
	}
	wg.Wait()
	l, _ := s.ListarItens(context.Background(), &pb.ListarItensRequest{})
	if got := l.Itens[0].LanceAtual; got != 400 {
		t.Fatalf("lance final esperado 400, obtido %.2f", got)
	}
}

func TestExcecoes(t *testing.T) {
	s, id := novoComItem(t)
	ctx := context.Background()

	if _, err := s.RegistrarLance(ctx, &pb.RegistrarLanceRequest{ClienteNome: "a", ItemId: id, Valor: 50}); status.Code(err) != codes.InvalidArgument {
		t.Errorf("abaixo do mínimo: código %v", status.Code(err))
	}
	if _, err := s.RegistrarLance(ctx, &pb.RegistrarLanceRequest{ClienteNome: "a", ItemId: id, Valor: 150}); err != nil {
		t.Fatalf("lance válido recusado: %v", err)
	}
	if _, err := s.RegistrarLance(ctx, &pb.RegistrarLanceRequest{ClienteNome: "b", ItemId: id, Valor: 150}); status.Code(err) != codes.Aborted {
		t.Errorf("lance igual: código %v", status.Code(err))
	}
	if _, err := s.RegistrarLance(ctx, &pb.RegistrarLanceRequest{ClienteNome: "b", ItemId: 99, Valor: 150}); status.Code(err) != codes.NotFound {
		t.Errorf("item inexistente: código %v", status.Code(err))
	}

	s.Encerrar()
	if _, err := s.RegistrarLance(ctx, &pb.RegistrarLanceRequest{ClienteNome: "b", ItemId: id, Valor: 999}); status.Code(err) != codes.FailedPrecondition {
		t.Errorf("item encerrado: código %v", status.Code(err))
	}
	r, err := s.ObterResultado(ctx, &pb.ObterResultadoRequest{})
	if err != nil || r.Itens[0].Lider != "a" {
		t.Errorf("resultado inesperado: %v %v", r, err)
	}
}

func TestIntegracaoGRPCReal(t *testing.T) {
	lis, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatalf("falha ao abrir listener TCP: %v", err)
	}
	defer lis.Close()

	srv := Novo(time.Minute)
	g := grpc.NewServer()
	pb.RegisterLeilaoServer(g, srv)
	go func() {
		_ = g.Serve(lis)
	}()
	defer g.GracefulStop()

	conn, err := grpc.NewClient(lis.Addr().String(), grpc.WithTransportCredentials(insecure.NewCredentials()))
	if err != nil {
		t.Fatalf("falha ao criar cliente gRPC: %v", err)
	}
	defer conn.Close()

	client := pb.NewLeilaoClient(conn)
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	// Validações de NaN e Inf no cadastro
	for _, invalido := range []float64{math.NaN(), math.Inf(1), math.Inf(-1)} {
		if _, err := client.CadastrarItem(ctx, &pb.CadastrarItemRequest{
			Nome: "Invalido", Descricao: "teste", PrecoMinimo: invalido,
		}); status.Code(err) != codes.InvalidArgument {
			t.Errorf("CadastrarItem(%v): esperado InvalidArgument, obtido %v", invalido, status.Code(err))
		}
	}

	// Cadastro válido
	cadResp, err := client.CadastrarItem(ctx, &pb.CadastrarItemRequest{
		Nome: "Notebook", Descricao: "i7 16GB", PrecoMinimo: 1000,
	})
	if err != nil {
		t.Fatalf("CadastrarItem válido falhou: %v", err)
	}
	id := cadResp.GetItemId()

	// Listagem inicial
	listResp, err := client.ListarItens(ctx, &pb.ListarItensRequest{})
	if err != nil {
		t.Fatalf("ListarItens falhou: %v", err)
	}
	if len(listResp.Itens) != 1 || listResp.LeilaoEncerrado {
		t.Fatalf("listagem inicial inesperada: %+v", listResp)
	}

	// Resultado antes do encerramento deve retornar FailedPrecondition
	if _, err := client.ObterResultado(ctx, &pb.ObterResultadoRequest{}); status.Code(err) != codes.FailedPrecondition {
		t.Errorf("ObterResultado antes de encerrar: esperado FailedPrecondition, obtido %v", status.Code(err))
	}

	// Validações de NaN e Inf no lance
	for _, invalido := range []float64{math.NaN(), math.Inf(1), math.Inf(-1)} {
		if _, err := client.RegistrarLance(ctx, &pb.RegistrarLanceRequest{
			ClienteNome: "Ana", ItemId: id, Valor: invalido,
		}); status.Code(err) != codes.InvalidArgument {
			t.Errorf("RegistrarLance(%v): esperado InvalidArgument, obtido %v", invalido, status.Code(err))
		}
	}

	// Lance abaixo do preço mínimo -> InvalidArgument
	if _, err := client.RegistrarLance(ctx, &pb.RegistrarLanceRequest{
		ClienteNome: "Ana", ItemId: id, Valor: 500,
	}); status.Code(err) != codes.InvalidArgument {
		t.Errorf("lance abaixo do mínimo: esperado InvalidArgument, obtido %v", status.Code(err))
	}

	// Item inexistente -> NotFound
	if _, err := client.RegistrarLance(ctx, &pb.RegistrarLanceRequest{
		ClienteNome: "Ana", ItemId: 999, Valor: 1500,
	}); status.Code(err) != codes.NotFound {
		t.Errorf("item inexistente: esperado NotFound, obtido %v", status.Code(err))
	}

	// Lance válido
	lanceResp, err := client.RegistrarLance(ctx, &pb.RegistrarLanceRequest{
		ClienteNome: "Ana", ItemId: id, Valor: 1200,
	})
	if err != nil || lanceResp.GetLanceAtual() != 1200 {
		t.Fatalf("lance válido falhou: resp=%+v err=%v", lanceResp, err)
	}

	// Lance igual -> Aborted
	if _, err := client.RegistrarLance(ctx, &pb.RegistrarLanceRequest{
		ClienteNome: "Bruno", ItemId: id, Valor: 1200,
	}); status.Code(err) != codes.Aborted {
		t.Errorf("lance igual: esperado Aborted, obtido %v", status.Code(err))
	}

	// Lance superior válido
	if _, err := client.RegistrarLance(ctx, &pb.RegistrarLanceRequest{
		ClienteNome: "Bruno", ItemId: id, Valor: 1500,
	}); err != nil {
		t.Fatalf("lance superior falhou: %v", err)
	}

	// Verifica captura real do IP 127.0.0.1 via peer.FromContext
	listResp, err = client.ListarItens(ctx, &pb.ListarItensRequest{})
	if err != nil {
		t.Fatalf("ListarItens pós-lances falhou: %v", err)
	}
	it := listResp.Itens[0]
	if it.Lider != "Bruno" || it.LanceAtual != 1500 || it.LiderIp != "127.0.0.1" {
		t.Fatalf("estado do item inesperado: lider=%q valor=%.2f ip=%q", it.Lider, it.LanceAtual, it.LiderIp)
	}

	// Encerra o leilão e testa FailedPrecondition em lance tardio
	srv.Encerrar()
	if _, err := client.RegistrarLance(ctx, &pb.RegistrarLanceRequest{
		ClienteNome: "Carla", ItemId: id, Valor: 2000,
	}); status.Code(err) != codes.FailedPrecondition {
		t.Errorf("lance após encerramento: esperado FailedPrecondition, obtido %v", status.Code(err))
	}

	// ObterResultado pós-encerramento
	resResp, err := client.ObterResultado(ctx, &pb.ObterResultadoRequest{})
	if err != nil {
		t.Fatalf("ObterResultado falhou: %v", err)
	}
	if len(resResp.Itens) != 1 || !resResp.Itens[0].Encerrado || resResp.Itens[0].Lider != "Bruno" || resResp.Itens[0].LiderIp != "127.0.0.1" || resResp.Itens[0].LanceAtual != 1500 {
		t.Fatalf("resultado final inesperado: %+v", resResp.Itens)
	}
}
