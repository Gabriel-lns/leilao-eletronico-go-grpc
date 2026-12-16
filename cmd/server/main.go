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
	addr := flag.String("addr", ":50051", "endereço de escuta")
	dur := flag.Duration("duracao", 5*time.Minute, "duração da rodada de lances")
	flag.Parse()

	lis, err := net.Listen("tcp", *addr)
	if err != nil {
		log.Fatalf("falha ao escutar em %s: %v", *addr, err)
	}
	g := grpc.NewServer()
	pb.RegisterLeilaoServer(g, servidor.Novo(*dur))
	log.Printf("servidor de leilão em %s (rodada de %s, contada a partir do 1º item)", *addr, *dur)
	if err := g.Serve(lis); err != nil {
		log.Fatalf("falha no servidor: %v", err)
	}
}
