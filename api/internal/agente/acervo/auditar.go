package acervo

import (
	"context"
	"encoding/json"
	"errors"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/Crud-Make/nm2/api/internal/agente/equipe"
	"github.com/Crud-Make/nm2/api/internal/drive"
	"github.com/Crud-Make/nm2/api/internal/plataforma/ia"
	"github.com/Crud-Make/nm2/api/internal/plataforma/sessao"
)

// AuditarPastaDrive confere ao vivo quantos arquivos de uma pasta do Drive estão na base (spec 089).
var AuditarPastaDrive = ia.Ferramenta{
	Nivel:     1,
	Nome:      "auditar_pasta_drive",
	Descricao: "Audita ao vivo uma pasta do Google Drive com todas as subpastas contra o acervo: total no Drive, indexados, pendentes, falhas e não importados, a conta por subpasta de primeiro nível e até 200 problemas com caminho, motivo e link; só leitura",
	Esquema: json.RawMessage(`{"type":"object","additionalProperties":false,"required":["pasta"],"properties":{
		"pasta":{"type":"string","minLength":1,"maxLength":500,"description":"link ou id da pasta do Google Drive"}}}`),
}

// limiteAuditoria cabe no laço do chat (equipe.Timeout); pasta maior volta com parcial=true.
const limiteAuditoria = 60 * time.Second

func (a *Agente) chamarAuditoria(ctx context.Context, c ia.Chamada, p equipe.Pedido) (ia.Resultado, bool) {
	t := p.Quem.TenantID
	var e struct{ Pasta string }
	if json.Unmarshal(c.Entrada, &e) != nil || strings.TrimSpace(e.Pasta) == "" || utf8.RuneCountInString(e.Pasta) > 500 {
		return equipe.Recusar(ctx, c.Nome, t, "Informe o link ou o id da pasta do Drive."), false
	}
	if p.Quem.Papel != sessao.Admin { // a auditoria lista os arquivos da pasta e as fontes de toda área (spec 092, regra 1)
		equipe.Negar(ctx, c.Nome, equipe.MotivoSemAcesso, nil)
		return ia.Resultado{Conteudo: "Sem acesso: a auditoria de pasta do Drive é só da direção.", Erro: true}, false
	}
	ctx, cancelar := context.WithTimeout(ctx, limiteAuditoria)
	defer cancelar()
	r, err := a.leitor.AuditarPermitida(ctx, t, e.Pasta)
	frase := "Não consegui auditar a pasta agora; diga isso à pessoa."
	switch {
	case errors.Is(err, drive.ErrPastaInvalida):
		return equipe.Recusar(ctx, c.Nome, t, "Isso não é um link de pasta do Google Drive; peça o link da pasta."), false
	case errors.Is(err, drive.ErrForaDasPermitidas):
		return equipe.Recusar(ctx, c.Nome, t, "Essa pasta"+foraDasPastas), false
	case errors.Is(err, drive.ErrSemAcesso):
		frase = "A conta do Drive conectada não vê essa pasta: ela precisa ser compartilhada com a conta conectada."
	case errors.Is(err, drive.ErrDesconectado):
		frase = "O Google Drive não está conectado; o admin conecta em Conexões."
	}
	return equipe.DevolverConteudo(ctx, c.Nome, t, "auditoria da pasta do Drive", r, err, frase), err == nil
}
