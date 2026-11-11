package aviso

import (
	"testing"

	"github.com/jackc/pgx/v5/pgtype"

	"github.com/Crud-Make/nm2/back/internal/plataforma/sessao"
)

func TestDestino_AvisoDeChaveLevaODonoAChaves(t *testing.T) {
	dono := sessao.Identidade{Papel: sessao.Admin, DonoPlataforma: true}
	admin := sessao.Identidade{Papel: sessao.Admin}
	ref := pgtype.UUID{Valid: true, Bytes: [16]byte{1}}
	casos := []struct {
		nome   string
		tipo   Tipo
		titulo string
		quem   sessao.Identidade
		rota   string
	}{
		{"agente sem chave, dono", AgenteFalhou, TituloChaveIARecusada, dono, "/chaves"},
		{"base sem chave, dono", ConhecimentoSemChave, "", dono, "/chaves"},
		{"agente sem chave, admin", AgenteFalhou, TituloChaveIARecusada, admin, "/caixa?conversa=" + ref.String()},
		{"outra falha do agente, dono", AgenteFalhou, "O atendimento automático falhou", dono, "/caixa?conversa=" + ref.String()},
		{"base sem chave, admin", ConhecimentoSemChave, "", admin, ""},
	}
	for _, c := range casos {
		if got := destino(c.tipo, ref, c.titulo, c.quem); got.Rota != c.rota {
			t.Errorf("%s: rota = %q, quero %q", c.nome, got.Rota, c.rota)
		}
	}
}

// O aviso do limite da IA (spec 023) leva à tela Agente, que a equipe toda vê; sem alvo chegaria "Sem permissão".
func TestDestino_LimiteDaIALevaAoAgente(t *testing.T) {
	if d := destino(AgenteLimite, pgtype.UUID{}, "", sessao.Identidade{Papel: sessao.Admin}); d.Rota != "/agente" || d.SemPermissao {
		t.Errorf("destino do limite para o admin = %+v, quero /agente", d)
	}
	if d := destino(AgenteLimite, pgtype.UUID{}, "", sessao.Identidade{Papel: sessao.Atendente}); d.Rota != "/agente" || d.SemPermissao {
		t.Errorf("destino do limite para o atendente = %+v, quero /agente", d)
	}
}

// Spec 026: os avisos de processo abrem a ficha; o de template vai a Templates, que é do admin.
func TestDestino_AvisosDeProcessoAbremAFicha(t *testing.T) {
	ref := pgtype.UUID{Valid: true, Bytes: [16]byte{2}}
	atendente := sessao.Identidade{Papel: sessao.Atendente}
	for _, tipo := range []Tipo{PrazoVencendo, ProcessoParado, MovimentacaoAConferir, FalarComCliente, LigarProcesso} {
		if d := destino(tipo, ref, "", atendente); d.Rota != "/processos?aberto="+ref.String() || d.SemPermissao {
			t.Errorf("%s: destino = %+v, quero a ficha", tipo, d)
		}
	}
	if d := destino(AvisoSemTemplate, ref, "", atendente); !d.SemPermissao {
		t.Errorf("aviso_sem_template para o atendente = %+v, quero sem permissão", d)
	}
	if d := destino(AvisoSemTemplate, ref, "", sessao.Identidade{Papel: sessao.Admin}); d.Rota != "/templates" {
		t.Errorf("aviso_sem_template para o admin = %+v, quero /templates", d)
	}
}

// Spec 027, cenário 7: aviso que só a plataforma resolve mostra o texto do suporte, sem botão nem "Sem permissão".
func TestDestino_AvisoDaPlataformaDizQueOSuporteFoiAvisado(t *testing.T) {
	dono := sessao.Identidade{Papel: sessao.Admin, DonoPlataforma: true}
	casos := []struct {
		nome string
		tipo Tipo
		quem sessao.Identidade
	}{
		{"ocr, atendente", OcrIndisponivel, sessao.Identidade{Papel: sessao.Atendente}},
		{"ocr, admin", OcrIndisponivel, sessao.Identidade{Papel: sessao.Admin}},
		{"ocr, dono", OcrIndisponivel, dono},
		{"base sem chave, atendente", ConhecimentoSemChave, sessao.Identidade{Papel: sessao.Atendente}},
		{"base sem chave, admin", ConhecimentoSemChave, sessao.Identidade{Papel: sessao.Admin}},
	}
	for _, c := range casos {
		if d := destino(c.tipo, pgtype.UUID{}, "", c.quem); d != suporteAvisado || d.Rotulo != "O suporte da plataforma já foi avisado" {
			t.Errorf("%s: destino = %+v, quero o texto do suporte sem rota", c.nome, d)
		}
	}
	if d := destino(ConhecimentoSemChave, pgtype.UUID{}, "", dono); d.Rota != "/chaves" {
		t.Errorf("base sem chave, dono: destino = %+v, quero /chaves", d)
	}
}

// Spec 021, cenário 10: a consulta à equipe abre a conversa, para atendente e admin.
func TestDestino_ConsultaEquipeAbreAConversa(t *testing.T) {
	ref := pgtype.UUID{Valid: true, Bytes: [16]byte{3}}
	for _, p := range []sessao.Papel{sessao.Atendente, sessao.Admin} {
		d := destino(ConsultaEquipe, ref, "", sessao.Identidade{Papel: p})
		if d.Rota != "/caixa?conversa="+ref.String() || d.Rotulo != "Abrir conversa" || d.SemPermissao {
			t.Errorf("destino da consulta para %s = %+v, quero /caixa?conversa=%s", p, d, ref.String())
		}
	}
}

// Spec 019: dado o aviso "Minuta pronta", quando a equipe abre, então o botão leva ao editor da minuta.
func TestDestino_MinutaProntaAbreOEditor(t *testing.T) {
	ref := pgtype.UUID{Valid: true, Bytes: [16]byte{7}}
	d := destino(MinutaPronta, ref, "Minuta pronta", sessao.Identidade{Papel: sessao.Atendente})
	if d.Rota != "/minutas/"+ref.String() || d.Rotulo != "Abrir minuta" || d.SemPermissao {
		t.Errorf("destino = %+v, quero /minutas/%s", d, ref.String())
	}
}

// Spec 056, item 9: dado o aviso "Roteiro pronto para aprovar", quando a equipe abre, então o botão leva à minuta.
func TestDestino_RoteiroProntoAbreAMinuta(t *testing.T) {
	ref := pgtype.UUID{Valid: true, Bytes: [16]byte{8}}
	d := destino(RoteiroPronto, ref, "Roteiro pronto para aprovar", sessao.Identidade{Papel: sessao.Atendente})
	if d.Rota != "/minutas/"+ref.String() || d.SemPermissao || !RoteiroPronto.valido() {
		t.Errorf("destino = %+v, quero /minutas/%s", d, ref.String())
	}
}

// Spec 055-J: o sprint_fechou abre a lista da sprint fechada para o gestor; o atendente não escolhe.
func TestDestino_SprintFechouAbreAListaParaOGestor(t *testing.T) {
	ref := pgtype.UUID{Valid: true, Bytes: [16]byte{3}}
	if d := destino(SprintFechou, ref, "", sessao.Identidade{Papel: sessao.Gestor}); d.Rota != "/clicknm/listas/"+ref.String() {
		t.Errorf("sprint_fechou para o gestor = %+v, quero a lista", d)
	}
	if d := destino(SprintFechou, ref, "", sessao.Identidade{Papel: sessao.Atendente}); !d.SemPermissao {
		t.Errorf("sprint_fechou para o atendente = %+v, quero sem permissão", d)
	}
}

// Spec 055-I2: a menção na discussão abre o painel (id da visualização) para quem é da equipe.
func TestDestino_PainelMencaoAbreOPainel(t *testing.T) {
	ref := pgtype.UUID{Valid: true, Bytes: [16]byte{4}}
	if d := destino(PainelMencao, ref, "", sessao.Identidade{Papel: sessao.Atendente}); d.Rota != "/clicknm/paineis/"+ref.String() {
		t.Errorf("painel_mencao para o atendente = %+v, quero o painel", d)
	}
}
