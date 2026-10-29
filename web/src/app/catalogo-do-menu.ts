import { linkOptions } from "@tanstack/react-router";
import type { ComponentType } from "react";

import {
  IconeAgenda,
  IconeAgente,
  IconeCaixa,
  IconeChaves,
  IconeConexoes,
  IconeConhecimento,
  IconeMinutoNM,
  IconeProcessos,
  IconeTemplates,
} from "./icones";

export type IdDoGrupo = "atendimento" | "crm" | "juridico" | "agentes" | "canais" | "plataforma";

// a caixa abre na aba "fila" e fica marcada em qualquer aba (includeSearch: false)
const LINK_DA_CAIXA = linkOptions({
  to: "/caixa",
  search: { aba: "fila" },
  activeOptions: { includeSearch: false },
});
const LINK_DAS_CONEXOES = linkOptions({ to: "/conexoes" });
const LINK_DOS_TEMPLATES = linkOptions({ to: "/templates" });
const LINK_DO_AGENTE = linkOptions({ to: "/agente" });
const LINK_DO_CONHECIMENTO = linkOptions({ to: "/conhecimento" });
const LINK_DO_MINUTONM = linkOptions({ to: "/minutonm" });
const LINK_DAS_CHAVES = linkOptions({ to: "/chaves" });
const LINK_DOS_PROCESSOS = linkOptions({ to: "/processos" });
// /agenda só redireciona para /conexoes (router.tsx): sem tela própria, o item fica tela: false
const LINK_DA_AGENDA = linkOptions({ to: "/agenda" });

// ReturnType<typeof linkOptions> sai unknown (a função é genérica); a união mantém o tipo de cada rota
export type LinkDoMenu =
  | typeof LINK_DA_CAIXA
  | typeof LINK_DAS_CONEXOES
  | typeof LINK_DOS_TEMPLATES
  | typeof LINK_DO_AGENTE
  | typeof LINK_DO_CONHECIMENTO
  | typeof LINK_DO_MINUTONM
  | typeof LINK_DA_AGENDA
  | typeof LINK_DAS_CHAVES
  | typeof LINK_DOS_PROCESSOS;

export interface ItemDoMenu {
  id:
    | "caixa"
    | "agenda"
    | "agente"
    | "conhecimento"
    | "minutonm"
    | "conexoes"
    | "templates"
    | "chaves"
    | "processos";
  rotulo: string;
  link: LinkDoMenu;
  Icone: ComponentType;
  // false = sem tela pronta, o item não aparece
  tela: boolean;
  // só o dono da plataforma vê (spec 025, cenário 9)
  soDono?: boolean;
}

export interface GrupoDoMenu {
  id: IdDoGrupo;
  titulo: string;
  itens: readonly ItemDoMenu[];
}

// ordem fixa da spec 014; o CRM entra sozinho quando ganhar a primeira tela
export const GRUPOS_DO_MENU: readonly GrupoDoMenu[] = [
  {
    id: "atendimento",
    titulo: "Atendimento",
    itens: [
      {
        id: "caixa",
        rotulo: "Caixa de entrada",
        link: LINK_DA_CAIXA,
        Icone: IconeCaixa,
        tela: true,
      },
      { id: "agenda", rotulo: "Agenda", link: LINK_DA_AGENDA, Icone: IconeAgenda, tela: false },
    ],
  },
  { id: "crm", titulo: "CRM", itens: [] },
  {
    id: "juridico",
    titulo: "Jurídico",
    itens: [
      {
        id: "processos",
        rotulo: "Processos",
        link: LINK_DOS_PROCESSOS,
        Icone: IconeProcessos,
        tela: true,
      },
      {
        id: "minutonm",
        rotulo: "MinutoNM",
        link: LINK_DO_MINUTONM,
        Icone: IconeMinutoNM,
        tela: true,
      },
    ],
  },
  {
    id: "agentes",
    titulo: "Agentes de IA",
    itens: [
      { id: "agente", rotulo: "Agente", link: LINK_DO_AGENTE, Icone: IconeAgente, tela: true },
      {
        id: "conhecimento",
        rotulo: "Conhecimento",
        link: LINK_DO_CONHECIMENTO,
        Icone: IconeConhecimento,
        tela: true,
      },
    ],
  },
  {
    id: "canais",
    titulo: "Canais",
    itens: [
      {
        id: "conexoes",
        rotulo: "Conexões",
        link: LINK_DAS_CONEXOES,
        Icone: IconeConexoes,
        tela: true,
      },
      {
        id: "templates",
        rotulo: "Templates",
        link: LINK_DOS_TEMPLATES,
        Icone: IconeTemplates,
        tela: true,
      },
    ],
  },
  {
    id: "plataforma",
    titulo: "Plataforma",
    itens: [
      {
        id: "chaves",
        rotulo: "Chaves",
        link: LINK_DAS_CHAVES,
        Icone: IconeChaves,
        tela: true,
        soDono: true,
      },
    ],
  },
];

export function gruposVisiveis(
  donoPlataforma: boolean,
  grupos: readonly GrupoDoMenu[] = GRUPOS_DO_MENU,
): GrupoDoMenu[] {
  const visivel = (item: ItemDoMenu) => item.tela && (donoPlataforma || item.soDono !== true);
  return grupos
    .map((grupo) => ({ ...grupo, itens: grupo.itens.filter(visivel) }))
    .filter((grupo) => grupo.itens.length > 0);
}
