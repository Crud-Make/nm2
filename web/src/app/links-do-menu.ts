import { linkOptions } from "@tanstack/react-router";

export const LINK_DO_PAINEL = linkOptions({ to: "/dashboard" });
export const LINK_DA_CAIXA = linkOptions({
  to: "/caixa",
  search: { aba: "fila" },
  activeOptions: { includeSearch: false },
});
export const LINK_DOS_CONTATOS = linkOptions({ to: "/contatos" });
export const LINK_DO_CHAT = linkOptions({ to: "/chat" });
export const LINK_DA_AGENDA = linkOptions({ to: "/agenda" });
export const LINK_DOS_PROCESSOS = linkOptions({ to: "/processos" });
export const LINK_DA_CONTROLADORIA = linkOptions({ to: "/controladoria" });
export const LINK_DAS_AUDIENCIAS = linkOptions({ to: "/audiencias" });
export const LINK_DA_PRODUCAO = linkOptions({ to: "/producao-juridica" });
export const LINK_DO_MINUTONM = linkOptions({ to: "/minutonm" });
export const LINK_DOS_CALCULOS = linkOptions({ to: "/calculos" });
export const LINK_DO_FUNIL = linkOptions({ to: "/funil-vendas" });
export const LINK_DO_AGENTE = linkOptions({ to: "/agente" });
export const LINK_DO_CONHECIMENTO = linkOptions({ to: "/conhecimento" });
export const LINK_DAS_CONEXOES = linkOptions({ to: "/conexoes" });
export const LINK_DOS_TEMPLATES = linkOptions({ to: "/templates" });
export const LINK_DO_GERAL = linkOptions({ to: "/configuracoes" });
export const LINK_DOS_CUSTOS = linkOptions({ to: "/custos" });
export const LINK_DOS_GASTOS_DA_IA = linkOptions({ to: "/gastos-da-ia" });
export const LINK_DAS_LISTAS = linkOptions({ to: "/listas" });
export const LINK_DAS_RESPOSTAS = linkOptions({ to: "/respostas-rapidas" });
export const LINK_DA_EQUIPE = linkOptions({ to: "/equipe" });
export const LINK_DO_FINANCEIRO = linkOptions({ to: "/financeiro" });
export const LINK_DO_MARKETING = linkOptions({ to: "/marketing" });
export const LINK_DO_BI = linkOptions({ to: "/bi" });
export const LINK_DO_CLICKNM = linkOptions({ to: "/clicknm" });

export type LinkDoMenu =
  | typeof LINK_DO_PAINEL
  | typeof LINK_DA_CAIXA
  | typeof LINK_DOS_CONTATOS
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
  | typeof LINK_DO_GERAL
  | typeof LINK_DOS_CUSTOS
  | typeof LINK_DOS_GASTOS_DA_IA
  | typeof LINK_DAS_LISTAS
  | typeof LINK_DAS_RESPOSTAS
  | typeof LINK_DA_EQUIPE
  | typeof LINK_DO_FINANCEIRO
  | typeof LINK_DO_MARKETING
  | typeof LINK_DO_BI
  | typeof LINK_DO_CLICKNM;
