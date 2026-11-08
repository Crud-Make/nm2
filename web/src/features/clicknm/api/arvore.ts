import { keepPreviousData, useMutation, useQuery } from "@tanstack/react-query";

import { cliente } from "@/api/cliente";
import { exigir } from "@/api/erro";

import { chaves } from "./chaves";
import { chaveNova, useReler } from "./comum";
import type { Posicao } from "./tipos";

export interface DadosDoEspaco {
  nome: string;
  cor: string;
  privado: boolean;
  membros: string[];
}

export interface DadosDaPasta {
  nome: string;
  cor: string;
}

export interface NovaLista extends DadosDaPasta {
  espacoId: string;
  pastaId?: string;
}

// sem pedir, a árvore não desce nos nós arquivados (055-A2); com pedido, vêm marcados
export function useArvore(incluirArquivados = false) {
  return useQuery({
    queryKey: incluirArquivados ? [...chaves.arvore, "arquivados"] : chaves.arvore,
    queryFn: async () => {
      const params = incluirArquivados ? { query: { incluirArquivados } } : {};
      return exigir(await cliente.GET("/v1/clicknm/arvore", { params }), "ver a árvore").espacos;
    },
    placeholderData: keepPreviousData,
  });
}

// "Começar de um template" (055-A2): sem ele, nasce em branco
interface ComModelo {
  modeloEstruturaId?: string;
}

export function useEquipe() {
  return useQuery({
    queryKey: chaves.equipe,
    queryFn: async () => exigir(await cliente.GET("/v1/usuarios"), "listar equipe").itens,
  });
}

const criar = {
  espaco: async (corpo: DadosDoEspaco & ComModelo) =>
    exigir(
      await cliente.POST("/v1/clicknm/espacos", { params: { header: chaveNova() }, body: corpo }),
      "criar espaço",
    ),
  pasta: async ({ espacoId, ...corpo }: DadosDaPasta & ComModelo & { espacoId: string }) =>
    exigir(
      await cliente.POST("/v1/clicknm/espacos/{id}/pastas", {
        params: { path: { id: espacoId }, header: chaveNova() },
        body: corpo,
      }),
      "criar pasta",
    ),
  lista: async (corpo: NovaLista & ComModelo) =>
    exigir(
      await cliente.POST("/v1/clicknm/listas", { params: { header: chaveNova() }, body: corpo }),
      "criar lista",
    ),
};

type Edicao =
  | { tipo: "espaco"; id: string; corpo: Partial<DadosDoEspaco> & { posicao?: Posicao } }
  | { tipo: "pasta"; id: string; corpo: Partial<DadosDaPasta> & { posicao?: Posicao } }
  | { tipo: "lista"; id: string; corpo: Partial<DadosDaPasta> & { posicao?: Posicao } };

async function editar(edicao: Edicao) {
  const path = { id: edicao.id };
  if (edicao.tipo === "espaco") {
    const r = await cliente.PATCH("/v1/clicknm/espacos/{id}", {
      params: { path },
      body: edicao.corpo,
    });
    return exigir(r, "editar espaço");
  }
  if (edicao.tipo === "pasta") {
    const r = await cliente.PATCH("/v1/clicknm/pastas/{id}", {
      params: { path },
      body: edicao.corpo,
    });
    return exigir(r, "editar pasta");
  }
  const r = await cliente.PATCH("/v1/clicknm/listas/{id}", {
    params: { path },
    body: edicao.corpo,
  });
  return exigir(r, "editar lista");
}

export function useCriarEspaco() {
  return useMutation({ mutationFn: criar.espaco, onSuccess: useReler() });
}

export function useCriarPasta() {
  return useMutation({ mutationFn: criar.pasta, onSuccess: useReler() });
}

export function useCriarLista() {
  return useMutation({ mutationFn: criar.lista, onSuccess: useReler() });
}

// editar e reordenar: no erro também relê, a ordem que a tela mostrou pode não valer mais
export function useEditarNo() {
  const reler = useReler();
  return useMutation({ mutationFn: editar, onSettled: reler });
}
