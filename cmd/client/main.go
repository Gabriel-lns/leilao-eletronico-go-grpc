package main

import (
	"bufio"
	"context"
	"flag"
	"fmt"
	"log"
	"os"
	"strconv"
	"strings"
	"time"

	"google.golang.org/grpc"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/credentials/insecure"
	"google.golang.org/grpc/status"

	"leilao/pb"
)

var in = bufio.NewReader(os.Stdin)

func ler(prompt string) string {
	fmt.Print(prompt)
	s, _ := in.ReadString('\n')
	return strings.TrimSpace(s)
}

func lerNumero(prompt string) (float64, error) {
	return strconv.ParseFloat(strings.ReplaceAll(ler(prompt), ",", "."), 64)
}

func ctx() (context.Context, context.CancelFunc) {
	return context.WithTimeout(context.Background(), 5*time.Second)
}

func mostrarErro(err error) {
	st, _ := status.FromError(err)
	fmt.Printf("✗ Erro remoto [%s]: %s\n", st.Code(), st.Message())
}

func listar(c pb.LeilaoClient) *pb.ListarItensResponse {
	cx, cancel := ctx()
	defer cancel()
	r, err := c.ListarItens(cx, &pb.ListarItensRequest{})
	if err != nil {
		mostrarErro(err)
		return nil
	}
	if r.LeilaoEncerrado {
		fmt.Println("\n=== LEILÃO ENCERRADO — ARREMATANTES ===")
	} else if len(r.Itens) > 0 {
		fmt.Printf("\n=== ITENS EM LEILÃO (restam %02d:%02d) ===\n", r.SegundosRestantes/60, r.SegundosRestantes%60)
	}
	if len(r.Itens) == 0 {
		fmt.Println("(nenhum item cadastrado)")
	}
	for _, it := range r.Itens {
		fmt.Printf("#%d %s — %s\n", it.Id, it.Nome, it.Descricao)
		switch {
		case it.Encerrado && it.Lider == "":
			fmt.Printf("    mínimo R$ %.2f | encerrado sem lances\n", it.PrecoMinimo)
		case it.Encerrado:
			fmt.Printf("    ARREMATANTE: %s (%s) por R$ %.2f\n", it.Lider, it.LiderIp, it.LanceAtual)
		case it.Lider == "":
			fmt.Printf("    mínimo R$ %.2f | sem lances\n", it.PrecoMinimo)
		default:
			fmt.Printf("    mínimo R$ %.2f | lance atual R$ %.2f (%s)\n", it.PrecoMinimo, it.LanceAtual, it.Lider)
		}
	}
	return r
}

func lance(c pb.LeilaoClient, nome string) {
	if r := listar(c); r == nil || r.LeilaoEncerrado || len(r.Itens) == 0 {
		return
	}
	id, err := strconv.Atoi(ler("\nID do item: "))
	if err != nil {
		fmt.Println("ID inválido")
		return
	}
	v, err := lerNumero("Valor do lance (R$): ")
	if err != nil {
		fmt.Println("valor inválido")
		return
	}
	cx, cancel := ctx()
	defer cancel()
	resp, err := c.RegistrarLance(cx, &pb.RegistrarLanceRequest{ClienteNome: nome, ItemId: int32(id), Valor: v})
	if err != nil {
		mostrarErro(err)
		if status.Code(err) == codes.FailedPrecondition {
			listar(c) // leilão encerrado: mostra os arrematantes
		}
		return
	}
	fmt.Printf("✓ %s (lance atual R$ %.2f)\n", resp.Mensagem, resp.LanceAtual)
}

func cadastrar(c pb.LeilaoClient) {
	nome := ler("Nome do item: ")
	desc := ler("Descrição: ")
	min, err := lerNumero("Preço mínimo (R$): ")
	if err != nil {
		fmt.Println("valor inválido")
		return
	}
	cx, cancel := ctx()
	defer cancel()
	r, err := c.CadastrarItem(cx, &pb.CadastrarItemRequest{Nome: nome, Descricao: desc, PrecoMinimo: min})
	if err != nil {
		mostrarErro(err)
		return
	}
	fmt.Printf("✓ item cadastrado com ID %d\n", r.ItemId)
}

func main() {
	addr := flag.String("addr", "localhost:50051", "endereço do servidor")
	nome := flag.String("nome", "", "nome do cliente")
	flag.Parse()

	if *nome == "" {
		*nome = ler("Seu nome: ")
	}
	conn, err := grpc.NewClient(*addr, grpc.WithTransportCredentials(insecure.NewCredentials()))
	if err != nil {
		log.Fatalf("falha ao conectar: %v", err)
	}
	defer conn.Close()
	c := pb.NewLeilaoClient(conn)

	for {
		fmt.Printf("\n[%s] 1) Listar itens  2) Dar lance  3) Cadastrar item  4) Resultado final  0) Sair\n", *nome)
		switch ler("Opção: ") {
		case "1":
			listar(c)
		case "2":
			lance(c, *nome)
		case "3":
			cadastrar(c)
		case "4":
			cx, cancel := ctx()
			if _, err := c.ObterResultado(cx, &pb.ObterResultadoRequest{}); err != nil {
				mostrarErro(err)
			} else {
				listar(c)
			}
			cancel()
		case "0":
			return
		default:
			fmt.Println("opção inválida")
		}
	}
}
