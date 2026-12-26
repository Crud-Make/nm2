import type { AreaDoCalculo } from "../../api/planilha";

// as áreas na ordem da barra de Cálculos (design.md §6, como na referência)
export const NOME_DA_AREA: Record<AreaDoCalculo, string> = {
  trabalhista: "Trabalhista",
  previdenciario: "Previdenciário",
  civel: "Cível",
  familia: "Família",
  criminal: "Criminal",
};

// selo da barra de áreas (design.md §6)
export const AREA_NOVA: AreaDoCalculo = "trabalhista";

export const AREAS = Object.keys(NOME_DA_AREA).filter((a): a is AreaDoCalculo => a in NOME_DA_AREA);

// o que o tipo calcula, em uma linha; o catálogo do servidor só manda o nome
export const O_QUE_CALCULA: Record<string, string> = {
  previdenciario_atrasados:
    "Parcelas em atraso do benefício, correção, juros, valores já recebidos e o teto da RPV.",
  civel_atualizacao:
    "Débito por parcela: correção, juros, pagamentos parciais, honorários e multa do art. 523.",
  alimentos_atrasados:
    "Prestações devidas e pagas, prescrição, imputação dos pagamentos e rito da prisão ou da penhora.",
  trabalhista_rescisao_e_verbas:
    "Verbas rescisórias, horas extras e reflexos, adicionais, FGTS e multas, correção, INSS e IRRF.",
  criminal_execucao:
    "Pena unificada, detração, remição, progressão, livramento, saída temporária e término.",
  criminal_prescricao:
    "Prescrição abstrata, retroativa, intercorrente e executória entre os marcos, com a situação e a próxima data.",
};

// contas previstas: ditas como não construídas enquanto o catálogo não traz um tipo com o mesmo nome
export const PREVISTAS: Partial<Record<AreaDoCalculo, string[]>> = {
  familia: [
    "Pensão alimentícia — percentual, valor fixo ou salário mínimo",
    "Rateio de despesas extraordinárias",
    "Revisional — majoração e redução",
  ],
  criminal: ["Dosimetria da pena"],
};
