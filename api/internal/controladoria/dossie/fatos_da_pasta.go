package dossie

import (
	"context"
	"encoding/json"
	"fmt"

	"github.com/Crud-Make/nm2/api/internal/controladoria/internal/db"
	"github.com/Crud-Make/nm2/api/internal/tarefa/docliente"
)

// mudancas são as ações do histórico da pasta que se explicam sem o antes e o depois.
var mudancas = map[string]string{
	"pasta_criada":             "Pasta criada",
	"acervo_vinculado":         "Fonte do acervo ligada à pasta",
	"acervo_desvinculado":      "Fonte do acervo desligada da pasta",
	"documento_movido":         "Documento ligado a um processo",
	"processamento_travado":    "Processamento dos arquivos travado",
	"processamento_autorizado": "Processamento dos arquivos autorizado",
}

var eventos = map[string]string{"status": "Situação da pasta", "responsavel": "Advogado da pasta", "urgencia": "Urgência da pasta"}

func (l *leitor) fatosDaPasta(ctx context.Context) error {
	nasTarefas, err := docliente.MidiasDosAnexos(ctx, l.pool, l.quem, l.cliente)
	if err != nil {
		return err
	}
	linhas, err := db.New(l.pool).FatosDaPasta(ctx, db.FatosDaPastaParams{TenantID: l.quem.TenantID, ClienteID: l.cliente,
		NasTarefas: nasTarefas, Teto: l.h.pagina.teto(tetoDeFatos)})
	if err != nil {
		return fmt.Errorf("fatos da pasta: %w", err)
	}
	f := fonte{fatos: make([]fato, len(linhas))}
	for i, r := range linhas {
		f.total = int(r.Total)
		tipo, oQue := descrever(r)
		f.fatos[i] = fato{Fato{Quando: hora(r.Em.Time), Tipo: tipo, Quem: r.Quem, OQue: oQue, Link: linkDaPasta + l.cliente.String()},
			r.Em.Time, r.Providencia}
	}
	l.fontes[daPasta] = f
	return nil
}

func descrever(r db.FatosDaPastaRow) (tipo, oQue string) {
	switch {
	case r.Origem == "pendencia" && r.Providencia:
		return "pendência resolvida", seguro("Pendência resolvida: ", r.Para)
	case r.Origem == "pendencia": // o Desfazer de uma ação do Caco fecha a pendência sem ninguém a resolver
		return "mudança na pasta", seguro("Pendência fechada, sem autor registrado: ", r.Para)
	case r.Origem == "documento" && r.Acao == "importacao":
		return "documento recebido", seguro("Documento importado: ", r.Para)
	case r.Origem == "documento":
		return "documento recebido", seguro("Documento recebido: ", r.Para)
	case r.Origem == "barema":
		return "documento recebido", seguro("Documento marcado como recebido ("+curto(r.Acao)+"): ", r.Para)
	case r.Origem == "evento" && eventos[r.Acao] != "":
		return "mudança na pasta", seguro(eventos[r.Acao]+": ", legivel(ouNada(r.De))+" → "+legivel(ouNada(r.Para)))
	}
	return "mudança na pasta", mudancaDoHistorico(r)
}

// mudancaDoHistorico explica a ação gravada. O valor de um campo do cliente (telefone, CPF) não sai: basta qual mudou.
func mudancaDoHistorico(r db.FatosDaPastaRow) string {
	var antes, depois struct{ Alvo, Campo, Valor string }
	// o JSON varia com a ação e pode faltar: o que não casa fica vazio
	_ = json.Unmarshal([]byte(r.De), &antes)
	_ = json.Unmarshal([]byte(r.Para), &depois)
	texto, conhecida := mudancas[r.Acao]
	switch {
	case conhecida:
		return texto
	case r.Acao == "edicao_desfeita":
		return seguro("", "Edição do Caco desfeita no campo "+depois.Campo)
	case r.Acao == "campo_editado" && depois.Alvo == "processo":
		return seguro("Campo "+depois.Campo+" do processo: ", ouNada(antes.Valor)+" → "+depois.Valor)
	case r.Acao == "campo_editado":
		return seguro("", "Campo "+depois.Campo+" da pasta alterado")
	}
	return seguro("", legivel(r.Acao))
}

func ouNada(s string) string {
	if s == "" {
		return "(vazio)"
	}
	return s
}
