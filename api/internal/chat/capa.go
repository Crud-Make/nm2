package chat

import (
	"context"
	"errors"
	"fmt"
	"io"
	"log/slog"
	"net/http"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"

	"github.com/Crud-Make/nm2/api/internal/chat/internal/db"
	"github.com/Crud-Make/nm2/api/internal/midia"
	"github.com/Crud-Make/nm2/api/internal/plataforma/eventos"
	"github.com/Crud-Make/nm2/api/internal/plataforma/limite"
	"github.com/Crud-Make/nm2/api/internal/plataforma/rota"
	"github.com/Crud-Make/nm2/api/internal/plataforma/sessao"
)

// Capa do grupo ou do canal (spec 041, itens 8 e 9). A imagem fica na mídia (decisão 008); aqui só o vínculo.

// Arquivos é o que a capa usa da mídia; o *midia.Modulo cumpre.
type Arquivos interface {
	GuardarAvulsa(ctx context.Context, tx pgx.Tx, tenant pgtype.UUID, dados []byte, mime, nome string) (pgtype.UUID, error)
	ApagarAvulsa(ctx context.Context, tx pgx.Tx, tenant, id pgtype.UUID) error
	RemoverArquivo(tenant, id pgtype.UUID) error
	ServirAvulsa(w http.ResponseWriter, r *http.Request, tenant, id pgtype.UUID, baixar bool)
}

// Limites da capa (x-limites do contrato): 3 MB de imagem, mais as partes do multipart.
const (
	capaMaxima    = 3 << 20
	corpoMaxCapa  = capaMaxima + 64<<10
	caminhoCapa   = "/v1/chat/conversas/{id}/capa"
	tituloSemCapa = "Conversa sem capa"
)

var mimesCapa = map[string]bool{"image/jpeg": true, "image/png": true}

// ErrCapaGrande vira 413: a imagem passou de 3 MB.
var ErrCapaGrande = errors.New("capa acima de 3 MB")

// RotasCapa entrega trocar e ver a capa, com sessão, papel e o limite por sessão do contrato.
func RotasCapa(v sessao.Validador, b Transacional, nomes Nomes, arq Arquivos) []rota.Rota {
	proteger := func(porMinuto int, h http.HandlerFunc) http.HandlerFunc {
		return sessao.Proteger(v, sessao.Atendente, limite.Novo(porMinuto, time.Minute), h)
	}
	return []rota.Rota{
		{Metodo: http.MethodPut, Caminho: caminhoCapa, Handler: limitarCorpo(corpoMaxCapa, proteger(30, trocarCapaHTTP(b, nomes, arq)))},
		{Metodo: http.MethodGet, Caminho: caminhoCapa, Handler: proteger(120, verCapaHTTP(b, arq))},
	}
}

// TrocarCapa grava a imagem nova e tira a velha na mesma transação, com o aviso chat.conversa (item 23).
// O arquivo novo sai do disco se a transação falhar; o velho, depois do commit.
func TrocarCapa(ctx context.Context, b Transacional, arq Arquivos, quem sessao.Identidade, conversa pgtype.UUID, dados []byte) error {
	if len(dados) > capaMaxima {
		return ErrCapaGrande
	}
	mime := midia.MimeDe(dados, "")
	if !mimesCapa[mime] {
		return &ErrRegra{"A capa precisa ser uma imagem jpeg ou png"}
	}
	var nova, velha pgtype.UUID
	err := eventos.EmTransacao(ctx, b, func(tx pgx.Tx) error {
		atual, err := capaDaConversa(ctx, tx, quem, conversa)
		if err != nil {
			return err
		}
		if atual.Tipo == "direta" || atual.Tipo == tipoAgente {
			return &ErrRegra{"Só grupo e canal têm capa"}
		}
		if nova, err = arq.GuardarAvulsa(ctx, tx, quem.TenantID, dados, mime, "capa"); err != nil {
			return fmt.Errorf("guardar capa: %w", err)
		}
		if velha, err = tirarVelha(ctx, tx, arq, quem.TenantID, atual.CapaMidia); err != nil {
			return err
		}
		q := db.New(tx)
		p := db.GravarCapaParams{CapaMidia: pgtype.Text{String: nova.String(), Valid: true}, TenantID: quem.TenantID, ID: conversa}
		if err := q.GravarCapa(ctx, p); err != nil {
			return fmt.Errorf("gravar capa: %w", err)
		}
		return embrulhar("avisar capa", q.Avisar(ctx, db.AvisarParams{TenantID: quem.TenantID, ConversaID: conversa, Tipo: avisoConversa}))
	})
	if err != nil {
		removerArquivo(ctx, arq, quem.TenantID, nova)
		return err
	}
	removerArquivo(ctx, arq, quem.TenantID, velha)
	return nil
}

// tirarVelha apaga a linha da capa anterior; o arquivo sai depois do commit. Sem capa anterior, nada.
func tirarVelha(ctx context.Context, tx pgx.Tx, arq Arquivos, tenant pgtype.UUID, capa pgtype.Text) (pgtype.UUID, error) {
	var velha pgtype.UUID
	if !capa.Valid || velha.Scan(capa.String) != nil {
		return pgtype.UUID{}, nil
	}
	err := arq.ApagarAvulsa(ctx, tx, tenant, velha)
	if errors.Is(err, midia.ErrMidiaNaoEncontrada) {
		return pgtype.UUID{}, nil
	}
	if err != nil {
		return pgtype.UUID{}, fmt.Errorf("apagar capa velha: %w", err)
	}
	return velha, nil
}

// removerArquivo tira o arquivo do disco; se falhar, sobra um arquivo sem linha, que ninguém alcança.
func removerArquivo(ctx context.Context, arq Arquivos, tenant, id pgtype.UUID) {
	if !id.Valid {
		return
	}
	if err := arq.RemoverArquivo(tenant, id); err != nil {
		slog.ErrorContext(ctx, "chat_capa_orfa", "tenant_id", tenant.String(), "midia_id", id.String(), "erro", err)
	}
}

// capaDaConversa devolve o tipo e a capa de uma conversa em que quem pediu participa; de fora, ErrNaoEncontrada.
func capaDaConversa(ctx context.Context, b Banco, quem sessao.Identidade, conversa pgtype.UUID) (db.CapaDaConversaRow, error) {
	c, err := db.New(b).CapaDaConversa(ctx, db.CapaDaConversaParams{UsuarioID: quem.UsuarioID, TenantID: quem.TenantID, ID: conversa})
	if errors.Is(err, pgx.ErrNoRows) {
		return c, ErrNaoEncontrada
	}
	if err != nil {
		return c, fmt.Errorf("capa da conversa: %w", err)
	}
	return c, nil
}

func trocarCapaHTTP(b Transacional, nomes Nomes, arq Arquivos) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		id, quem, ok := conversaDoCaminho(w, r, b)
		if !ok {
			return
		}
		dados, err := lerCapa(r)
		if _, grande := errors.AsType[*http.MaxBytesError](err); grande || errors.Is(err, ErrCapaGrande) {
			sessao.Problema(w, http.StatusRequestEntityTooLarge, errCorpoGrande.Error())
			return
		}
		if err != nil {
			sessao.Problema(w, http.StatusBadRequest, "Envie a imagem no campo arquivo")
			return
		}
		if err := TrocarCapa(r.Context(), b, arq, quem, id, dados); errors.Is(err, ErrCapaGrande) {
			sessao.Problema(w, http.StatusRequestEntityTooLarge, errCorpoGrande.Error())
			return
		} else if err != nil {
			falhar(w, r, "trocar capa", err)
			return
		}
		conversa, err := Ver(r.Context(), b, nomes, quem, id)
		if err != nil {
			falhar(w, r, "ver conversa", err)
			return
		}
		responder(w, http.StatusOK, conversa)
	}
}

// lerCapa lê o campo arquivo do multipart, até um byte além do limite para o caso de uso recusar.
func lerCapa(r *http.Request) ([]byte, error) {
	f, _, err := r.FormFile("arquivo")
	if err != nil {
		return nil, fmt.Errorf("ler capa: %w", err)
	}
	defer f.Close() //nolint:errcheck // só leitura
	dados, err := io.ReadAll(io.LimitReader(f, capaMaxima+1))
	if err != nil {
		return nil, fmt.Errorf("ler capa: %w", err)
	}
	if len(dados) == 0 {
		return nil, errors.New("capa vazia")
	}
	return dados, nil
}
