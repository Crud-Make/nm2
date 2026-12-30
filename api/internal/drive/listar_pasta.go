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
	"github.com/jackc/pgx/v5/pgxpool"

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
	Raiz   string   `json:"r"` // a pasta pedida, conferida de novo a cada bloco
	Nome   string   `json:"n"`
	Fila   []noFila `json:"f"`
	Pagina string   `json:"p,omitempty"`
	Conta  int      `json:"k,omitempty"`
}

// ListarPasta devolve um bloco de ~200 itens da pasta e das subpastas, direto do Google (segue atalhos), com o
// estado na base de cada arquivo; o arquivo de fonte que quem pede não vê fica fora (marcas conhecimento.ComDirecao/
// ComAreas no ctx). cursor vazio começa; o devolvido continua. Pasta fora das permitidas é ErrForaDasPermitidas.
func (m *Modulo) ListarPasta(ctx context.Context, tenant pgtype.UUID, pastaID, cursor string) (Listagem, error) {
	ctx, cancel := context.WithTimeout(ctx, listaTempo)
	defer cancel()
	p, err := m.sessaoGoogle(ctx, tenant)
	if err != nil {
		return Listagem{}, err
	}
	e, err := m.comecar(ctx, tenant, p, pastaID, cursor)
	if err != nil {
		return Listagem{}, err
	}
	if err := m.conferirPermitida(ctx, tenant, p.Pai, e.Raiz); err != nil {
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
	if l.Itens, err = m.marcarNaBase(ctx, tenant, l.Itens); err != nil {
		return Listagem{}, err
	}
	if len(e.Fila) > 0 {
		if l.Cursor, err = m.fecharCursor(tenant, e); err != nil {
			return Listagem{}, err
		}
	}
	return l, nil
}

// donoDoCursor prende o cursor ao escritório e ao uso: nada mais cifrado com a mesma chave serve de cursor.
func donoDoCursor(tenant pgtype.UUID) []byte { return append(tenant.Bytes[:], "drive.cursor"...) }

// fecharCursor cifra o cursor: ele passa pelo modelo, que não pode trocar as pastas da fila.
func (m *Modulo) fecharCursor(tenant pgtype.UUID, e estadoLista) (string, error) {
	b, err := json.Marshal(e)
	if err != nil {
		return "", fmt.Errorf("montar cursor da listagem: %w", err)
	}
	if b, err = m.cifra.Cifrar(b, donoDoCursor(tenant)); err != nil {
		return "", fmt.Errorf("cifrar cursor da listagem: %w", err)
	}
	return base64.RawURLEncoding.EncodeToString(b), nil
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

// marcarNaBase preenche fonte e motivo do pulo pelo que o importador já gravou, numa consulta só, e tira o arquivo cuja
// fonte quem pede não vê.
func (m *Modulo) marcarNaBase(ctx context.Context, tenant pgtype.UUID, itens []ItemPasta) ([]ItemPasta, error) {
	ids := make([]string, 0, len(itens))
	for _, it := range itens {
		if !it.Pasta {
			ids = append(ids, it.ID)
		}
	}
	if len(ids) == 0 {
		return itens, nil
	}
	marcas, err := lerMarcas(ctx, m.pool, tenant, ids)
	if err != nil {
		return nil, err
	}
	visiveis := make([]ItemPasta, 0, len(itens))
	for _, it := range itens {
		if mc, ok := marcas[it.ID]; ok {
			if !mc.visivel {
				continue
			}
			it.FonteID = mc.fonte
			if mc.motivo != "" {
				it.Pulado = mc.motivo
			}
		}
		visiveis = append(visiveis, it)
	}
	return visiveis, nil
}

// marca é o que a base sabe de um arquivo do Drive.
type marca struct {
	fonte, motivo string
	visivel       bool
}

func lerMarcas(ctx context.Context, pool *pgxpool.Pool, tenant pgtype.UUID, ids []string) (map[string]marca, error) {
	v, err := visaoDasMarcas(ctx, pool, tenant)
	if err != nil {
		return nil, err
	}
	rows, err := pool.Query(ctx, `SELECT a.arquivo_id, coalesce(a.fonte_id::text, ''), coalesce(a.motivo, ''), f.id IS NULL OR `+sqlVisivel+`
		FROM drive_arquivos a LEFT JOIN fontes_conhecimento f ON f.tenant_id = a.tenant_id AND f.id = a.fonte_id
		WHERE a.tenant_id = $1 AND a.arquivo_id = ANY($2)`, tenant, ids, v.direcao, v.areas, v.travados.Clientes)
	if err != nil {
		return nil, fmt.Errorf("arquivos do drive na base: %w", err)
	}
	defer rows.Close()
	marcas := map[string]marca{}
	for rows.Next() {
		var id string
		var mc marca
		if err := rows.Scan(&id, &mc.fonte, &mc.motivo, &mc.visivel); err != nil {
			return nil, fmt.Errorf("ler arquivo do drive na base: %w", err)
		}
		marcas[id] = mc
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("arquivos do drive na base: %w", err)
	}
	return marcas, nil
}

// comecar lê o cursor ou, sem ele, abre a pasta pedida.
func (m *Modulo) comecar(ctx context.Context, tenant pgtype.UUID, p *gdrive.Pasta, pastaID, cursor string) (estadoLista, error) {
	var e estadoLista
	if cursor != "" {
		b, err := base64.RawURLEncoding.DecodeString(cursor)
		if err == nil {
			b, err = m.cifra.Decifrar(b, donoDoCursor(tenant))
		}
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
	return estadoLista{Raiz: pastaID, Nome: nome, Fila: []noFila{{ID: pastaID}}}, nil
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
