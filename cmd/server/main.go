// Programa principal do servidor gRPC de leilão eletrônico.
package main

import (
	"flag"
	"log"
	"net"
	"time"

	"google.golang.org/grpc"

	"leilao/internal/servidor"
	"leilao/pb"
)

func main() {
	// Flags configuráveis via terminal: porta de escuta e duração da rodada
	// (padrão 5 minutos; pode ser reduzido para 30s em demonstrações).
	addr := flag.String("addr", ":50051", "endereço de escuta")
	dur := flag.Duration("duracao", 5*time.Minute, "duração da rodada de lances")
	flag.Parse()

	// Abre o socket TCP onde o servidor ficará aguardando clientes.
	lis, err := net.Listen("tcp", *addr)
	if err != nil {
		log.Fatalf("falha ao escutar em %s: %v", *addr, err)
	}

	// Cria o servidor gRPC e registra o nosso objeto remoto de leilão.
	g := grpc.NewServer()
	pb.RegisterLeilaoServer(g, servidor.Novo(*dur))

	// Inicia o loop de atendimento (o gRPC cria uma goroutine por chamada).
	log.Printf("servidor de leilão em %s (rodada de %s, contada a partir do 1º item)", *addr, *dur)
	if err := g.Serve(lis); err != nil {
		log.Fatalf("falha no servidor: %v", err)
	}
}
