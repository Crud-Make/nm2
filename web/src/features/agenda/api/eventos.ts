import { useQuery } from "@tanstack/react-query";

import { cliente } from "@/api/cliente";
import { exigir } from "@/api/erro";
import type { components } from "@/api/esquema";

import { chaves } from "./chaves";

export type Evento = components["schemas"]["Tarefa"];
export type TipoEvento = components["schemas"]["TipoEvento"];
export type StatusTarefa = components["schemas"]["StatusTarefa"];

export interface FiltrosDaAgenda {
  de: Date;
  ate: Date;
  tipo?: TipoEvento;
  responsavel?: string;
  status?: StatusTarefa;
}

export function useEventos({ de, ate, tipo, responsavel, status }: FiltrosDaAgenda) {
  const query = { de: de.toISOString(), ate: ate.toISOString(), tipo, responsavel, status };
  return useQuery({
    queryKey: [...chaves.eventos, query],
    queryFn: async () => {
      // a rota devolve até 50 por página: junta todas do período
      const itens: Evento[] = [];
      for (let pagina = 1; ; pagina++) {
        const resposta = exigir(
          await cliente.GET("/v1/tarefas", { params: { query: { ...query, pagina } } }),
          "listar eventos da agenda",
        );
        itens.push(...resposta.itens);
        if (resposta.itens.length === 0 || itens.length >= resposta.total) return itens;
      }
    },
  });
}

export function useNumerosDaAgenda() {
  return useQuery({
    queryKey: chaves.numeros,
    queryFn: async () =>
      exigir(await cliente.GET("/v1/agenda/numeros"), "ver números da agenda"),
  });
}

export function useEquipeDaAgenda() {
  return useQuery({
    queryKey: ["agenda", "equipe"],
    queryFn: async () => exigir(await cliente.GET("/v1/usuarios"), "listar equipe").itens,
  });
}
