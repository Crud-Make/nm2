import type { Calculo, TabelaDoCalculo, TipoDeValor } from "../../api/planilha";

// resultado de exemplo do trabalhista, com as verbas do exemplo de trabalhista.md §10 (não oficial)

const col = (chave: string, rotulo: string, tipo: TipoDeValor) => ({ chave, rotulo, tipo });

const verba = (rubrica: string, avos: string, valor: string) => ({
  valores: { rubrica, avos, valor, pagoTrct: "0.00", diferenca: valor, vencimento: "2025-03-25" },
  marca: "normal" as const,
});

const rescisorias: TabelaDoCalculo = {
  chave: "rescisorias",
  titulo: "Rescisórias",
  colunas: [
    col("rubrica", "Rubrica", "texto"),
    col("avos", "Avos/dias", "texto"),
    col("valor", "Valor", "moeda"),
    col("pagoTrct", "Pago TRCT", "moeda"),
    col("diferenca", "Diferença", "moeda"),
    col("vencimento", "Vencimento", "data"),
  ],
  linhas: [
    verba("Aviso prévio indenizado", "36 dias", "3600.00"),
    verba("Saldo de salário", "15 dias", "1500.00"),
    verba("13º proporcional 2025", "4/12", "1000.00"),
    verba("Férias vencidas 2023/24", "12/12", "3000.00"),
    verba("Férias proporcionais 2024/25", "12/12", "3000.00"),
    verba("1/3 de férias", "—", "2000.00"),
    verba("FGTS rescisório", "8%", "488.00"),
  ],
  totais: { valor: "14588.00", pagoTrct: "0.00", diferenca: "14588.00" },
};

// §9.2: uma linha por competência, com as 28 colunas da aba Mensal
const COLUNAS_DO_MES = [
  col("competencia", "Competência", "mes"),
  col("salarioBase", "Salário base", "moeda"),
  col("parcelas", "Parcelas salariais", "moeda"),
  col("divisor", "Divisor", "inteiro"),
  col("valorHora", "Valor-hora", "moeda"),
  col("qtd50", "Qtd HE 50%", "fator"),
  col("qtd100", "Qtd HE 100%", "fator"),
  col("valorHe", "Valor HE", "moeda"),
  col("diasUteis", "Dias úteis", "inteiro"),
  col("repousos", "Repousos", "inteiro"),
  col("dsrHe", "DSR s/ HE", "moeda"),
  col("refleteDsr", "Reflete DSR?", "texto"),
  col("noturno", "Adic. noturno", "moeda"),
  col("adicional", "Insalub./Peric.", "moeda"),
  col("devido", "Devido no mês", "moeda"),
  col("pago", "Pago no mês", "moeda"),
  col("diferenca", "Diferença", "moeda"),
  col("fgts", "FGTS 8%", "moeda"),
  col("vencimento", "Vencimento", "data"),
  col("indice", "Índice acumulado", "fator"),
  col("fase", "Fase", "texto"),
  col("corrigido", "Valor corrigido", "moeda"),
  col("jurosPct", "Juros %", "percentual"),
  col("jurosValor", "Juros R$", "moeda"),
  col("total", "Total", "moeda"),
  col("baseInss", "Base INSS", "moeda"),
  col("inss", "INSS emp.", "moeda"),
  col("prescrito", "Prescrito?", "texto"),
];

function mes(competencia: string, qtd50: string, valorHe: string, vencimento: string) {
  return {
    valores: {
      competencia,
      salarioBase: "3000.00",
      parcelas: "0.00",
      divisor: "220",
      valorHora: "13.64",
      qtd50,
      qtd100: "0",
      valorHe,
      diasUteis: "22",
      repousos: "5",
      dsrHe: "46.49",
      refleteDsr: "sim",
      noturno: "0.00",
      adicional: "0.00",
      devido: valorHe,
      pago: "0.00",
      diferenca: valorHe,
      fgts: "16.36",
      vencimento,
      indice: "1.0123456789",
      fase: "pré-judicial",
      corrigido: "207.03",
      jurosPct: "1.23",
      jurosValor: "2.55",
      total: "209.58",
      baseInss: "204.60",
      inss: "18.41",
      prescrito: "não",
    },
    marca: "normal" as const,
  };
}

const mensal: TabelaDoCalculo = {
  chave: "mensal",
  titulo: "Mensal",
  colunas: COLUNAS_DO_MES,
  linhas: [
    mes("2025-01", "10", "204.60", "2025-02-07"),
    mes("2025-02", "8", "163.68", "2025-03-07"),
    mes("2025-03", "6", "122.76", "2025-04-07"),
  ],
  totais: { valorHe: "491.04", diferenca: "491.04", total: "628.74" },
};

export const calculoTrabalhista: Calculo = {
  id: "00000000-0000-4000-8000-000000000041",
  tipo: "trabalhista_rescisao_e_verbas",
  versaoRegras: "2026-12-15",
  processoId: null,
  clienteId: null,
  formulario: {},
  observacoes: null,
  ajustesDoCaco: [],
  origem: "tela",
  criadoEm: "2026-12-20T15:00:00Z",
  refazId: null,
  arquivos: [],
  resultado: {
    tipo: "trabalhista_rescisao_e_verbas",
    versaoRegras: "2026-12-15",
    titulo: "Rescisão e verbas — exemplo",
    dataBase: "2026-12-20",
    situacao: "em_conferencia",
    resumo: [
      { chave: "total", rotulo: "Total devido", valor: "15216.74", tipo: "moeda", destaque: true },
      { chave: "aviso", rotulo: "Dias de aviso", valor: "36", tipo: "dias" },
      { chave: "projetada", rotulo: "Data projetada", valor: "2025-04-20", tipo: "data" },
    ],
    tabelas: [rescisorias, mensal],
    criterios: [
      {
        chave: "regimeCorrecao",
        rotulo: "Correção e juros",
        escolha: "ADC 58 e Lei 14.905/2024 (TST, SDI-1)",
        fonte: "STF, ADC 58; Lei 14.905/2024",
        padrao: true,
      },
    ],
    indices: [],
    avisos: [
      "Em conferência: sem gabarito do PJe-Calc; confira antes de protocolar.",
      "Cálculo elaborado com os critérios do quadro 'Critérios adotados'; confira antes de protocolar.",
    ],
    fundamentos: ["CLT art. 487; Lei 12.506/2011"],
  },
};
