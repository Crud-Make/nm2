import { useQueries } from "@tanstack/react-query";

import { useArvore, useEquipe } from "../../api/arvore";
import { useTagsDoEspaco, useTiposDeTarefa } from "../../api/cadastros";
import type { Campo } from "../../api/campos";
import { camposDaLista } from "../../api/campos-valores";
import { statusDoNo } from "../../api/status";
import type { Espaco, Lista, Membro, Status, Tag, TipoTarefa } from "../../api/tipos";
import type { DonoVisualizacao } from "../../api/visualizacoes";
import type { Nomes } from "../lista/celula";

// o que o filtro, as colunas e as células precisam saber do nó: status, pessoas, tags, campos e listas
export interface DadosDoNo {
  listas: Lista[];
  status: Status[];
  // os status que valem em cada lista: o seletor de status da linha só oferece esses
  statusDaLista: ReadonlyMap<string, Status[]>;
  equipe: Membro[];
  tags: Tag[];
  campos: Campo[];
  tipos: TipoTarefa[];
  nomes: Nomes;
}

function todasAsListas(espacos: readonly Espaco[]): Lista[] {
  return espacos.flatMap((e) => [...e.listas, ...e.pastas.flatMap((p) => p.listas)]);
}

export function listasDoDono(espacos: readonly Espaco[], dono: DonoVisualizacao): Lista[] {
  const todas = todasAsListas(espacos);
  if (dono.tipo === "lista") return todas.filter((l) => l.id === dono.id);
  if (dono.tipo === "pasta") return todas.filter((l) => l.pastaId === dono.id);
  if (dono.tipo === "espaco") return todas.filter((l) => l.espacoId === dono.id);
  return todas;
}

function espacoDoDono(espacos: readonly Espaco[], dono: DonoVisualizacao) {
  if (dono.tipo === "espaco") return dono.id;
  if (dono.tipo === "escritorio") return undefined;
  return listasDoDono(espacos, dono)[0]?.espacoId;
}

// sem repetir: listas que herdam os mesmos status ou acrescentam o mesmo campo
function unicos<T extends { id: string }>(grupos: readonly (readonly T[] | undefined)[]): T[] {
  const porId = new Map<string, T>();
  for (const item of grupos.flatMap((g) => g ?? [])) porId.set(item.id, item);
  return [...porId.values()];
}

const mapa = <T extends { id: string; nome: string }>(itens: readonly T[]) =>
  new Map(itens.map((i) => [i.id, i.nome]));

export function useDadosDoNo(dono: DonoVisualizacao): DadosDoNo {
  const espacos = useArvore().data ?? [];
  const listas = listasDoDono(espacos, dono);
  const statusDaLista = useQueries({
    queries: listas.map((l) => statusDoNo("lista", l.id)),
    combine: (r) => new Map(listas.map((l, i) => [l.id, r[i]?.data?.itens ?? []])),
  });
  const status = unicos([...statusDaLista.values()]);
  const campos = useQueries({
    queries: listas.map((l) => camposDaLista(l.id)),
    combine: (r) => unicos<Campo>(r.map((q) => q.data)),
  });
  const equipe = useEquipe().data ?? [];
  const tags = useTagsDoEspaco(espacoDoDono(espacos, dono)).data ?? [];
  const tipos = useTiposDeTarefa().data ?? [];
  const nomes: Nomes = {
    status: mapa(status),
    listas: mapa(listas),
    pessoas: mapa(equipe),
    tipos: mapa(tipos),
    campos: new Map(campos.map((c) => [c.id, c])),
  };
  return { listas, status, statusDaLista, equipe, tags, campos, tipos, nomes };
}
