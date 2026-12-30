package controladoria

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"strings"
	"unicode/utf8"

	"github.com/jackc/pgx/v5/pgtype"

	"github.com/Crud-Make/nm2/api/internal/agente/equipe"
	"github.com/Crud-Make/nm2/api/internal/plataforma/datajud"
	"github.com/Crud-Make/nm2/api/internal/plataforma/ia"
	"github.com/Crud-Make/nm2/api/internal/plataforma/sessao"
)

// rodada é o estado de um LancarDocumento: as pastas que as ferramentas devolveram e onde o documento ficou.
type rodada struct {
	*Agente
	quem     sessao.Identidade
	doc      Documento
	vistas   map[pgtype.UUID]bool
	homonimo map[pgtype.UUID]bool
	usada    pgtype.UUID // última pasta não homônima
	cnj      string
	guardou  bool
	// comHistorico diz que a leitura do que há na pasta foi oferecida nesta rodada.
	comHistorico bool
	// semPadrao é a busca que só achou pasta arquivada ou de nome parecido: o documento é desse cliente, não vai para a padrão.
	semPadrao bool
}

// entrada junta os campos de todas as ferramentas; cada uma usa só os do seu esquema.
type entrada struct {
	Termo, Nome, CPF, PastaID, Tipo, Texto, CNJ, NumeroCnj, Campo, Valor, Q, FonteID, ProcessoID string
	FonteCerta, Desvincular                                                                      bool
}

func (r *rodada) chamar(ctx context.Context, c ia.Chamada) ia.Resultado {
	var e entrada
	if json.Unmarshal(c.Entrada, &e) != nil {
		return r.recusar(ctx, c, "Entrada fora do esquema.")
	}
	switch c.Nome {
	case BuscarPasta.Nome:
		return r.buscarPasta(ctx, c, e)
	case CriarPasta.Nome:
		return r.criarPasta(ctx, c, e)
	case ConsultarProcessoDatajud.Nome:
		if r.datajud != nil {
			return r.consultarDatajud(ctx, c, e)
		}
	}
	id, ok := r.usarPasta(e)
	if !ok {
		return r.recusar(ctx, c, "Use o id de uma pasta que buscar_pasta ou criar_pasta devolveu.")
	}
	return r.chamarNaPasta(ctx, c, id, e)
}

// chamarNaPasta despacha as ferramentas que agem numa pasta já conferida por usarPasta.
func (r *rodada) chamarNaPasta(ctx context.Context, c ia.Chamada, id pgtype.UUID, e entrada) ia.Resultado {
	switch c.Nome {
	case GuardarDocumentoNaPasta.Nome:
		return r.guardarDocumento(ctx, c, id, e)
	case AtualizarCadastroCliente.Nome:
		e.CNJ = "" // cnj vazio é o cadastro, não o processo
		return r.editarCampo(ctx, c, id, e)
	case AtualizarProcesso.Nome:
		return r.editarCampo(ctx, c, id, e)
	case BuscarAcervoParaPasta.Nome:
		fontes, temMais, err := r.porta.BuscarAcervo(ctx, r.quem, id, e.Q)
		return r.devolverLido(ctx, c, "acervo", acervoDaPasta{fontes, temMais, id}, err, "Não consegui buscar no acervo agora.")
	case VincularAcervoAPasta.Nome:
		return r.vincularAcervo(ctx, c, id, e)
	case RegistrarPendencia.Nome:
		return r.registrarPendencia(ctx, c, id, e)
	}
	return equipe.Recusar(ctx, equipe.Desconhecida, r.quem.TenantID, "Ferramenta desconhecida.")
}

// usarPasta só aceita pasta vista nesta rodada; a não homônima passa a ser a candidata da gravação automática.
func (r *rodada) usarPasta(e entrada) (pgtype.UUID, bool) {
	var id pgtype.UUID
	if id.Scan(e.PastaID) != nil || !r.vistas[id] {
		return pgtype.UUID{}, false
	}
	if !r.homonimo[id] {
		r.usada = id
	}
	if e.CNJ != "" {
		r.cnj = e.CNJ
	}
	return id, true
}

func (r *rodada) buscarPasta(ctx context.Context, c ia.Chamada, e entrada) ia.Resultado {
	if utf8.RuneCountInString(strings.TrimSpace(e.Termo)) < 2 {
		return r.recusar(ctx, c, "Informe nome, CPF ou CNJ.")
	}
	a, err := r.porta.BuscarPasta(ctx, r.quem.TenantID, e.Termo)
	for _, x := range a.Pastas {
		r.vistas[x.ID] = true
		r.homonimo[x.ID] = len(a.Pastas) > 1
	}
	if len(a.Pastas) == 1 {
		r.usada = a.Pastas[0].ID
	}
	if r.comHistorico && len(a.Pastas)+len(a.Arquivadas) > 0 {
		a.SoAPasta = soAPasta
	}
	r.semPadrao = r.semPadrao || len(a.Arquivadas)+len(a.Parecidas) > 0
	return r.devolverLido(ctx, c, "pastas dos clientes", a, err, "Não consegui buscar a pasta agora; diga isso à pessoa.")
}

func (r *rodada) criarPasta(ctx context.Context, c ia.Chamada, e entrada) ia.Resultado {
	if utf8.RuneCountInString(strings.TrimSpace(e.Nome)) < 2 {
		return r.recusar(ctx, c, "Informe o nome do cliente.")
	}
	id, err := equipe.UmaVez(ctx, c, func() (pgtype.UUID, error) { return r.porta.CriarPasta(ctx, r.quem, e.Nome, e.CPF) })
	r.vistas[id] = err == nil
	if err == nil {
		r.usada = id
	}
	return r.devolver(ctx, c, map[string]string{"pastaId": id.String()}, err, "Não consegui criar a pasta agora.")
}

func (r *rodada) consultarDatajud(ctx context.Context, c ia.Chamada, e entrada) ia.Resultado {
	proc, err := r.datajud.Consultar(ctx, e.NumeroCnj, 10)
	switch {
	case errors.Is(err, datajud.ErrNumeroInvalido), errors.Is(err, datajud.ErrSemTribunal):
		return r.recusar(ctx, c, "Número CNJ inválido ou de tribunal fora do DataJud.")
	case errors.Is(err, datajud.ErrNaoEncontrado):
		return r.recusar(ctx, c, "Processo não encontrado no DataJud (pode ser sigiloso ou ainda não indexado).")
	}
	return r.devolverLido(ctx, c, "DataJud", proc, err, "O DataJud não respondeu agora; diga isso à pessoa.")
}

func (r *rodada) guardarDocumento(ctx context.Context, c ia.Chamada, id pgtype.UUID, e entrada) ia.Resultado {
	if len(r.doc.Dados) == 0 || r.homonimo[id] {
		return r.recusar(ctx, c, "Sem documento, ou a pasta é de homônimo; pergunte à pessoa qual é.")
	}
	_, err := equipe.UmaVez(ctx, c, func() (bool, error) {
		return true, r.porta.GuardarDocumento(ctx, r.quem, id, e.CNJ, r.doc.Nome, r.doc.Dados)
	})
	r.guardou = r.guardou || err == nil
	return r.devolver(ctx, c, map[string]string{"link": link(id)}, err, "Não consegui guardar o documento.")
}

func (r *rodada) editarCampo(ctx context.Context, c ia.Chamada, id pgtype.UUID, e entrada) ia.Resultado {
	res, err := equipe.UmaVez(ctx, c, func() (string, error) {
		return r.porta.EditarCampo(ctx, r.quem, id, e.CNJ, e.Campo, e.Valor, e.FonteCerta && !r.homonimo[id])
	})
	return r.devolver(ctx, c, map[string]string{"resultado": res, "link": link(id)}, err, "Não consegui corrigir: campo ou processo inválido para esta pasta.")
}

func (r *rodada) vincularAcervo(ctx context.Context, c ia.Chamada, id pgtype.UUID, e entrada) ia.Resultado {
	var fonte, proc pgtype.UUID
	if fonte.Scan(e.FonteID) != nil || (e.ProcessoID != "" && proc.Scan(e.ProcessoID) != nil) {
		return r.recusar(ctx, c, "Use o id de um arquivo que buscar_acervo_para_pasta devolveu.")
	}
	_, err := equipe.UmaVez(ctx, c, func() (bool, error) {
		return true, r.porta.VincularAcervo(ctx, r.quem, id, fonte, proc, e.Desvincular)
	})
	if errors.Is(err, ErrProcessamentoTravado) {
		return r.recusar(ctx, c, avisoTravado)
	}
	return r.devolver(ctx, c, map[string]string{"link": link(id)}, err, "Não consegui vincular: arquivo de outra pasta ou processo de outro cliente.")
}

func (r *rodada) registrarPendencia(ctx context.Context, c ia.Chamada, id pgtype.UUID, e entrada) ia.Resultado {
	_, err := equipe.UmaVez(ctx, c, func() (bool, error) {
		return true, r.porta.RegistrarPendencia(ctx, r.quem, id, e.Tipo, e.Texto)
	})
	return r.devolver(ctx, c, map[string]string{"link": link(id)}, err, "Não consegui registrar a pendência.")
}

// guardarSozinho grava o documento que o modelo não guardou: na pasta usada, senão na padrão (a aberta na tela).
func (r *rodada) guardarSozinho(ctx context.Context, padrao pgtype.UUID) (pgtype.UUID, error) {
	id := r.usada
	if !id.Valid && !r.semPadrao {
		id = padrao
	}
	if !id.Valid {
		return id, nil
	}
	const nome = "guardar_documento_automatico"
	if !equipe.Permite(ctx, nome, equipe.NivelExecutivo) { // spec 092: acima do teto não grava
		equipe.Negar(ctx, nome, equipe.MotivoNivelBloqueado, nil)
		return pgtype.UUID{}, nil
	}
	c := ia.Chamada{Nome: nome, Entrada: json.RawMessage(fmt.Sprintf("[%q,%q,%q]", id.String(), r.cnj, r.doc.Nome))}
	if _, err := equipe.UmaVez(ctx, c, func() (bool, error) {
		return true, r.porta.GuardarDocumento(ctx, r.quem, id, r.cnj, r.doc.Nome, r.doc.Dados)
	}); err != nil {
		return pgtype.UUID{}, fmt.Errorf("guardar documento na pasta: %w", err)
	}
	return id, nil
}

func (r *rodada) recusar(ctx context.Context, c ia.Chamada, frase string) ia.Resultado {
	return equipe.Recusar(ctx, c.Nome, r.quem.TenantID, frase)
}

func (r *rodada) devolver(ctx context.Context, c ia.Chamada, v any, err error, frase string) ia.Resultado {
	return equipe.Devolver(ctx, c.Nome, r.quem.TenantID, v, err, frase)
}

// devolverLido é o devolver do que foi lido: nome de cliente, arquivo e movimentação são texto de fora.
func (r *rodada) devolverLido(ctx context.Context, c ia.Chamada, origem string, v any, err error, frase string) ia.Resultado {
	return equipe.DevolverConteudo(ctx, c.Nome, r.quem.TenantID, origem, v, err, frase)
}

func link(id pgtype.UUID) string { return "/controladoria/" + id.String() }
