import { useQuery } from "@tanstack/react-query";

import { cliente } from "@/api/cliente";
import { exigir } from "@/api/erro";
import type { components } from "@/api/esquema";

import { chaves } from "./chaves";

// o que a regra de tarefa lê do ClickNM (spec 055): a árvore, os status do nó, a equipe e as tags do espaço

export type EspacoDaArvore = components["schemas"]["EspacoClickNM"];
export type NoTipo = "espaco" | "pasta" | "lista";

const ROTA = { espaco: "espacos", pasta: "pastas", lista: "listas" } as const;

export function useArvore() {
  return useQuery({
    queryKey: chaves.arvore,
    queryFn: async () => exigir(await cliente.GET("/v1/clicknm/arvore"), "ver a árvore").espacos,
  });
}

// sem nó escolhido, espera
export function useStatusDoNo(noTipo: NoTipo | undefined, id: string | undefined) {
  return useQuery({
    queryKey: chaves.status(noTipo ?? "", id ?? ""),
    enabled: noTipo !== undefined && id !== undefined,
    queryFn: async () => {
      const r = await cliente.GET("/v1/clicknm/{donoTipo}/{id}/status", {
        params: { path: { donoTipo: ROTA[noTipo ?? "lista"], id: id ?? "" } },
      });
      return exigir(r, "ver os status").itens;
    },
  });
}

export function useEquipe() {
  return useQuery({
    queryKey: chaves.equipe,
    queryFn: async () => exigir(await cliente.GET("/v1/usuarios"), "listar a equipe").itens,
  });
}

export function useTagsDoEspaco(espacoId: string | undefined) {
  return useQuery({
    queryKey: chaves.tags(espacoId ?? ""),
    enabled: espacoId !== undefined,
    queryFn: async () => {
      const r = await cliente.GET("/v1/clicknm/espacos/{id}/tags", {
        params: { path: { id: espacoId ?? "" } },
      });
      return exigir(r, "ver as tags").itens;
    },
  });
}

export interface NoDaArvore {
  tipo: NoTipo;
  id: string;
  nome: string;
  espacoId: string;
}

// a árvore achatada na ordem da barra do ClickNM: espaço, pastas com as listas, listas soltas
export function nosDe(espacos: EspacoDaArvore[]): NoDaArvore[] {
  return espacos.flatMap((e) => [
    { tipo: "espaco" as const, id: e.id, nome: e.nome, espacoId: e.id },
    ...e.pastas.flatMap((p) => [
      {
        tipo: "pasta" as const,
        id: p.id,
        nome: `${e.nome} / ${p.nome}`,
        espacoId: e.id,
      },
      ...p.listas.map((l) => ({
        tipo: "lista" as const,
        id: l.id,
        nome: `${e.nome} / ${p.nome} / ${l.nome}`,
        espacoId: e.id,
      })),
    ]),
    ...e.listas.map((l) => ({
      tipo: "lista" as const,
      id: l.id,
      nome: `${e.nome} / ${l.nome}`,
      espacoId: e.id,
    })),
  ]);
}

// as pastas de sprints (055-J): as que têm alguma lista de sprint
export function pastasDeSprints(espacos: EspacoDaArvore[]) {
  return espacos.flatMap((e) =>
    e.pastas
      .filter((p) => p.listas.some((l) => l.sprint !== undefined))
      .map((p) => ({ id: p.id, nome: `${e.nome} / ${p.nome}` })),
  );
}
