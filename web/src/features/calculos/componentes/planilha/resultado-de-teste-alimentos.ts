import type { Calculo, ResultadoCalculo, TabelaDoCalculo } from "../../api/planilha";

// resultado de exemplo dos atrasados de alimentos: duas tabelas, uma por rito (cenário 20)

const COLUNAS: TabelaDoCalculo["colunas"] = [
  { chave: "vencimento", rotulo: "Vencimento", tipo: "data" },
  { chave: "devido", rotulo: "Devido", tipo: "moeda", somar: true },
  { chave: "pago", rotulo: "Pago", tipo: "moeda", somar: true },
  { chave: "juros", rotulo: "Juros", tipo: "percentual" },
  { chave: "atualizado", rotulo: "Saldo atualizado", tipo: "moeda", somar: true },
];

type Linha = TabelaDoCalculo["linhas"][number];

const linha = (vencimento: string, devido: string, pago: string, atualizado: string): Linha => ({
  valores: { vencimento, devido, pago, juros: "1.25", atualizado },
  marca: "normal",
});

export const resultadoDeAlimentos: ResultadoCalculo = {
  tipo: "alimentos_atrasados",
  versaoRegras: "2026-12-01",
  titulo: "Atrasados de alimentos — exemplo",
  dataBase: "2026-12-15",
  situacao: "pronto",
  resumo: [
    { chave: "total", rotulo: "Total a executar", valor: "4321.09", tipo: "moeda", destaque: true },
    { chave: "devido", rotulo: "Total devido", valor: "6000.00", tipo: "moeda" },
    { chave: "pago", rotulo: "Total pago", valor: "2000.00", tipo: "moeda" },
    { chave: "adimplido", rotulo: "Adimplido", valor: "33.33", tipo: "percentual" },
    { chave: "abertas", rotulo: "Prestações em aberto", valor: "5", tipo: "inteiro" },
  ],
  tabelas: [
    {
      chave: "prisao",
      titulo: "Prestações — rito da prisão",
      colunas: COLUNAS,
      linhas: [
        linha("2026-10-10", "500.00", "0.00", "506.25"),
        linha("2026-11-10", "500.00", "0.00", "503.10"),
        linha("2026-12-10", "500.00", "0.00", "500.00"),
      ],
      totais: { devido: "1500.00", pago: "0.00", atualizado: "1509.35" },
    },
    {
      chave: "penhora",
      titulo: "Prestações — rito da penhora",
      colunas: COLUNAS,
      linhas: [
        { ...linha("2024-09-10", "500.00", "0.00", "0.00"), marca: "prescrita" },
        linha("2025-01-10", "500.00", "250.00", "1234.56"),
      ],
      totais: { devido: "1000.00", pago: "250.00", atualizado: "1234.56" },
    },
  ],
  criterios: [
    {
      chave: "imputacao",
      rotulo: "Imputação",
      escolha: "Mais antiga primeiro",
      fonte: "CC 355",
      padrao: true,
    },
  ],
  indices: [],
  avisos: ["Uma prestação prescrita ficou fora do total."],
  fundamentos: ["CPC art. 528, §7º"],
};

export const calculoDeAlimentos: Calculo = {
  id: "0b8d7c55-0000-4000-8000-000000000021",
  tipo: "alimentos_atrasados",
  versaoRegras: "2026-12-01",
  processoId: null,
  clienteId: null,
  formulario: {},
  observacoes: null,
  ajustesDoCaco: [],
  resultado: resultadoDeAlimentos,
  origem: "tela",
  criadoEm: "2026-12-20T13:00:00Z",
  refazId: null,
  arquivos: [],
};
