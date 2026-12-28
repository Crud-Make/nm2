package acervo

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"log/slog"
	"strings"
	"sync"
	"time"

	"github.com/jackc/pgx/v5/pgtype"

	"github.com/Crud-Make/nm2/api/internal/agente/equipe"
	"github.com/Crud-Make/nm2/api/internal/drive"
	"github.com/Crud-Make/nm2/api/internal/plataforma/ia"
	"github.com/Crud-Make/nm2/api/internal/plataforma/sessao"
)

// ImportarPastaDrive importa para o acervo os arquivos de uma pasta do Drive conectado, em segundo plano.
var ImportarPastaDrive = ia.Ferramenta{
	Nivel:     3,
	Nome:      "importar_pasta_drive",
	Descricao: "Importa e inventaria para o acervo os arquivos de uma pasta do Google Drive pelo link ou id da pasta; roda em segundo plano e o resultado chega depois nesta conversa",
	Esquema: json.RawMessage(`{"type":"object","additionalProperties":false,"required":["pasta"],"properties":{
		"pasta":{"type":"string","minLength":1,"maxLength":500,"description":"link ou id da pasta do Google Drive"}}}`),
}

// limiteImportacao é o teto de uma importação de pasta em segundo plano.
const limiteImportacao = 10 * time.Minute

// ImportadorDePasta é a importação de pasta do módulo do Drive.
type ImportadorDePasta interface {
	ImportarPasta(ctx context.Context, tenant pgtype.UUID, pastaID string) (drive.ResultadoPasta, error)
}

// Avisar posta uma mensagem do Caco na conversa da pessoa com o agente.
type Avisar func(ctx context.Context, quem sessao.Identidade, texto string) error

type importacao struct {
	imp      ImportadorDePasta
	avisar   Avisar
	situacao func(context.Context, pgtype.UUID) string // endereço da conta conectada
	emCurso  sync.Map                                  // tenant:pasta → struct{}: o mesmo link enquanto roda não dispara de novo
}

// ComImportarPasta liga importar_pasta_drive; exige ComDrive para dizer a conta quando falta acesso.
func (a *Agente) ComImportarPasta(i ImportadorDePasta, av Avisar) *Agente {
	a.pasta = &importacao{imp: i, avisar: av}
	a.pasta.situacao = a.situacaoDrive
	return a
}

func (a *Agente) situacaoDrive(ctx context.Context, t pgtype.UUID) string {
	if a.drive == nil {
		return ""
	}
	s, err := a.drive.VerSituacao(ctx, t)
	if err != nil {
		return ""
	}
	return s.Endereco
}

func (i *importacao) chamar(ctx context.Context, c ia.Chamada, p equipe.Pedido) ia.Resultado {
	t := p.Quem.TenantID
	var e struct{ Pasta string }
	if json.Unmarshal(c.Entrada, &e) != nil {
		return equipe.Recusar(ctx, c.Nome, t, "Informe o link ou o id da pasta do Drive.")
	}
	id, ok := drive.ExtrairIDPasta(strings.TrimSpace(e.Pasta))
	if !ok {
		return equipe.Recusar(ctx, c.Nome, t, "Isso não é um link de pasta do Google Drive; peça o link da pasta.")
	}
	chave := t.String() + ":" + id
	if _, rodando := i.emCurso.LoadOrStore(chave, struct{}{}); rodando {
		return ia.Resultado{Conteudo: "A importação desta pasta já está em andamento; o resultado chega nesta conversa quando terminar."}
	}
	// contexto próprio: a importação segue depois que a resposta do chat termina.
	go i.rodar(context.WithoutCancel(ctx), p.Quem, id, chave)
	return ia.Resultado{Conteudo: "Comecei a importar a pasta " + id + ". Diga isso à pessoa; o resultado chega nesta conversa quando terminar."}
}

func (i *importacao) rodar(ctx context.Context, quem sessao.Identidade, id, chave string) {
	defer i.emCurso.Delete(chave)
	ctx, cancelar := context.WithTimeout(ctx, limiteImportacao)
	defer cancelar()
	r, err := i.imp.ImportarPasta(ctx, quem.TenantID, id)
	texto := i.texto(ctx, quem.TenantID, id, r, err)
	if err != nil {
		slog.WarnContext(ctx, "acervo.importar_pasta", "tenant_id", quem.TenantID.String(), "erro", err)
	}
	if err := i.avisar(ctx, quem, texto); err != nil {
		slog.ErrorContext(ctx, "acervo.importar_pasta: aviso", "tenant_id", quem.TenantID.String(), "erro", err)
	}
}

func (i *importacao) texto(ctx context.Context, t pgtype.UUID, id string, r drive.ResultadoPasta, err error) string {
	switch {
	case errors.Is(err, drive.ErrSemAcesso):
		conta := "a conta do Drive conectada"
		if e := i.situacao(ctx, t); e != "" {
			conta += " (" + e + ")"
		}
		return fmt.Sprintf("Não consegui abrir a pasta %s: ela precisa ser compartilhada com %s. Compartilhe e me mande o link de novo.", id, conta)
	case errors.Is(err, drive.ErrForaDasPermitidas):
		return "Não importei a pasta " + id + ": ela não está entre as pastas que o Caco lê. O administrador acrescenta em Conexões, no cartão do Google Drive."
	case errors.Is(err, drive.ErrDesconectado):
		return "Não consegui importar a pasta " + id + ": o Google Drive não está conectado."
	case errors.Is(err, drive.ErrOcupado):
		return "Não importei a pasta " + id + " agora: a sincronização do Drive está rodando. Me mande o link de novo em alguns minutos."
	case err != nil:
		return "Não consegui terminar a importação da pasta " + id + ". Tente de novo mais tarde."
	}
	fim, falta := "concluída", ""
	if r.NaoVieram > 0 {
		fim, falta = "feita em parte", fmt.Sprintf(" O Google não entregou %d agora; me mande o link de novo mais tarde.", r.NaoVieram)
	}
	if r.Resta {
		fim, falta = "feita em parte", falta+" Ainda há arquivos por importar: me mande o link de novo para continuar."
	}
	return fmt.Sprintf("Importação da pasta %s %s: %d arquivos encontrados, %d importados, %d já estavam no acervo, %d pulados.%s Ficam na base interna; o Pedro acha e vincula pela Controladoria.",
		r.Nome, fim, r.Encontrados, r.Importados, r.JaTinha, r.Pulados, falta)
}
