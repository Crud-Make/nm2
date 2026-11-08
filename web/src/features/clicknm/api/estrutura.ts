import { useMutation, useQuery } from "@tanstack/react-query";

import { cliente } from "@/api/cliente";
import { ErroDaApi, exigir } from "@/api/erro";
import type { components } from "@/api/esquema";

import { chaves } from "./chaves";
import { chaveNova, texto, useReler } from "./comum";
import { ROTA_DO_DONO, type DonoTipo } from "./tipos";

export type ModeloEstrutura = components["schemas"]["ModeloEstrutura"];
export type ItemLixeira = components["schemas"]["ItemLixeira"];

// o nó da árvore em que se age: arquivar, apagar, restaurar, duplicar, salvar como template (055-A2)
export interface Alvo {
  tipo: DonoTipo;
  id: string;
}

const caminho = (alvo: Alvo) => ({ donoTipo: ROTA_DO_DONO[alvo.tipo], id: alvo.id });

export interface Conteudo {
  pastas: number;
  listas: number;
  tarefas: number;
}

// o 409 do apagar traz o que há dentro do nó, para a pessoa confirmar antes de apagar tudo
export class ErroDoApagar extends ErroDaApi {
  readonly conteudo: Conteudo | undefined;

  constructor(status: number, corpo: unknown) {
    super(status, texto(corpo, "title"), "apagar");
    this.conteudo = status === 409 ? contagem(corpo) : undefined;
  }
}

function numero(corpo: unknown, nome: string): number {
  if (typeof corpo !== "object" || corpo === null) return 0;
  const v: unknown = Reflect.get(corpo, nome);
  return typeof v === "number" ? v : 0;
}

function contagem(corpo: unknown): Conteudo {
  return {
    pastas: numero(corpo, "pastas"),
    listas: numero(corpo, "listas"),
    tarefas: numero(corpo, "tarefas"),
  };
}

const escritas = {
  arquivar: async ({ alvo, arquivar }: { alvo: Alvo; arquivar: boolean }) => {
    const params = { path: caminho(alvo), header: chaveNova() };
    if (arquivar) {
      return exigir(
        await cliente.PUT("/v1/clicknm/{donoTipo}/{id}/arquivar", { params }),
        "arquivar",
      );
    }
    const r = await cliente.PUT("/v1/clicknm/{donoTipo}/{id}/desarquivar", { params });
    return exigir(r, "desarquivar");
  },
  apagar: async ({ alvo, confirmar }: { alvo: Alvo; confirmar: boolean }) => {
    const { error, response } = await cliente.DELETE("/v1/clicknm/{donoTipo}/{id}", {
      params: { path: caminho(alvo), query: confirmar ? { confirmar: true } : {} },
    });
    if (!response.ok) throw new ErroDoApagar(response.status, error);
  },
  restaurar: async (alvo: Alvo) =>
    exigir(
      await cliente.POST("/v1/clicknm/{donoTipo}/{id}/restaurar", {
        params: { path: caminho(alvo), header: chaveNova() },
      }),
      "restaurar",
    ),
  duplicar: async ({ alvo, comTarefas }: { alvo: Alvo; comTarefas: boolean }) =>
    exigir(
      await cliente.POST("/v1/clicknm/{donoTipo}/{id}/duplicar", {
        params: { path: caminho(alvo), header: chaveNova() },
        body: { comTarefas },
      }),
      "duplicar",
    ),
  salvarComoTemplate: async ({ alvo, nome }: { alvo: Alvo; nome: string }) =>
    exigir(
      await cliente.POST("/v1/clicknm/{donoTipo}/{id}/salvar-como-template", {
        params: { path: caminho(alvo), header: chaveNova() },
        body: { nome },
      }),
      "salvar como template",
    ),
};

// tudo relê o ClickNM: árvore, lixeira e templates moram sob ["clicknm"]
export function useEscritasDoNo() {
  const reler = useReler();
  return {
    arquivar: useMutation({ mutationFn: escritas.arquivar, onSuccess: reler }),
    apagar: useMutation({ mutationFn: escritas.apagar, onSuccess: reler }),
    duplicar: useMutation({ mutationFn: escritas.duplicar, onSuccess: reler }),
    salvarComoTemplate: useMutation({ mutationFn: escritas.salvarComoTemplate, onSuccess: reler }),
  };
}

export function useRestaurarNo() {
  return useMutation({ mutationFn: escritas.restaurar, onSuccess: useReler() });
}

export function useModelosEstrutura(tipo: DonoTipo) {
  return useQuery({
    queryKey: chaves.modelosEstrutura(tipo),
    queryFn: async () =>
      exigir(
        await cliente.GET("/v1/clicknm/modelos-estrutura", { params: { query: { tipo } } }),
        "ver templates",
      ).itens,
  });
}

export function useLixeira() {
  return useQuery({
    queryKey: chaves.lixeira,
    queryFn: async () => exigir(await cliente.GET("/v1/clicknm/lixeira"), "ver a lixeira").itens,
  });
}
