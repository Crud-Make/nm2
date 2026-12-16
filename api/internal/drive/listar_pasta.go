package drive

import (
	"context"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"strconv"
	"time"

	"github.com/jackc/pgx/v5/pgtype"

	gdrive "github.com/Crud-Make/nm2/api/internal/plataforma/drive"
)

const (
	listaBloco = 200 // itens por resposta: a árvore inteira nunca fica em memória
	listaTempo = 2 * time.Minute
)

// ItemPasta é um arquivo ou subpasta da listagem.
type ItemPasta struct {
	Caminho    string     `json:"caminho"` // pasta onde está, a partir da pasta pedida
	Nome       string     `json:"nome"`
	Pasta      bool       `json:"pasta,omitempty"`
	Tipo       string     `json:"tipo,omitempty"`
	Tamanho    int64      `json:"tamanho,omitempty"`
	Modificado *time.Time `json:"modificadoEm,omitempty"`
	ID         string     `json:"id"`
	FonteID    string     `json:"fonteId,omitempty"` // já na base
	Pulado     string     `json:"motivoDoPulo,omitempty"`
}

// ContagemPasta é o total de itens de uma pasta já percorrida inteira.
type ContagemPasta struct {
	Caminho string `json:"caminho"`
	Itens   int    `json:"itens"`
}

// Listagem é um bloco da árvore; Cursor vazio = acabou.
type Listagem struct {
	Pasta     string          `json:"pasta"`
	Itens     []ItemPasta     `json:"itens"`
	Contagens []ContagemPasta `json:"pastasConcluidas,omitempty"`
	Cursor    string          `json:"cursor,omitempty"`
}

type noFila struct {
	ID      string `json:"i"`
	Caminho string `json:"c"`
}

// estadoLista é o que o cursor carrega: a fila de pastas por visitar, a página do Google e a contagem da pasta atual.
type estadoLista struct {
	Nome   string   `json:"n"`
	Fila   []noFila `json:"f"`
	Pagina string   `json:"p,omitempty"`
	Conta  int      `json:"k,omitempty"`
}

// ListarPasta devolve um bloco de ~200 itens da pasta e das subpastas, direto do Google (segue atalhos), com o
// estado na base de cada arquivo. cursor vazio começa; o devolvido continua.
func (m *Modulo) ListarPasta(ctx context.Context, tenant pgtype.UUID, pastaID, cursor string) (Listagem, error) {
	ctx, cancel := context.WithTimeout(ctx, listaTempo)
	defer cancel()
	p, err := m.sessaoGoogle(ctx, tenant)
	if err != nil {
		return Listagem{}, err
	}
	e, err := comecar(ctx, p, pastaID, cursor)
	if err != nil {
		return Listagem{}, err
	}
	l := Listagem{Pasta: e.Nome}
	for len(e.Fila) > 0 && len(l.Itens) < listaBloco {
		no := e.Fila[0]
		itens, prox, err := p.Filhos(ctx, no.ID, e.Pagina)
		if err != nil {
			return Listagem{}, fmt.Errorf("listar pasta do drive: %w", err)
		}
		l.Itens = append(l.Itens, e.anotar(ctx, p, no, itens)...)
		e.Pagina = prox
		if prox == "" {
			l.Contagens = append(l.Contagens, ContagemPasta{Caminho: juntar(no.Caminho, ""), Itens: e.Conta})
			e.Fila, e.Conta = e.Fila[1:], 0
		}
	}
	if err := m.marcarNaBase(ctx, tenant, l.Itens); err != nil {
		return Listagem{}, err
	}
	if len(e.Fila) > 0 {
		b, _ := json.Marshal(e)
		l.Cursor = base64.RawURLEncoding.EncodeToString(b)
	}
	return l, nil
}

// ErrCursor avisa que o cursor não é um devolvido por ListarPasta.
var ErrCursor = errors.New("drive: cursor da listagem inválido")

func juntar(caminho, nome string) string {
	switch {
	case caminho == "":
		return nome
	case nome == "":
		return caminho
	}
	return caminho + "/" + nome
}

// marcarNaBase preenche fonte e motivo do pulo pelo que o importador já gravou, numa consulta só.
func (m *Modulo) marcarNaBase(ctx context.Context, tenant pgtype.UUID, itens []ItemPasta) error {
	ids := make([]string, 0, len(itens))
	for _, it := range itens {
		if !it.Pasta {
			ids = append(ids, it.ID)
		}
	}
	if len(ids) == 0 {
		return nil
	}
	rows, err := m.pool.Query(ctx, `SELECT arquivo_id, coalesce(fonte_id::text, ''), coalesce(motivo, '')
		FROM drive_arquivos WHERE tenant_id = $1 AND arquivo_id = ANY($2)`, tenant, ids)
	if err != nil {
		return fmt.Errorf("arquivos do drive na base: %w", err)
	}
	defer rows.Close()
	type marca struct{ fonte, motivo string }
	marcas := map[string]marca{}
	for rows.Next() {
		var id string
		var mc marca
		if err := rows.Scan(&id, &mc.fonte, &mc.motivo); err != nil {
			return fmt.Errorf("ler arquivo do drive na base: %w", err)
		}
		marcas[id] = mc
	}
	if err := rows.Err(); err != nil {
		return fmt.Errorf("arquivos do drive na base: %w", err)
	}
	for i := range itens {
		if mc, ok := marcas[itens[i].ID]; ok {
			itens[i].FonteID = mc.fonte
			if mc.motivo != "" {
				itens[i].Pulado = mc.motivo
			}
		}
	}
	return nil
}

// comecar lê o cursor ou, sem ele, abre a pasta pedida.
func comecar(ctx context.Context, p *gdrive.Pasta, pastaID, cursor string) (estadoLista, error) {
	var e estadoLista
	if cursor != "" {
		b, err := base64.RawURLEncoding.DecodeString(cursor)
		if err != nil || json.Unmarshal(b, &e) != nil || len(e.Fila) == 0 {
			return e, ErrCursor
		}
		return e, nil
	}
	nome, err := p.NomeDaPasta(ctx, pastaID)
	if errors.Is(err, gdrive.ErrNaoEncontrado) || errors.Is(err, gdrive.ErrNaoEPasta) {
		return e, ErrSemAcesso
	}
	if err != nil {
		return e, fmt.Errorf("ler pasta do drive: %w", err)
	}
	return estadoLista{Nome: nome, Fila: []noFila{{ID: pastaID}}}, nil
}

// anotar converte uma página do Google em itens, seguindo atalhos e pondo as subpastas na fila.
func (e *estadoLista) anotar(ctx context.Context, p *gdrive.Pasta, no noFila, itens []gdrive.Arquivo) []ItemPasta {
	out := make([]ItemPasta, 0, len(itens))
	for _, a := range itens {
		if a.EAtalho() {
			var err error
			if a, err = seguirAtalho(ctx, p, a); err != nil {
				continue // alvo apagado ou sem acesso
			}
		}
		e.Conta++
		it := ItemPasta{Caminho: no.Caminho, Nome: a.Nome, ID: a.ID, Pasta: a.EPasta()}
		if it.Pasta {
			e.Fila = append(e.Fila, noFila{ID: a.ID, Caminho: juntar(no.Caminho, a.Nome)})
		} else {
			it.Tipo, it.Modificado = a.Mime, &a.ModificadoEm
			it.Tamanho, _ = strconv.ParseInt(a.Tamanho, 10, 64)
			if !a.Importavel() {
				it.Pulado = a.MotivoDoPulo()
			}
		}
		out = append(out, it)
	}
	return out
}
