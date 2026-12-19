import {
  type InfiniteData,
  useMutation,
  useQueryClient,
} from "@tanstack/react-query";

import { cliente } from "@/api/cliente";
import { exigir } from "@/api/erro";
import type { ConversaResumo } from "@/api/tipos";

import { chaves } from "./chaves";

export type Marca =
  "fixada" | "favorita" | "silenciada" | "arquivada" | "naoLida";

interface Pedido {
  id: string;
  marca: Marca;
  valor: boolean;
  duracao?: DuracaoSilencio; // só ao silenciar; sem ela, sempre
}

export type DuracaoSilencio = "8h" | "1semana" | "sempre";

async function marcar({ id, marca, valor, duracao }: Pedido) {
  const path = { params: { path: { id } } };
  if (marca === "naoLida") {
    const r = valor
      ? await cliente.DELETE("/v1/conversas/{id}/lida", path)
      : await cliente.POST("/v1/conversas/{id}/lida", {
          ...path,
          body: { vistaAte: new Date().toISOString() },
        });
    return exigir(r, "marcar leitura");
  }
  if (marca === "silenciada" && valor) {
    return exigir(
      await cliente.PUT("/v1/conversas/{id}/silenciada", {
        ...path,
        body: { duracao: duracao ?? "sempre" },
      }),
      "silenciar conversa",
    );
  }
  const rota = `/v1/conversas/{id}/${marca}` as const;
  return exigir(
    valor ? await cliente.PUT(rota, path) : await cliente.DELETE(rota, path),
    "marcar conversa",
  );
}

type Paginas = InfiniteData<{ itens: ConversaResumo[] }>;

// otimista: o item muda na hora; a releitura no fim acerta a ordem (fixadas primeiro) e o que sai da visão
export function useMarcar() {
  const fila = useQueryClient();
  return useMutation({
    mutationFn: marcar,
    onMutate: async ({ id, marca, valor }) => {
      await fila.cancelQueries({ queryKey: chaves.raiz });
      const antes = fila.getQueriesData<Paginas>({ queryKey: chaves.listas });
      fila.setQueriesData<Paginas>({ queryKey: chaves.listas }, (dados) =>
        dados === undefined
          ? dados
          : {
              ...dados,
              pages: dados.pages.map((p) => ({
                ...p,
                itens: p.itens.map((c) =>
                  c.id === id ? { ...c, [marca]: valor } : c,
                ),
              })),
            },
      );
      return { antes };
    },
    onError: (_erro, _pedido, contexto) =>
      contexto?.antes.forEach(([chave, dados]) =>
        fila.setQueryData(chave, dados),
      ),
    onSettled: () => fila.invalidateQueries({ queryKey: chaves.raiz }),
  });
}
