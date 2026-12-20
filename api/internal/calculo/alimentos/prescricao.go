package alimentos

import "time"

// Prazos da prescrição dos alimentos (civel-e-alimentos.md B.5 passo 2, conferido em 20/12/2026): 2 anos de cada
// vencimento (CC 206 §2º). Contra o filho, não corre durante o poder familiar (CC 197 II), que acaba aos 18 anos ou
// antes, pela emancipação (CC 1.630 e 1.635); contra quem não o detém, só a suspensão do menor de 16 (CC 198 I c/c 3º).
const (
	anosPrescricao = 2
	maioridade     = 18
	incapacidade   = 16
)

// Vínculo do alimentante com o alimentando.
const (
	vinculoPoderFamiliar = "pai_ou_mae_com_poder_familiar"
	vinculoOutro         = "outro"
)

// fimDaSuspensao é a data em que o prazo começa a correr; zero sem data de nascimento.
func fimDaSuspensao(p pedido) time.Time {
	if p.nascimento.IsZero() {
		return time.Time{}
	}
	if p.vinculo == vinculoOutro {
		return p.nascimento.AddDate(incapacidade, 0, 0)
	}
	fim := p.nascimento.AddDate(maioridade, 0, 0)
	if !p.emancipacao.IsZero() && p.emancipacao.Before(fim) {
		return p.emancipacao
	}
	return fim
}

// limitePrescricao é a data em que a prestação prescreve: max(vencimento, fim da suspensão) + 2 anos.
func limitePrescricao(suspensao, vencimento time.Time) time.Time {
	inicio := vencimento
	if suspensao.After(inicio) {
		inicio = suspensao
	}
	return inicio.AddDate(anosPrescricao, 0, 0)
}

// marcarLimites grava a data limite de cada prestação.
func marcarLimites(p pedido, ps []*prestacao) {
	suspensao := fimDaSuspensao(p)
	for _, x := range ps {
		x.limite = limitePrescricao(suspensao, x.vencimento)
	}
}

// prescritaEm diz se a prestação já estava prescrita na data (com a prescrição pedida).
func prescritaEm(p pedido, x *prestacao, d time.Time) bool { return p.prescricao && x.limite.Before(d) }

// marcarPrescritas: o que ficou em aberto e prescreveu antes do ajuizamento (ou da data final) sai do total.
func marcarPrescritas(p pedido, ps []*prestacao) {
	for _, x := range ps {
		x.prescrita = x.emAberto() && prescritaEm(p, x, p.referencia())
	}
}
