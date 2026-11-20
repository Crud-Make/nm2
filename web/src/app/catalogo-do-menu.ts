import { linkOptions } from "@tanstack/react-router";

import type { NomeDoIcone } from "./icones";
import type { Ambiente } from "./use-ambiente";

export type AmbienteDoItem = Ambiente | "ambos";
export type Bloco =
  | "Começo do dia"
  | "Casos"
  | "Trabalho técnico"
  | "Comercial"
  | "Gestão"
  | "Agentes de IA"
  | "Configurações";

const LINK_DO_PAINEL = linkOptions({ to: "/dashboard" });
const LINK_DA_CAIXA = linkOptions({
  to: "/caixa",
  search: { aba: "fila" },
  activeOptions: { includeSearch: false },
});
const LINK_DO_CHAT = linkOptions({ to: "/chat" });
const LINK_DA_AGENDA = linkOptions({ to: "/agenda" });
const LINK_DOS_PROCESSOS = linkOptions({ to: "/processos" });
const LINK_DA_CONTROLADORIA = linkOptions({ to: "/controladoria" });
const LINK_DAS_AUDIENCIAS = linkOptions({ to: "/audiencias" });
const LINK_DA_PRODUCAO = linkOptions({ to: "/producao-juridica" });
const LINK_DO_MINUTONM = linkOptions({ to: "/minutonm" });
const LINK_DOS_CALCULOS = linkOptions({ to: "/calculos" });
const LINK_DO_FUNIL = linkOptions({ to: "/funil-vendas" });
const LINK_DO_AGENTE = linkOptions({ to: "/agente" });
const LINK_DO_CONHECIMENTO = linkOptions({ to: "/conhecimento" });
const LINK_DAS_CONEXOES = linkOptions({ to: "/conexoes" });
const LINK_DOS_TEMPLATES = linkOptions({ to: "/templates" });
const LINK_DAS_CHAVES = linkOptions({ to: "/chaves" });
const LINK_DAS_RESPOSTAS = linkOptions({ to: "/respostas-rapidas" });
const LINK_DA_EQUIPE = linkOptions({ to: "/equipe" });
const LINK_DO_FINANCEIRO = linkOptions({ to: "/financeiro" });
const LINK_DO_MARKETING = linkOptions({ to: "/marketing" });
const LINK_DO_BI = linkOptions({ to: "/bi" });
const LINK_DO_CLICKNM = linkOptions({ to: "/clicknm" });

export type LinkDoMenu =
  | typeof LINK_DO_PAINEL
  | typeof LINK_DA_CAIXA
  | typeof LINK_DO_CHAT
  | typeof LINK_DA_AGENDA
  | typeof LINK_DOS_PROCESSOS
  | typeof LINK_DA_CONTROLADORIA
  | typeof LINK_DAS_AUDIENCIAS
  | typeof LINK_DA_PRODUCAO
  | typeof LINK_DO_MINUTONM
  | typeof LINK_DOS_CALCULOS
  | typeof LINK_DO_FUNIL
  | typeof LINK_DO_AGENTE
  | typeof LINK_DO_CONHECIMENTO
  | typeof LINK_DAS_CONEXOES
  | typeof LINK_DOS_TEMPLATES
  | typeof LINK_DAS_CHAVES
  | typeof LINK_DAS_RESPOSTAS
  | typeof LINK_DA_EQUIPE
  | typeof LINK_DO_FINANCEIRO
  | typeof LINK_DO_MARKETING
  | typeof LINK_DO_BI
  | typeof LINK_DO_CLICKNM;

export interface ItemDoMenu {
  id: string;
  rotulo: string;
  ambiente: AmbienteDoItem;
  bloco: Bloco;
  icone: NomeDoIcone;
  tela: boolean;
  lugar: "menu" | "configuracoes";
  soDono?: boolean;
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
  lugar?: ItemDoMenu["lugar"];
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
  item("agenda", "Agenda", "ambos", "Começo do dia", "agenda", false, {
    link: LINK_DA_AGENDA,
    caminho: "/agenda",
  }),
  item("caixa", "Caixa de entrada", "ambos", "Começo do dia", "caixa", true, {
    link: LINK_DA_CAIXA,
    caminho: "/caixa",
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
  // tarefas da equipe valem nos dois ambientes (spec 055)
  item("clicknm", "ClickNM", "ambos", "Gestão", "clicknm", true, {
    link: LINK_DO_CLICKNM,
    caminho: "/clicknm",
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
  item("respostas", "Respostas rápidas", "ambos", "Configurações", "templates", true, {
    lugar: "configuracoes",
    link: LINK_DAS_RESPOSTAS,
    caminho: "/respostas-rapidas",
  }),
  item("chaves", "Chaves", "ambos", "Configurações", "chaves", true, {
    lugar: "configuracoes",
    soDono: true,
    link: LINK_DAS_CHAVES,
    caminho: "/chaves",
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
    if (candidato.lugar !== "menu" || !pronto(candidato, dono)) continue;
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
