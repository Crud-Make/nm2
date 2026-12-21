import type { Calculo, ResultadoCalculo } from "../../api/planilha";

// resultados de exemplo da execução (criminal.md §8) e da prescrição do furto; títulos com cara de exemplo

const AVISO =
  "Cálculo elaborado com os critérios do quadro 'Critérios adotados'; confira antes de protocolar. Requisitos subjetivos (comportamento, exame criminológico) não avaliados.";
const base = { versaoRegras: "2026-12-15", dataBase: "2026-12-20", avisos: [AVISO], indices: [] };

export const resultadoDaExecucao: ResultadoCalculo = {
  ...base,
  tipo: "criminal_execucao",
  titulo: "Execução da pena — exemplo",
  situacao: "em_conferencia",
  resumo: [
    { chave: "penaTotal", rotulo: "Pena total", valor: "3405", tipo: "dias" },
    { chave: "regime", rotulo: "Regime inicial", valor: "Fechado", tipo: "texto" },
    { chave: "remidos", rotulo: "Dias remidos", valor: "30", tipo: "dias" },
    { chave: "termino", rotulo: "Término da pena", valor: "2035-09-10", tipo: "data" },
  ],
  tabelas: [
    {
      chave: "datas",
      titulo: "Datas previstas",
      colunas: [
        { chave: "evento", rotulo: "Benefício", tipo: "texto" },
        { chave: "percentual", rotulo: "Fração", tipo: "percentual" },
        { chave: "requisito", rotulo: "Requisito", tipo: "dias" },
        { chave: "data", rotulo: "Data", tipo: "data" },
      ],
      linhas: [
        {
          marca: "normal",
          valores: {
            evento: "1ª progressão",
            percentual: "25",
            requisito: "821",
            data: "2028-09-12",
          },
        },
        {
          marca: "normal",
          valores: {
            evento: "2ª progressão",
            percentual: "25",
            requisito: "638",
            data: "2030-06-12",
          },
        },
        {
          marca: "normal",
          valores: {
            evento: "Livramento",
            percentual: null,
            requisito: "1106",
            data: "2029-06-24",
          },
        },
        {
          marca: "normal",
          valores: { evento: "Término", percentual: null, requisito: "3375", data: "2035-09-10" },
        },
      ],
    },
  ],
  criterios: [
    {
      chave: "modoContagem",
      rotulo: "Modo de contagem",
      escolha: "Calendário (CP arts. 10 e 11)",
      fonte: "CP art. 10",
      padrao: true,
    },
  ],
  fundamentos: ["LEP art. 112, I (Lei 15.402/2026)"],
};

export const resultadoDaPrescricao: ResultadoCalculo = {
  ...base,
  tipo: "criminal_prescricao",
  titulo: "Prescrição — exemplo",
  situacao: "pronto",
  resumo: [
    { chave: "status", rotulo: "Situação", valor: "Consumada em 2024-03-09", tipo: "texto" },
    { chave: "prazo", rotulo: "Prazo pela pena aplicada", valor: "730", tipo: "dias" },
    { chave: "dataLimite", rotulo: "Data da prescrição", valor: "2024-03-09", tipo: "data" },
  ],
  tabelas: [
    {
      chave: "intervalos",
      titulo: "Intervalos entre marcos",
      colunas: [
        { chave: "de", rotulo: "De", tipo: "data" },
        { chave: "ate", rotulo: "Até", tipo: "data" },
        { chave: "decorrido", rotulo: "Decorrido", tipo: "dias" },
        { chave: "situacao", rotulo: "Situação", tipo: "texto" },
      ],
      linhas: [
        {
          marca: "normal",
          valores: {
            de: "2022-03-10",
            ate: "2025-05-05",
            decorrido: "1152",
            situacao: "prescrito",
          },
        },
      ],
    },
  ],
  criterios: [],
  fundamentos: ["CP art. 109, IV, e art. 115"],
};

const calculo = (id: string, resultado: ResultadoCalculo): Calculo => ({
  id,
  tipo: resultado.tipo,
  versaoRegras: resultado.versaoRegras,
  processoId: null,
  clienteId: null,
  formulario: {},
  observacoes: null,
  ajustesDoCaco: [],
  resultado,
  origem: "tela",
  criadoEm: "2026-12-20T13:00:00Z",
  refazId: null,
  arquivos: [],
});

export const calculoDaExecucao = calculo(
  "0b8d7c55-0000-4000-8000-000000000031",
  resultadoDaExecucao,
);
export const calculoDaPrescricao = calculo(
  "0b8d7c55-0000-4000-8000-000000000032",
  resultadoDaPrescricao,
);
