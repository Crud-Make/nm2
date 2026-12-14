package controladoria

import "github.com/Crud-Make/nm2/api/internal/controladoria/internal/db"

const tituloCorInvalida = "Cor inválida"

// cores é o enum CorCliente do contrato (spec 070, cenário 7).
var cores = map[string]bool{"azul": true, "verde": true, "roxo": true, "laranja": true, "vermelho": true,
	"rosa": true, "amarelo": true, "cinza": true}

// conferirCor preenche a cor do PATCH; nulo volta à cor da área, fora do enum é 422.
func (c corpoEditar) conferirCor(p *db.EditarPastaParams) string {
	if !c.Cor.presente {
		return ""
	}
	if !c.Cor.nulo && !cores[c.Cor.valor] {
		return tituloCorInvalida
	}
	p.Campos = append(p.Campos, "cor")
	p.Cor = textoOuNulo(c.Cor.valor)
	return ""
}
