import type { CategoriaProducao, TipoProducao } from "../api/tipos";
import type { NomeDoIcone } from "./icones";

export interface Categoria {
  valor: CategoriaProducao;
  aba: string;
  icone: NomeDoIcone;
  titulo: string;
  texto: string;
  exemplo: string;
  gerar: string;
  tipos: readonly string[];
  // os modelos com {{marcadores}} continuam: petição ou documento
  modelos: TipoProducao;
}

// spec 090, item 1: a aba vira a categoria; os tipos são os da spec
const PETICAO: Categoria = {
  valor: "peticao",
  aba: "Petição com IA",
  icone: "caneta",
  titulo: "Crie sua petição com IA",
  texto:
    "Descreva o que deseja e deixe a Caco elaborar uma petição com base na jurisprudência e na sua estratégia.",
  exemplo:
    "Exemplo: Elabore uma petição inicial de benefício por incapacidade, com pedido de tutela de urgência...",
  gerar: "Gerar Petição",
  tipos: ["Petição inicial", "Manifestação", "Recurso", "Contestação", "Réplica", "Outra peça"],
  modelos: "peticao",
};

export const CATEGORIAS: readonly Categoria[] = [
  PETICAO,
  {
    valor: "contrato",
    aba: "Contratos",
    icone: "documento",
    titulo: "Crie seu contrato com IA",
    texto:
      "Descreva o acordo e deixe a Caco redigir o contrato com os dados do cliente já cadastrados.",
    exemplo: "Exemplo: Contrato de honorários de 30% sobre o êxito em ação previdenciária...",
    gerar: "Gerar Contrato",
    tipos: ["Contrato de honorários", "Prestação de serviços", "Acordo", "Outro contrato"],
    modelos: "documento",
  },
  {
    valor: "documento",
    aba: "Documentos Jurídicos",
    icone: "documento",
    titulo: "Crie seu documento com IA",
    texto:
      "Procurações, declarações, requerimentos e termos redigidos pela Caco com a qualificação do cliente.",
    exemplo: "Exemplo: Procuração com poderes para o foro em geral e para representar no INSS...",
    gerar: "Gerar Documento",
    tipos: ["Procuração", "Declaração", "Requerimento", "Termo", "Autorização", "Outro documento"],
    modelos: "documento",
  },
  {
    valor: "oficio",
    aba: "Ofícios e Comunicações",
    icone: "envelope",
    titulo: "Crie seu ofício com IA",
    texto:
      "Ofícios, notificações extrajudiciais e comunicações redigidos pela Caco a partir do caso.",
    exemplo: "Exemplo: Ofício ao INSS solicitando cópia integral do processo administrativo...",
    gerar: "Gerar Ofício",
    tipos: [
      "Ofício",
      "Notificação extrajudicial",
      "Comunicação institucional",
      "Solicitação administrativa",
    ],
    modelos: "documento",
  },
  {
    valor: "outro",
    aba: "Outros Documentos",
    icone: "escudo",
    titulo: "Crie seu parecer com IA",
    texto:
      "Pareceres, relatórios e documentos personalizados redigidos pela Caco com base no que você anexar.",
    exemplo: "Exemplo: Parecer sobre a viabilidade de revisão da vida toda para o cliente...",
    gerar: "Gerar Documento",
    tipos: ["Parecer jurídico", "Relatório", "Documento personalizado"],
    modelos: "documento",
  },
];

export function categoriaDe(valor: CategoriaProducao): Categoria {
  return CATEGORIAS.find((c) => c.valor === valor) ?? PETICAO;
}

export interface Atalho {
  rotulo: string;
  icone: NomeDoIcone;
  categoria: CategoriaProducao;
  tipo: string;
}

export const ATALHOS: readonly Atalho[] = [
  { rotulo: "Nova Petição", icone: "caneta", categoria: "peticao", tipo: "Petição inicial" },
  {
    rotulo: "Novo Contrato",
    icone: "documento",
    categoria: "contrato",
    tipo: "Contrato de honorários",
  },
  { rotulo: "Ofício", icone: "envelope", categoria: "oficio", tipo: "Ofício" },
  { rotulo: "Procuração", icone: "pessoas", categoria: "documento", tipo: "Procuração" },
  { rotulo: "Declaração", icone: "documento", categoria: "documento", tipo: "Declaração" },
  { rotulo: "Parecer Jurídico", icone: "predio", categoria: "outro", tipo: "Parecer jurídico" },
];
