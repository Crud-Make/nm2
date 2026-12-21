import type { CampoDoCalculo, CatalogoDeCalculos, TipoDeCalculo } from "../../api/planilha";

// catálogo de exemplo dos alimentos e do cível (spec 094, cenários 17 a 24); nada com cara de caso real

const mes = (chave: string, rotulo: string, obrigatorio = true): CampoDoCalculo => ({
  chave,
  rotulo,
  tipo: "mes",
  obrigatorio,
});
const data = (chave: string, rotulo: string, obrigatorio = true): CampoDoCalculo => ({
  chave,
  rotulo,
  tipo: "data",
  obrigatorio,
});
const moeda = (chave: string, rotulo: string, obrigatorio = true): CampoDoCalculo => ({
  chave,
  rotulo,
  tipo: "moeda",
  obrigatorio,
});

const PERCENTUAIS = ["percentual_sm", "percentual_rendimentos"];

const alimentos: TipoDeCalculo = {
  tipo: "alimentos_atrasados",
  nome: "Atrasados de alimentos",
  area: "familia",
  versaoRegras: "2026-12-01",
  situacao: "pronto",
  grupos: [
    {
      chave: "processo",
      titulo: "Dados do processo",
      campos: [
        data("nascimento", "Nascimento do alimentando", false),
        data("ajuizamento", "Ajuizamento do cumprimento"),
      ],
    },
    {
      chave: "parametros",
      titulo: "Pensão fixada",
      campos: [
        {
          chave: "modalidade",
          rotulo: "Modalidade",
          tipo: "opcao",
          obrigatorio: true,
          padrao: "valor_fixo",
          opcoes: [
            { valor: "valor_fixo", rotulo: "Valor fixo em reais" },
            { valor: "percentual_sm", rotulo: "% do salário mínimo" },
            { valor: "percentual_rendimentos", rotulo: "% dos rendimentos", fonte: "Tema 192" },
          ],
        },
        {
          ...moeda("valor", "Valor da pensão"),
          condicao: { campo: "modalidade", valores: ["valor_fixo"] },
        },
        {
          chave: "percentual",
          rotulo: "Percentual",
          tipo: "percentual",
          obrigatorio: true,
          condicao: { campo: "modalidade", valores: PERCENTUAIS },
        },
        {
          chave: "diaVencimento",
          rotulo: "Dia do vencimento",
          tipo: "inteiro",
          obrigatorio: true,
          padrao: 10,
        },
        mes("inicio", "Primeira prestação"),
        mes("fim", "Última prestação"),
        {
          chave: "incideDecimoTerceiro",
          rotulo: "Incide sobre o 13º e o 1/3 de férias",
          tipo: "booleano",
          obrigatorio: false,
          padrao: true,
          condicao: { campo: "modalidade", valores: ["percentual_rendimentos"] },
        },
      ],
    },
    {
      chave: "lancamentos",
      titulo: "Lançamentos",
      campos: [
        {
          chave: "rendimentos",
          rotulo: "Rendimentos mês a mês",
          tipo: "lista",
          obrigatorio: true,
          maxItens: 600,
          condicao: { campo: "modalidade", valores: ["percentual_rendimentos"] },
          itens: [mes("mes", "Mês"), moeda("valor", "Rendimento")],
        },
        {
          chave: "pagamentos",
          rotulo: "Pagamentos feitos",
          tipo: "lista",
          obrigatorio: false,
          maxItens: 600,
          ajuda: "Sem prestação indicada, o pagamento vai na mais antiga em aberto (CC 355).",
          itens: [
            data("data", "Data"),
            moeda("valor", "Valor pago"),
            {
              chave: "indicada",
              rotulo: "Indicou a prestação",
              tipo: "booleano",
              obrigatorio: false,
            },
            {
              ...mes("prestacao", "Prestação indicada"),
              condicao: { campo: "indicada", valores: ["true"] },
            },
          ],
        },
      ],
    },
  ],
};

const civel: TipoDeCalculo = {
  tipo: "civel_atualizacao",
  nome: "Atualização de débito judicial",
  area: "civel",
  versaoRegras: "2026-12-01",
  situacao: "em_conferencia",
  grupos: [
    {
      chave: "parametros",
      titulo: "Parâmetros",
      campos: [
        data("dataFinal", "Data final do cálculo"),
        data("citacao", "Data da citação", false),
      ],
    },
    {
      chave: "lancamentos",
      titulo: "Parcelas e lançamentos",
      campos: [
        {
          chave: "parcelas",
          rotulo: "Parcelas da condenação",
          tipo: "lista",
          obrigatorio: true,
          maxItens: 30,
          padrao: [{ descricao: "Dano material" }],
          itens: [
            { chave: "descricao", rotulo: "Descrição", tipo: "texto", obrigatorio: true },
            moeda("valor", "Valor"),
            data("dataBase", "Data-base"),
            data("inicioCorrecao", "Início da correção", false),
            data("inicioJuros", "Início dos juros", false),
            data("arbitramento", "Data do arbitramento", false),
          ],
        },
        {
          chave: "pagamentos",
          rotulo: "Pagamentos parciais",
          tipo: "lista",
          obrigatorio: false,
          itens: [data("data", "Data"), moeda("valor", "Valor")],
        },
        {
          chave: "custas",
          rotulo: "Custas a ressarcir",
          tipo: "lista",
          obrigatorio: false,
          itens: [data("data", "Data"), moeda("valor", "Valor")],
        },
      ],
    },
    {
      chave: "criterios",
      titulo: "Critérios",
      campos: [
        {
          chave: "honorarios",
          rotulo: "Honorários",
          tipo: "percentual",
          obrigatorio: false,
          padrao: "10",
        },
        {
          chave: "multa523",
          rotulo: "Multa e honorários do art. 523",
          tipo: "booleano",
          obrigatorio: false,
        },
        {
          ...data("intimacao", "Intimação para pagar"),
          condicao: { campo: "multa523", valores: ["true"] },
        },
      ],
    },
  ],
};

// um tipo que o contrato ainda não calcula (a dosimetria fica para a v2), para o seletor mostrar desabilitado
const dosimetria: TipoDeCalculo = {
  tipo: "criminal_dosimetria",
  nome: "Dosimetria da pena",
  area: "criminal",
  versaoRegras: "2026-12-01",
  situacao: "em_conferencia",
  grupos: [{ chave: "parametros", titulo: "Parâmetros", campos: [data("fato", "Data do fato")] }],
};

export const catalogoDosTipos: CatalogoDeCalculos = {
  indicesDesatualizados: false,
  ultimoMesDeIndices: "2026-11",
  itens: [dosimetria, alimentos, civel],
};
