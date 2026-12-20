import type { Calculo, CatalogoDeCalculos, ResultadoCalculo } from "../../api/planilha";

// exemplo do catálogo e do resultado para os testes; valores sem cara de caso real
export const catalogoDeExemplo: CatalogoDeCalculos = {
  indicesDesatualizados: true,
  ultimoMesDeIndices: "2026-10",
  itens: [
    {
      tipo: "previdenciario_atrasados",
      nome: "Atrasados previdenciários",
      area: "previdenciario",
      versaoRegras: "2026-12-01",
      situacao: "em_conferencia",
      grupos: [
        {
          chave: "processo",
          titulo: "Dados do processo",
          campos: [
            { chave: "dib", rotulo: "DIB", tipo: "data", obrigatorio: true },
            { chave: "rmi", rotulo: "RMI", tipo: "moeda", obrigatorio: true, padrao: "1412.00" },
            { chave: "dataBase", rotulo: "Data da conta", tipo: "mes", obrigatorio: true },
          ],
        },
        {
          chave: "criterios",
          titulo: "Critérios",
          campos: [
            {
              chave: "indice",
              rotulo: "Índice de correção",
              tipo: "opcao",
              obrigatorio: true,
              padrao: "padrao",
              opcoes: [
                { valor: "padrao", rotulo: "Manual de Cálculos da JF", fonte: "Res. CJF 990/2026" },
                { valor: "titulo", rotulo: "Fixado pelo título", fonte: "coisa julgada" },
              ],
            },
            {
              chave: "jurosDoTitulo",
              rotulo: "Juros do título",
              tipo: "percentual",
              obrigatorio: false,
              padrao: "1",
              condicao: { campo: "indice", valores: ["titulo"] },
            },
            {
              chave: "decimoTerceiro",
              rotulo: "Incluir 13º",
              tipo: "booleano",
              obrigatorio: false,
              padrao: true,
            },
          ],
        },
        {
          chave: "lancamentos",
          titulo: "Valores já recebidos",
          campos: [
            {
              chave: "recebidos",
              rotulo: "Recebidos",
              tipo: "lista",
              obrigatorio: false,
              maxItens: 3,
              padrao: [
                { mes: "2024-01", valor: "100.00" },
                { mes: "2024-02", valor: "100.00" },
              ],
              itens: [
                { chave: "mes", rotulo: "Mês", tipo: "mes", obrigatorio: true },
                { chave: "valor", rotulo: "Valor", tipo: "moeda", obrigatorio: true },
              ],
            },
          ],
        },
      ],
    },
  ],
};

export const resultadoDeExemplo: ResultadoCalculo = {
  tipo: "previdenciario_atrasados",
  versaoRegras: "2026-12-01",
  titulo: "Atrasados previdenciários — exemplo",
  dataBase: "2026-10-31",
  situacao: "pronto",
  resumo: [
    { chave: "total", rotulo: "Total devido", valor: "48210.37", tipo: "moeda", destaque: true },
    { chave: "prescritas", rotulo: "Parcelas prescritas", valor: "2", tipo: "inteiro" },
  ],
  tabelas: [
    {
      chave: "mensal",
      titulo: "Parcelas mês a mês",
      colunas: [
        { chave: "mes", rotulo: "Competência", tipo: "mes" },
        { chave: "devido", rotulo: "Devido", tipo: "moeda", somar: true },
      ],
      linhas: [
        { valores: { mes: "2019-01", devido: "998.00" }, marca: "prescrita" },
        { valores: { mes: "2022-01", devido: "1212.00" }, marca: "normal" },
      ],
      totais: { devido: "2210.00" },
    },
    {
      chave: "honorarios",
      titulo: "Honorários",
      colunas: [
        { chave: "base", rotulo: "Base", tipo: "texto" },
        { chave: "percentual", rotulo: "Percentual", tipo: "percentual" },
      ],
      linhas: [{ valores: { base: "Condenação", percentual: "10" }, marca: "normal" }],
    },
  ],
  criterios: [
    { chave: "indice", rotulo: "Correção", escolha: "INPC", fonte: "Manual CJF", padrao: true },
    {
      chave: "juros",
      rotulo: "Juros",
      escolha: "1% ao mês",
      fonte: "título",
      padrao: false,
      porForcaDoTitulo: true,
    },
  ],
  indices: [
    {
      serie: "inpc",
      nome: "INPC",
      codigo: "188",
      fonte: "IBGE via SGS",
      valores: [{ mes: "2026-10", valor: "0.38" }],
    },
  ],
  avisos: ["Confira a DIB na carta de concessão."],
  fundamentos: ["Lei 8.213/91, art. 103"],
};

export const calculoDeExemplo: Calculo = {
  id: "0b8d7c55-0000-4000-8000-000000000001",
  tipo: "previdenciario_atrasados",
  versaoRegras: "2026-12-01",
  processoId: "0b8d7c55-0000-4000-8000-0000000000aa",
  clienteId: null,
  formulario: { dib: "2022-01-10", rmi: "1412.00", dataBase: "2026-10", indice: "padrao" },
  observacoes: null,
  ajustesDoCaco: [],
  resultado: resultadoDeExemplo,
  origem: "tela",
  criadoEm: "2026-12-20T13:00:00Z",
  refazId: null,
  arquivos: [],
};
