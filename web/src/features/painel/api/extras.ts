import { useQuery } from "@tanstack/react-query";

import { cliente } from "@/api/cliente";
import { exigir } from "@/api/erro";

// eventos de hoje da pessoa (mini agenda do NM ONE), pela mesma rota da Agenda
export function useAgendaDeHoje() {
  const de = new Date();
  de.setHours(0, 0, 0, 0);
  const ate = new Date(de);
  ate.setDate(ate.getDate() + 1);
  const query = { responsavel: "eu", de: de.toISOString(), ate: ate.toISOString() };
  return useQuery({
    queryKey: ["painel", "agenda-de-hoje", query.de] as const,
    // shortcut: só a primeira página (50 eventos), mais que um dia comporta
    queryFn: async () =>
      exigir(await cliente.GET("/v1/tarefas", { params: { query } }), "ver agenda de hoje").itens,
  });
}

export function useTempoMedioDeResposta() {
  return useQuery({
    queryKey: ["painel", "tempo-de-resposta"] as const,
    queryFn: async () =>
      exigir(await cliente.GET("/v1/atendimentos/resumo"), "ver tempo de resposta")
        .primeiraRespostaMedioSegundos,
  });
}
