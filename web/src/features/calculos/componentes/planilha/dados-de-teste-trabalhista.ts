import type { CampoDoCalculo, CatalogoDeCalculos, TipoDeCalculo } from "../../api/planilha";

// catálogo de exemplo da rescisão e verbas (trabalhista.md §1); nada com cara de caso real

const campo = (
  chave: string,
  rotulo: string,
  tipo: CampoDoCalculo["tipo"],
  obrigatorio = true,
): CampoDoCalculo => ({ chave, rotulo, tipo, obrigatorio });
const opcao = (
  chave: string,
  rotulo: string,
  opcoes: [string, string][],
  padrao?: string,
): CampoDoCalculo => ({
  ...campo(chave, rotulo, "opcao"),
  opcoes: opcoes.map(([valor, r]) => ({ valor, rotulo: r })),
  ...(padrao === undefined ? {} : { padrao }),
});
const marca = (chave: string, rotulo: string, padrao = false): CampoDoCalculo => ({
  ...campo(chave, rotulo, "booleano", false),
  padrao,
});
const se = (pedido: string, c: CampoDoCalculo): CampoDoCalculo => ({
  ...c,
  condicao: { campo: pedido, valores: ["true"] },
});
const lista = (
  chave: string,
  rotulo: string,
  itens: CampoDoCalculo[],
  maxItens = 600,
): CampoDoCalculo => ({ ...campo(chave, rotulo, "lista", false), maxItens, itens });

const contrato: CampoDoCalculo[] = [
  campo("reclamante", "Reclamante", "texto"),
  campo("reclamada", "Reclamada", "texto"),
  campo("dataAdmissao", "Admissão", "data"),
  campo("dataDispensa", "Último dia trabalhado", "data"),
  opcao("modalidadeRescisao", "Modalidade da rescisão", [
    ["sem_justa_causa", "Dispensa sem justa causa"],
    ["pedido_demissao", "Pedido de demissão"],
    ["justa_causa", "Justa causa"],
    ["acordo_484A", "Acordo (CLT art. 484-A)"],
    ["termino_prazo", "Término do contrato por prazo determinado"],
    ["rescisao_antecipada_prazo_empregador", "Rescisão antecipada do prazo pelo empregador"],
    ["rescisao_indireta", "Rescisão indireta"],
    ["culpa_reciproca", "Culpa recíproca"],
  ]),
  opcao("avisoPrevio", "Aviso prévio", [
    ["indenizado", "Indenizado"],
    ["trabalhado", "Trabalhado"],
    ["dispensado_pelo_empregador", "Dispensado pelo empregador"],
    ["nao_cumprido_pelo_empregado", "Não cumprido pelo empregado"],
  ]),
  campo("dataAjuizamento", "Ajuizamento", "data"),
  campo("dataCalculo", "Atualizar até", "data"),
  campo("salarioBase", "Salário base", "moeda"),
  opcao("jornadaSemanal", "Jornada semanal", [
    ["44", "44 horas"],
    ["40", "40 horas"],
    ["36", "36 horas"],
    ["30", "30 horas"],
  ]),
  campo("dataPagamentoRescisorias", "Pagamento das rescisórias", "data", false),
];

const historico: CampoDoCalculo[] = [
  {
    ...lista("historicoSalarial", "Histórico salarial", [
      campo("mes", "Competência", "mes"),
      campo("valor", "Salário", "moeda"),
    ]),
    ajuda: "Só os meses em que o salário mudou.",
  },
  lista(
    "ferias",
    "Férias por período aquisitivo",
    [
      campo("inicio", "Início do período", "data"),
      campo("fim", "Fim do período", "data"),
      { ...campo("faltas", "Faltas injustificadas", "inteiro", false), padrao: 0 },
      marca("gozadas", "Gozadas"),
      marca("pagas", "Pagas"),
    ],
    60,
  ),
  lista(
    "trct",
    "Verbas já pagas no TRCT",
    [
      {
        ...opcao("rubrica", "Rubrica", [
          ["saldo_salario", "Saldo de salário"],
          ["aviso_indenizado", "Aviso prévio indenizado"],
          ["decimo_proporcional", "13º salário proporcional"],
          ["ferias_vencidas", "Férias vencidas com 1/3"],
          ["ferias_proporcionais", "Férias proporcionais com 1/3"],
        ]),
      },
      campo("valor", "Valor pago", "moeda"),
    ],
    20,
  ),
];

const pedidos: CampoDoCalculo[] = [
  marca("pedidoHorasExtras", "Horas extras"),
  se(
    "pedidoHorasExtras",
    lista("horasExtras", "Horas extras por competência", [
      campo("mes", "Competência", "mes"),
      {
        ...campo("qtd50", "HE 50%", "decimal", false),
        ajuda: "Horas no mês com adicional de 50%.",
      },
      { ...campo("qtd100", "HE 100%", "decimal", false), ajuda: "Horas em domingo e feriado." },
    ]),
  ),
  marca("pedidoInsalubridade", "Insalubridade"),
  se(
    "pedidoInsalubridade",
    opcao("grauInsalubridade", "Grau", [
      ["10", "Mínimo (10%)"],
      ["20", "Médio (20%)"],
      ["40", "Máximo (40%)"],
    ]),
  ),
  marca("pedidoMulta467", "Multa do art. 467"),
  marca("pedidoDanosMorais", "Danos morais"),
  se("pedidoDanosMorais", campo("valorDanosMorais", "Valor arbitrado", "moeda")),
  se("pedidoDanosMorais", campo("dataArbitramento", "Data do arbitramento", "data")),
];

const criterios: CampoDoCalculo[] = [
  {
    ...opcao(
      "regimeCorrecao",
      "Correção e juros",
      [["TST_SDI1_713", "ADC 58 e Lei 14.905/2024 (TST, SDI-1)"]],
      "TST_SDI1_713",
    ),
    fonte: "STF, ADC 58; Lei 14.905/2024",
  },
  marca("prescricaoQuinquenal", "Aplicar a prescrição de 5 anos", true),
  marca("deduzirInss", "Deduzir o INSS do empregado", true),
  marca("deduzirIrrf", "Deduzir o IRRF (RRA, art. 12-A)", true),
  { ...campo("honorarios", "Honorários de sucumbência", "percentual"), padrao: "10" },
];

export const trabalhista: TipoDeCalculo = {
  tipo: "trabalhista_rescisao_e_verbas",
  nome: "Rescisão e verbas",
  area: "trabalhista",
  versaoRegras: "2026-12-15",
  situacao: "em_conferencia",
  grupos: [
    { chave: "processo", titulo: "Contrato", campos: contrato },
    { chave: "lancamentos", titulo: "Salários, férias e TRCT", campos: historico },
    { chave: "parametros", titulo: "Pedidos", campos: pedidos },
    { chave: "criterios", titulo: "Parâmetros de liquidação", campos: criterios },
    {
      chave: "observacoes",
      titulo: "Observações",
      campos: [campo("observacoes", "Observações", "texto", false)],
    },
  ],
};

export const catalogoTrabalhista: CatalogoDeCalculos = {
  indicesDesatualizados: false,
  ultimoMesDeIndices: "2026-11",
  itens: [trabalhista],
};
