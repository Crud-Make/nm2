import type { NomeDoIcone } from "./icones";
import type { Ambiente } from "./use-ambiente";
import {
  LINK_DO_PAINEL,
  LINK_DA_CAIXA,
  LINK_DO_CHAT,
  LINK_DA_AGENDA,
  LINK_DOS_PROCESSOS,
  LINK_DA_CONTROLADORIA,
  LINK_DAS_AUDIENCIAS,
  LINK_DA_PRODUCAO,
  LINK_DO_MINUTONM,
  LINK_DOS_CALCULOS,
  LINK_DO_FUNIL,
  LINK_DO_AGENTE,
  LINK_DO_CONHECIMENTO,
  LINK_DAS_CONEXOES,
  LINK_DOS_TEMPLATES,
  LINK_DOS_GASTOS_DA_IA,
  LINK_DOS_CUSTOS,
  LINK_DAS_LISTAS,
  LINK_DO_GERAL,
  LINK_DAS_RESPOSTAS,
  LINK_DA_EQUIPE,
  LINK_DO_FINANCEIRO,
  LINK_DO_MARKETING,
  LINK_DO_BI,
  LINK_DOS_CONTATOS,
  type LinkDoMenu,
} from "./links-do-menu";

export type AmbienteDoItem = Ambiente | "ambos";
export type Bloco =
  | "Começo do dia"
  | "Casos"
  | "Trabalho técnico"
  | "Comercial"
  | "Gestão"
  | "Agentes de IA"
  | "Configurações";

export interface ItemDoMenu {
  id: string;
  rotulo: string;
  ambiente: AmbienteDoItem;
  bloco: Bloco;
  icone: NomeDoIcone;
  tela: boolean;
  lugar: "menu" | "configuracoes";
  soDono?: boolean;
  soAdmin?: boolean;
  // fora da lista do menu, mas a tela continua (ex.: MinutoNM, aberta pela Produção Jurídica)
  foraDoMenu?: boolean;
  caminho?: string;
  link?: LinkDoMenu;
}

export interface ItemPronto extends ItemDoMenu {
  caminho: string;
  link: LinkDoMenu;
}

interface Extra {
  link?: LinkDoMenu;
  caminho?: string;
  soDono?: boolean;
  soAdmin?: boolean;
  lugar?: ItemDoMenu["lugar"];
  foraDoMenu?: boolean;
}

function item(
  id: string,
  rotulo: string,
  ambiente: AmbienteDoItem,
  bloco: Bloco,
  icone: NomeDoIcone,
  tela: boolean,
  extra?: Extra,
): ItemDoMenu {
  return { id, rotulo, ambiente, bloco, icone, tela, lugar: "menu", ...extra };
}

// ordem do NM ONE; tela false some até o módulo existir (spec 032, cenário 4).
// Agentes de IA é bloco próprio, nos dois ambientes, depois dos do ambiente (Thiago, 30/10)
export const ITENS_DO_MENU: readonly ItemDoMenu[] = [
  item("painel", "Meu Painel", "ambos", "Começo do dia", "painel", true, {
    link: LINK_DO_PAINEL,
    caminho: "/dashboard",
  }),
  item("agenda", "Agenda", "ambos", "Começo do dia", "agenda", true, {
    link: LINK_DA_AGENDA,
    caminho: "/agenda",
  }),
  item("caixa", "Caixa de entrada", "ambos", "Começo do dia", "caixa", true, {
    link: LINK_DA_CAIXA,
    caminho: "/caixa",
  }),
  item("contatos", "Contatos", "ambos", "Começo do dia", "equipe", true, {
    link: LINK_DOS_CONTATOS,
    caminho: "/contatos",
  }),
  item("chat", "Chat", "empresarial", "Começo do dia", "chat", true, {
    link: LINK_DO_CHAT,
    caminho: "/chat",
  }),
  item("controladoria", "Controladoria", "juridico", "Casos", "controladoria", true, {
    link: LINK_DA_CONTROLADORIA,
    caminho: "/controladoria",
  }),
  item("processos", "Processos", "juridico", "Casos", "processos", true, {
    link: LINK_DOS_PROCESSOS,
    caminho: "/processos",
  }),
  item("audiencias", "Audiências", "juridico", "Casos", "audiencias", true, {
    link: LINK_DAS_AUDIENCIAS,
    caminho: "/audiencias",
  }),
  item("producao", "Produção Jurídica", "juridico", "Trabalho técnico", "producao", true, {
    link: LINK_DA_PRODUCAO,
    caminho: "/producao-juridica",
  }),
  item("minutonm", "MinutoNM", "juridico", "Trabalho técnico", "minutonm", true, {
    link: LINK_DO_MINUTONM,
    caminho: "/minutonm",
    foraDoMenu: true,
  }),
  item("calculos", "Cálculos", "juridico", "Trabalho técnico", "calculos", true, {
    link: LINK_DOS_CALCULOS,
    caminho: "/calculos",
  }),
  item("funil", "Funil de Vendas", "empresarial", "Comercial", "funil", true, {
    link: LINK_DO_FUNIL,
    caminho: "/funil-vendas",
  }),
  item("marketing", "Marketing e Vendas", "empresarial", "Comercial", "marketing", true, {
    link: LINK_DO_MARKETING,
    caminho: "/marketing",
  }),
  item("financeiro", "Financeiro", "empresarial", "Gestão", "financeiro", true, {
    link: LINK_DO_FINANCEIRO,
    caminho: "/financeiro",
  }),
  item("bi", "Business Intelligence", "empresarial", "Gestão", "bi", true, {
    link: LINK_DO_BI,
    caminho: "/bi",
  }),
  item("equipe", "Equipe", "empresarial", "Gestão", "equipe", true, {
    link: LINK_DA_EQUIPE,
    caminho: "/equipe",
  }),
  item("agente", "Agente", "ambos", "Agentes de IA", "agente", true, {
    link: LINK_DO_AGENTE,
    caminho: "/agente",
  }),
  item("conhecimento", "Conhecimento", "ambos", "Agentes de IA", "conhecimento", true, {
    link: LINK_DO_CONHECIMENTO,
    caminho: "/conhecimento",
  }),
  item("conexoes", "Conexões", "ambos", "Agentes de IA", "conexoes", true, {
    link: LINK_DAS_CONEXOES,
    caminho: "/conexoes",
  }),
  item("templates", "Templates", "ambos", "Agentes de IA", "templates", true, {
    link: LINK_DOS_TEMPLATES,
    caminho: "/templates",
  }),
  item("gastos-ia", "Gastos da IA", "ambos", "Agentes de IA", "financeiro", true, {
    link: LINK_DOS_GASTOS_DA_IA,
    caminho: "/gastos-da-ia",
    soAdmin: true,
  }),
  item("geral", "Geral", "ambos", "Configurações", "engrenagem", true, {
    lugar: "configuracoes",
    link: LINK_DO_GERAL,
    caminho: "/configuracoes",
  }),
  item("respostas", "Respostas rápidas", "ambos", "Configurações", "templates", true, {
    lugar: "configuracoes",
    link: LINK_DAS_RESPOSTAS,
    caminho: "/respostas-rapidas",
  }),
  item("custos", "Custos", "ambos", "Configurações", "financeiro", true, {
    lugar: "configuracoes",
    link: LINK_DOS_CUSTOS,
    caminho: "/custos",
  }),
  item("listas", "Listas", "ambos", "Configurações", "engrenagem", true, {
    lugar: "configuracoes",
    link: LINK_DAS_LISTAS,
    caminho: "/listas",
  }),
];

function caminhoEh(atual: string, caminho: string) {
  return atual === caminho || atual.startsWith(`${caminho}/`);
}

function pronto(candidato: ItemDoMenu, dono: boolean): candidato is ItemPronto {
  return (
    candidato.tela &&
    candidato.link !== undefined &&
    candidato.caminho !== undefined &&
    (dono || candidato.soDono !== true)
  );
}

export interface BlocoVisivel {
  nome: Bloco;
  itens: ItemPronto[];
}

export function blocosVisiveis(
  ambiente: Ambiente,
  dono: boolean,
  itens: readonly ItemDoMenu[] = ITENS_DO_MENU,
): BlocoVisivel[] {
  const blocos: BlocoVisivel[] = [];
  for (const candidato of itens) {
    if (candidato.lugar !== "menu" || candidato.foraDoMenu || !pronto(candidato, dono)) continue;
    if (candidato.ambiente !== "ambos" && candidato.ambiente !== ambiente) continue;
    const ultimo = blocos.at(-1);
    if (ultimo && ultimo.nome === candidato.bloco) ultimo.itens.push(candidato);
    else blocos.push({ nome: candidato.bloco, itens: [candidato] });
  }
  return blocos;
}

export function itensDeConfiguracao(
  dono: boolean,
  itens: readonly ItemDoMenu[] = ITENS_DO_MENU,
): ItemPronto[] {
  return itens.filter(
    (candidato): candidato is ItemPronto =>
      candidato.lugar === "configuracoes" && pronto(candidato, dono),
  );
}

// null = a tela serve aos dois ambientes, e a escolha da pessoa permanece
export function ambienteDaTela(
  caminho: string,
  itens: readonly ItemDoMenu[] = ITENS_DO_MENU,
): Ambiente | null {
  const achado = itens.find(
    (candidato) =>
      candidato.tela &&
      candidato.caminho !== undefined &&
      caminhoEh(caminho, candidato.caminho) &&
      candidato.ambiente !== "ambos",
  );
  return achado?.ambiente === "juridico" || achado?.ambiente === "empresarial"
    ? achado.ambiente
    : null;
}
