package historico

import (
	"context"
	"errors"
	"fmt"

	"github.com/jackc/pgx/v5/pgtype"

	"github.com/Crud-Make/nm2/api/internal/plataforma/sessao"
)

// Listar devolve uma página por chave, com a origem de cada item; cada página relê a permissão de agora e o cursor
// fica preso à fotografia, à consulta e ao escopo (spec 094, cenários 24 e 25). Não audita nem confere a chave.
func (m *Modulo) Listar(ctx context.Context, quem sessao.Identidade, c Consulta) (Pagina, error) {
	if err := validarConsulta(&c, true); err != nil {
		return Pagina{}, err
	}
	foto, err := lerUUID(c.FotografiaID)
	if err != nil {
		return Pagina{}, err
	}
	esc, err := m.lerEscopo(ctx, quem)
	if err != nil {
		return Pagina{}, err
	}
	agora := cursorDados{Base: c.Base, Ordenar: c.Ordenar, Escopo: esc.hash(quem.Papel),
		Consulta: hashPedido(c, c.Base, c.FotografiaID, c.Ordenar)}
	var pag Pagina
	var ultima *posicao
	if c.Base == BaseHistorico {
		pag, ultima, agora, err = m.listarHistorico(ctx, quem, c, foto, esc, agora)
	} else {
		pag, ultima, err = m.listarAtual(ctx, quem, c, esc, agora)
	}
	if err != nil {
		return Pagina{}, err
	}
	if ultima != nil {
		agora.Ultima = *ultima
		if pag.ProximoCursor, err = cifrarCursor(m.cifra, quem.TenantID, agora); err != nil {
			return Pagina{}, err
		}
	}
	return pag, nil
}

// posicaoDoCursor: sem cursor é o começo.
func (m *Modulo) posicaoDoCursor(quem sessao.Identidade, cursor string, agora cursorDados) (posicao, error) {
	if cursor == "" {
		return posicao{}, nil
	}
	return lerCursor(m.cifra, quem.TenantID, cursor, agora)
}

func (m *Modulo) listarAtual(ctx context.Context, quem sessao.Identidade, c Consulta, esc escopo,
	agora cursorDados) (Pagina, *posicao, error) {
	depois, err := m.posicaoDoCursor(quem, c.Cursor, agora)
	if err != nil {
		return Pagina{}, nil, err
	}
	linhas, err := m.carregarAtual(ctx, quem, esc)
	if err != nil {
		return Pagina{}, nil, err
	}
	return listarEmMemoria(c, linhas, agora.Escopo, depois)
}

// listarEmMemoria responde a base atual; nos testes, é o oráculo da lista histórica.
func listarEmMemoria(c Consulta, linhas []linhaConsulta, escopoHash string, depois posicao) (Pagina, *posicao, error) {
	fr, err := resolver(c.Filtros, permitidosDe(linhas))
	if err != nil {
		return Pagina{}, nil, err
	}
	sel := filtrar(linhas, fr, c.Ordenar)
	corte, ultima := pagina(sel, c.Ordenar, depois, c.Tamanho)
	pag := Pagina{Itens: make([]ItemRegistro, 0, len(corte)), Total: len(sel), Base: c.Base, Avisos: avisosDe(sel)}
	for _, l := range corte {
		pag.Itens = append(pag.Itens, l.item)
	}
	if c.Base == BaseAtual {
		pag.Avisos = append(pag.Avisos, avisoNaoReproduz)
	}
	norm := consultaNormalizada{Entidade: c.Entidade, Base: c.Base, Filtros: fr, Ordenar: c.Ordenar}
	pag.Assinatura = assinar("", "", norm, escopoHash, hashConteudo(corte), len(sel))
	return pag, ultima, nil
}

// listarHistorico lê na fotografia a página e o total; tarefa do NM e fontes do acervo vêm depois de fechar a leitura.
func (m *Modulo) listarHistorico(ctx context.Context, quem sessao.Identidade, c Consulta, foto pgtype.UUID, esc escopo,
	agora cursorDados) (Pagina, *posicao, cursorDados, error) {
	var pag Pagina
	var ultima *posicao
	err := m.naFotografia(ctx, quem.TenantID, foto, esc, func(l leitura) error {
		agora.Fotografia, agora.Versao = l.foto.ID.String(), l.versao
		depois, err := m.posicaoDoCursor(quem, c.Cursor, agora)
		if err != nil {
			return err
		}
		pag, ultima, err = l.pagina(ctx, c, depois, agora.Escopo)
		return err
	})
	if err != nil {
		return Pagina{}, nil, agora, err
	}
	if err := m.enriquecer(ctx, quem, esc, pag.Itens); err != nil {
		return Pagina{}, nil, agora, err
	}
	return pag, ultima, agora, nil
}

// pagina pede um item a mais para saber se há próxima página.
func (l leitura) pagina(ctx context.Context, c Consulta, depois posicao, escopoHash string) (Pagina, *posicao, error) {
	fr, err := l.resolverNoBanco(ctx, c.Filtros)
	if err != nil {
		return Pagina{}, nil, err
	}
	p := l.params(fr)
	conta, err := l.q.ContarRegistrosHistoricos(ctx, p)
	if err != nil {
		return Pagina{}, nil, fmt.Errorf("contar registros: %w", err)
	}
	if conta.Total != conta.Linhas {
		return Pagina{}, nil, errors.New("historico: contagem não confere com as linhas")
	}
	linhas, err := l.q.ListarRegistrosHistoricos(ctx, listarParams(p, c.Ordenar, depois, c.Tamanho+1))
	if err != nil {
		return Pagina{}, nil, fmt.Errorf("listar registros: %w", err)
	}
	pag := Pagina{Itens: make([]ItemRegistro, 0, c.Tamanho), Total: int(conta.Total), Base: BaseHistorico, Fotografia: resumo(l.foto, l.esc.admin)}
	corte := make([]linhaConsulta, 0, c.Tamanho)
	var ultima *posicao
	for k, r := range linhas {
		if k == c.Tamanho {
			ultima = &posicao{Chave: linhas[k-1].Chave, Linha: int(linhas[k-1].Linha)}
			break
		}
		pag.Itens = append(pag.Itens, itemDaLinha(r))
		corte = append(corte, linhaConsulta{item: itemDaLinha(r), conteudo: r.HashLinha})
	}
	if pag.Avisos, err = l.avisos(ctx, p); err != nil {
		return Pagina{}, nil, err
	}
	norm := consultaNormalizada{Entidade: c.Entidade, Base: BaseHistorico, Fotografia: l.foto.ID.String(), Filtros: fr, Ordenar: c.Ordenar}
	pag.Assinatura = assinar(l.foto.ID.String(), l.foto.Sha256, norm, escopoHash, hashConteudo(corte), pag.Total)
	return pag, ultima, nil
}
