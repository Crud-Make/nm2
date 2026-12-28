package chat

import (
	"context"
	"errors"
	"fmt"
	"io"
	"net/http"
	"path"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"

	"github.com/Crud-Make/nm2/api/internal/chat/internal/db"
	"github.com/Crud-Make/nm2/api/internal/midia"
	"github.com/Crud-Make/nm2/api/internal/plataforma/eventos"
	"github.com/Crud-Make/nm2/api/internal/plataforma/limite"
	"github.com/Crud-Make/nm2/api/internal/plataforma/rota"
	"github.com/Crud-Make/nm2/api/internal/plataforma/sessao"
)

// Arquivo e áudio na mensagem (spec 041, item 12): o arquivo fica no midia (decisão 008), os metadados em chat_anexos.

// ArquivosDoAnexo é o que o anexo usa da mídia: gravar aos pedaços, guardar, servir e converter a gravação; o
// *midia.Modulo cumpre.
type ArquivosDoAnexo interface {
	Arquivos
	GravarParcial(tenant pgtype.UUID, conteudo io.Reader, maximo int64) (*midia.Parcial, error)
	GuardarParcial(ctx context.Context, tx pgx.Tx, tenant pgtype.UUID, p *midia.Parcial, mime, nome string) (pgtype.UUID, error)
	ConverterVoz(ctx context.Context, tenant pgtype.UUID, gravacao *midia.Parcial) (*midia.Parcial, string, error)
}

// Limites do anexo (x-limites do contrato): 200 MB de arquivo, mais as partes do multipart; áudio até 10 minutos.
const (
	anexoMaximo   = 200 << 20
	corpoMaxAnexo = anexoMaximo + 64<<10
	duracaoMaxima = 600
	nomeMaximo    = 200
)

// NovoAnexo é o arquivo enviado com o texto opcional; Duracao presente diz que é áudio gravado no navegador.
// O arquivo já está no disco; quem o recebeu fecha.
type NovoAnexo struct {
	NovaMensagem
	Arquivo *midia.Parcial
	Nome    string
	Duracao *int32
}

type anexoPronto struct {
	arquivo          *midia.Parcial
	mime, nome, tipo string
	duracao          pgtype.Int4
}

// RotasAnexo entrega enviar e baixar anexo, com sessão, papel e o limite por sessão do contrato.
// ouvido transcreve o áudio da conversa com o agente (spec 063).
func RotasAnexo(v sessao.Validador, b Transacional, nomes Nomes, arq ArquivosDoAnexo, ouvido Ouvido) []rota.Rota {
	proteger := func(porMinuto int, h http.HandlerFunc) http.HandlerFunc {
		return sessao.Proteger(v, sessao.Atendente, limite.Novo(porMinuto, time.Minute), h)
	}
	return []rota.Rota{
		{Metodo: http.MethodPost, Caminho: "/v1/chat/conversas/{id}/mensagens/anexo", Handler: limitarCorpo(corpoMaxAnexo, proteger(10, anexarHTTP(b, nomes, arq, ouvido)))},
		{Metodo: http.MethodGet, Caminho: "/v1/chat/anexos/{id}", Handler: proteger(120, baixarAnexoHTTP(b, arq))},
	}
}

// Anexar converte o áudio antes da transação, grava mensagem, arquivo e anexo juntos e avisa no SSE.
// Se a transação falhar, o arquivo sai do disco; repetir o idCliente devolve a mensagem já gravada, sem anexo novo.
// Na conversa do agente o áudio é transcrito fora da transação e vira a pergunta (spec 063).
func Anexar(ctx context.Context, b Transacional, nomes Nomes, arq ArquivosDoAnexo, ouvido Ouvido, quem sessao.Identidade, conversa pgtype.UUID, n NovoAnexo) (Mensagem, bool, error) {
	pronto, err := prepararAnexo(ctx, arq, quem.TenantID, n)
	if err != nil {
		return Mensagem{}, false, err
	}
	defer pronto.arquivo.Fechar()
	pr, err := paraGravar(ctx, b, nomes, quem, conversa, n.NovaMensagem, pronto.tipo)
	if err != nil {
		return Mensagem{}, false, err
	}
	// na conversa do agente, arquivo que não é gravação só entra quando há memória para guardá-lo
	if _, temMemoria := ouvido.(Memoria); pr.agente && pronto.tipo == "arquivo" && !temMemoria {
		return Mensagem{}, false, errSoTexto
	}
	var escuta Escuta
	if pr.agente {
		if escuta, err = ouvirSeNovo(ctx, b, ouvido, quem, &pr, pronto); err != nil {
			return Mensagem{}, false, err
		}
	}
	var gravada db.GravarMensagemRow
	var midiaID pgtype.UUID
	err = eventos.EmTransacao(ctx, b, func(tx pgx.Tx) error {
		var err error
		if gravada, err = gravar(ctx, db.New(tx), pr.p); err != nil || !gravada.Criada {
			return err
		}
		if midiaID, err = guardarAnexo(ctx, tx, arq, quem.TenantID, gravada.ID, pronto); err != nil || !pr.agente {
			return err
		}
		return depoisDoAudio(ctx, tx, quem, conversa, gravada.ID, n.PastaClienteID, escuta)
	})
	if err != nil {
		removerArquivo(ctx, arq, quem.TenantID, midiaID)
		return Mensagem{}, false, err
	}
	m, err := lerEnviada(ctx, b, quem, conversa, gravada, pr.autor, pronto.tipo)
	if err != nil {
		return Mensagem{}, false, err
	}
	anexos, err := anexosDe(ctx, b, quem.TenantID, []pgtype.UUID{gravada.ID})
	m.Anexos = append(m.Anexos, anexos[gravada.ID]...)
	return m, gravada.Criada, err
}

// guardarAnexo grava o arquivo no midia e a linha em chat_anexos, na transação da mensagem.
func guardarAnexo(ctx context.Context, tx pgx.Tx, arq ArquivosDoAnexo, tenant, mensagem pgtype.UUID, a anexoPronto) (pgtype.UUID, error) {
	id, err := arq.GuardarParcial(ctx, tx, tenant, a.arquivo, a.mime, a.nome)
	if err != nil {
		return pgtype.UUID{}, fmt.Errorf("guardar anexo: %w", err)
	}
	err = db.New(tx).GravarAnexo(ctx, db.GravarAnexoParams{TenantID: tenant, MensagemID: mensagem, Caminho: id.String(), NomeArquivo: a.nome,
		Mime: a.mime, Tamanho: a.arquivo.Tamanho, DuracaoSegundos: a.duracao, Sha256: a.arquivo.Soma})
	return id, embrulhar("gravar anexo", err)
}

// prepararAnexo detecta o tipo real e, no áudio, confere a duração e converte para m4a, fora de qualquer transação.
func prepararAnexo(ctx context.Context, arq ArquivosDoAnexo, tenant pgtype.UUID, n NovoAnexo) (anexoPronto, error) {
	if n.Arquivo.Tamanho == 0 {
		return anexoPronto{}, &ErrRegra{"Envie o arquivo"}
	}
	a := anexoPronto{arquivo: n.Arquivo, mime: n.Arquivo.Mime(n.Nome), nome: nomeDoArquivo(n.Nome), tipo: "arquivo"}
	if n.Duracao == nil {
		return a, nil
	}
	if *n.Duracao < 0 || *n.Duracao > duracaoMaxima {
		return anexoPronto{}, &ErrRegra{"Áudio vai até 10 minutos"}
	}
	if !midia.EhGravacao(a.mime) {
		return anexoPronto{}, &ErrRegra{"O áudio precisa ser uma gravação"}
	}
	convertido, mime, err := arq.ConverterVoz(ctx, tenant, n.Arquivo)
	if errors.Is(err, midia.ErrConversao) {
		return anexoPronto{}, &ErrRegra{"Não deu para ler o áudio"}
	}
	if err != nil {
		return anexoPronto{}, fmt.Errorf("converter áudio: %w", err)
	}
	return anexoPronto{arquivo: convertido, mime: mime, nome: "audio.m4a", tipo: "audio", duracao: pgtype.Int4{Int32: *n.Duracao, Valid: true}}, nil
}

// nomeDoArquivo tira a pasta e os caracteres de controle e corta em 200 caracteres; vazio vira "arquivo".
func nomeDoArquivo(nome string) string {
	nome = strings.Map(func(r rune) rune {
		if r < 0x20 || r == 0x7f {
			return -1
		}
		return r
	}, path.Base(strings.ReplaceAll(nome, "\\", "/")))
	nome = strings.TrimSpace(nome)
	if nome == "" || nome == "." || nome == "/" {
		return "arquivo"
	}
	if utf8.RuneCountInString(nome) > nomeMaximo {
		nome = string([]rune(nome)[:nomeMaximo])
	}
	return nome
}
