package processo

import (
	"context"
	"errors"
	"strings"
	"testing"

	"github.com/jackc/pgx/v5/pgtype"

	"github.com/Crud-Make/nm2/back/internal/plataforma/ia/iateste"
)

// Spec 055-B sem banco: protocolo lido pela IA falsa, com a blindagem do NM ONE.

const textoDoProtocolo = "Comprovante de protocolo PJe. Processo 0001234-56.2024.8.05.0001, protocolado em 03/11/2026."

func TestLerProtocoloSemTextoNaoChamaIA(t *testing.T) {
	a, f, _ := assistenteFalso(true, false, iateste.Texto("{}"))
	_, err := a.LerProtocolo(context.Background(), pgtype.UUID{}, "  curto  ", "")
	if !errors.Is(err, ErrSemTexto) {
		t.Fatalf("erro = %v, quer ErrSemTexto", err)
	}
	if len(f.Pedidos()) != 0 {
		t.Error("a IA foi chamada com texto curto")
	}
}

func TestLerProtocoloSemChave(t *testing.T) {
	a, _, _ := assistenteFalso(false, false, iateste.Texto("{}"))
	_, err := a.LerProtocolo(context.Background(), pgtype.UUID{}, textoDoProtocolo, "p.pdf")
	if e, ok := errors.AsType[*ErroIA](err); !ok || e.Motivo != MotivoSemChave {
		t.Fatalf("erro = %v, quer sem_chave", err)
	}
}

func TestLerProtocoloRespostaInvalida(t *testing.T) {
	a, _, _ := assistenteFalso(true, false, iateste.Texto("não sei ler"))
	_, err := a.LerProtocolo(context.Background(), pgtype.UUID{}, textoDoProtocolo, "p.pdf")
	if e, ok := errors.AsType[*ErroIA](err); !ok || e.Motivo != MotivoRespostaInvalida {
		t.Fatalf("erro = %v, quer resposta_invalida", err)
	}
}

func TestLerProtocoloBlindagem(t *testing.T) {
	resposta := `{"numero_processo":"0001234-56.2024.8.05.0001","autor":"Fulano","reu":null,
		"data_protocolo":"2026-13-45","providencias":[" Contestar ",""],"confianca":"total"}`
	a, f, _ := assistenteFalso(true, false, iateste.Texto(resposta))
	l, err := a.LerProtocolo(context.Background(), pgtype.UUID{}, textoDoProtocolo, "")
	if err != nil {
		t.Fatal(err)
	}
	if l.DataProtocolo != nil || l.Confianca != "baixa" || len(l.Providencias) != 1 || l.Providencias[0] != "Contestar" {
		t.Errorf("blindagem falhou: %+v", l)
	}
	if l.ParteContraria == nil || *l.ParteContraria != "Fulano" {
		t.Errorf("sem réu, a parte contrária é o autor: %+v", l.ParteContraria)
	}
	if ctx := f.Pedidos()[0].Mensagens[0].Texto; !strings.Contains(ctx, "comprovante.pdf") || !strings.Contains(ctx, "0001234") {
		t.Errorf("contexto sem nome padrão ou texto: %q", ctx)
	}
}
