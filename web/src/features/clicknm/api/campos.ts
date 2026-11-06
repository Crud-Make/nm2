import { useMutation, useQuery, useQueryClient } from "@tanstack/react-query";

import { cliente } from "@/api/cliente";
import { ErroDaApi, exigir } from "@/api/erro";
import type { components } from "@/api/esquema";

import { chaves } from "./chaves";
import { chaveNova, semCorpo, type Corpo } from "./comum";

type Esquemas = components["schemas"];

export type Campo = Esquemas["CampoPersonalizado"];
export type CampoEmVigor = Esquemas["CampoEmVigor"];
export type TipoCampo = Esquemas["TipoCampo"];
export type ConfigCampo = Esquemas["ConfigCampo"];
export type OpcaoCampo = Esquemas["OpcaoCampo"];
export type DonoCampo = Esquemas["DonoCampo"];
export type NovoCampo = Corpo<"/v1/clicknm/campos", "post">;
export type EdicaoDoCampo = Corpo<"/v1/clicknm/campos/{id}", "patch"> & { id: string };

// sem confirmar, o campo com valores volta 409 com quantas tarefas perdem o valor
export type ApagouCampo = { apagado: true } | { apagado: false; valores: number };

// apagados = true lista só a lixeira
export function useCamposDoEscritorio(apagados: boolean) {
  return useQuery({
    queryKey: [...chaves.campos, apagados],
    queryFn: async () => {
      const r = await cliente.GET("/v1/clicknm/campos", { params: { query: { apagados } } });
      return exigir(r, "ver os campos").itens;
    },
  });
}

export function useCamposDaListaConfig(listaId: string) {
  return useQuery({
    queryKey: chaves.camposDaLista(listaId),
    queryFn: async () => {
      const r = await cliente.GET("/v1/clicknm/listas/{id}/campos", {
        params: { path: { id: listaId } },
      });
      return exigir(r, "ver os campos da lista").itens;
    },
  });
}

// o 422 da configuração diz o motivo no detail (a fórmula inválida, a opção desconhecida)
function comMotivo<T>(r: { data?: T; error?: unknown; response: Response }, operacao: string): T {
  const e = r.error;
  if (!r.response.ok && typeof e === "object" && e !== null && "detail" in e) {
    if (typeof e.detail === "string") throw new ErroDaApi(r.response.status, e.detail, operacao);
  }
  return exigir(r, operacao);
}

async function apagar({ id, confirmar }: { id: string; confirmar: boolean }): Promise<ApagouCampo> {
  const r = await cliente.DELETE("/v1/clicknm/campos/{id}", {
    params: { path: { id }, query: confirmar ? { confirmar } : {} },
  });
  if (r.response.status === 409 && typeof r.error === "object" && "valores" in r.error) {
    return { apagado: false, valores: r.error.valores };
  }
  semCorpo(r, "apagar campo");
  return { apagado: true };
}

const escritas = {
  criar: async (corpo: NovoCampo) =>
    comMotivo(
      await cliente.POST("/v1/clicknm/campos", {
        params: { header: chaveNova() },
        body: corpo,
      }),
      "criar campo",
    ),
  editar: async ({ id, ...corpo }: EdicaoDoCampo) =>
    comMotivo(
      await cliente.PATCH("/v1/clicknm/campos/{id}", { params: { path: { id } }, body: corpo }),
      "editar campo",
    ),
  apagar,
  restaurar: async (id: string) =>
    exigir(
      await cliente.POST("/v1/clicknm/campos/{id}/restaurar", {
        params: { path: { id }, header: chaveNova() },
      }),
      "restaurar campo",
    ),
  acrescentar: async ({ listaId, campoId }: { listaId: string; campoId: string }) =>
    exigir(
      await cliente.PUT("/v1/clicknm/listas/{id}/campos/{campoId}", {
        params: { path: { id: listaId, campoId } },
      }),
      "adicionar campo à lista",
    ),
  tirar: async ({ listaId, campoId }: { listaId: string; campoId: string }) =>
    semCorpo(
      await cliente.DELETE("/v1/clicknm/listas/{id}/campos/{campoId}", {
        params: { path: { id: listaId, campoId } },
      }),
      "tirar campo da lista",
    ),
};

// a configuração muda o gerenciador, os campos em vigor de cada lista e a seção Campos da ficha
const AFETADAS = [chaves.campos, ["clicknm", "campos-da-lista"], ["clicknm", "tarefa"]] as const;

export function useEscritasDeCampo() {
  const queryClient = useQueryClient();
  const reler = () =>
    Promise.all(AFETADAS.map((queryKey) => queryClient.invalidateQueries({ queryKey })));
  return {
    criar: useMutation({ mutationFn: escritas.criar, onSuccess: reler }),
    editar: useMutation({ mutationFn: escritas.editar, onSuccess: reler }),
    apagar: useMutation({ mutationFn: escritas.apagar, onSuccess: reler }),
    restaurar: useMutation({ mutationFn: escritas.restaurar, onSuccess: reler }),
    acrescentar: useMutation({ mutationFn: escritas.acrescentar, onSuccess: reler }),
    tirar: useMutation({ mutationFn: escritas.tirar, onSuccess: reler }),
  };
}
