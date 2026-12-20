import type { CampoDoCalculo, CatalogoDeCalculos, TipoDeCalculo } from "../../api/planilha";

// catálogo de exemplo da execução e da prescrição (spec 094, cenários 30 a 34); nada com cara de caso real

const campo = (
  chave: string,
  rotulo: string,
  tipo: CampoDoCalculo["tipo"],
  obrigatorio = true,
): CampoDoCalculo => ({ chave, rotulo, tipo, obrigatorio });
const marca = (chave: string, rotulo: string): CampoDoCalculo => ({
  ...campo(chave, rotulo, "booleano", false),
  padrao: false,
});
const pena = (prefixo: string, rotulo: string): CampoDoCalculo[] => [
  campo(`${prefixo}Anos`, `${rotulo} (anos)`, "inteiro"),
  campo(`${prefixo}Meses`, "Meses", "inteiro", false),
  campo(`${prefixo}Dias`, "Dias", "inteiro", false),
];
const periodo = (chave: string, rotulo: string, maxItens: number): CampoDoCalculo => ({
  ...campo(chave, rotulo, "lista", false),
  maxItens,
  itens: [campo("inicio", "De", "data"), campo("fim", "Até", "data")],
});

const condenacoes: CampoDoCalculo = {
  ...campo("condenacoes", "Condenações", "lista"),
  maxItens: 30,
  padrao: [{ natureza: "reclusao", reincidencia: "primario" }],
  itens: [
    campo("processo", "Processo", "texto", false),
    campo("artigo", "Tipo penal (artigo)", "texto"),
    campo("dataFato", "Data do fato", "data"),
    ...pena("pena", "Pena"),
    {
      ...campo("natureza", "Reclusão ou detenção", "opcao"),
      opcoes: [
        { valor: "reclusao", rotulo: "Reclusão" },
        { valor: "detencao", rotulo: "Detenção" },
      ],
    },
    {
      ...campo("reincidencia", "Reincidência", "opcao"),
      opcoes: [
        { valor: "primario", rotulo: "Primário" },
        { valor: "reincidente", rotulo: "Reincidente" },
        { valor: "especifico", rotulo: "Reincidente específico" },
      ],
    },
    marca("violencia", "Violência ou grave ameaça"),
    marca("hediondo", "Hediondo ou equiparado"),
    marca("resultadoMorte", "Resultado morte"),
    marca("feminicidio", "Feminicídio"),
  ],
};

export const execucao: TipoDeCalculo = {
  tipo: "criminal_execucao",
  nome: "Execução da pena",
  area: "criminal",
  versaoRegras: "2026-12-15",
  situacao: "em_conferencia",
  grupos: [
    {
      chave: "processo",
      titulo: "Dados da execução",
      campos: [
        campo("inicioCumprimento", "Início do cumprimento (prisão)", "data"),
        campo("dataReferencia", "Data de referência do cálculo", "data"),
      ],
    },
    {
      chave: "lancamentos",
      titulo: "Condenações e lançamentos",
      campos: [
        condenacoes,
        periodo("detracoes", "Detração (prisão provisória)", 20),
        {
          ...campo("remicoes", "Remição", "lista", false),
          maxItens: 50,
          itens: [
            campo("data", "Declarada em", "data"),
            campo("dias", "Dias remidos", "inteiro"),
            marca("estimada", "Estimada (não declarada)"),
          ],
        },
        {
          ...campo("faltasGraves", "Faltas graves", "lista", false),
          maxItens: 20,
          itens: [campo("data", "Data da falta", "data"), marca("homologada", "Homologada")],
        },
      ],
    },
    {
      chave: "criterios",
      titulo: "Critérios",
      campos: [
        {
          ...campo("modoContagem", "Modo de contagem", "opcao"),
          padrao: "calendario",
          opcoes: [
            { valor: "calendario", rotulo: "Calendário (CP arts. 10 e 11)", fonte: "CP art. 10" },
            { valor: "dias", rotulo: "Dias, como o SEEU (365/30)" },
          ],
        },
      ],
    },
    { chave: "observacoes", titulo: "Observações", campos: [] },
  ],
};

export const prescricao: TipoDeCalculo = {
  tipo: "criminal_prescricao",
  nome: "Prescrição",
  area: "criminal",
  versaoRegras: "2026-12-15",
  situacao: "pronto",
  grupos: [
    {
      chave: "parametros",
      titulo: "Crime e pena",
      campos: [
        campo("dataFato", "Data do fato", "data"),
        ...pena("penaMaxima", "Pena máxima cominada"),
        ...pena("penaAplicada", "Pena aplicada"),
        marca("menor21", "Menor de 21 anos no fato"),
        marca("maior70", "Maior de 70 anos na sentença"),
      ],
    },
    {
      chave: "lancamentos",
      titulo: "Marcos",
      campos: [
        {
          ...campo("marcos", "Marcos interruptivos", "lista"),
          maxItens: 10,
          itens: [
            {
              ...campo("marco", "Marco", "opcao"),
              opcoes: [
                { valor: "denuncia", rotulo: "Recebimento da denúncia", fonte: "CP art. 117, I" },
                { valor: "sentenca", rotulo: "Publicação da sentença", fonte: "CP art. 117, IV" },
              ],
            },
            campo("data", "Data", "data"),
          ],
        },
        periodo("suspensoes", "Suspensões do prazo", 10),
      ],
    },
    { chave: "observacoes", titulo: "Observações", campos: [] },
  ],
};

export const catalogoCriminal: CatalogoDeCalculos = {
  indicesDesatualizados: false,
  ultimoMesDeIndices: "2026-11",
  itens: [execucao, prescricao],
};
