import { useQuery } from "@tanstack/react-query";

import { cliente } from "@/api/cliente";
import { exigir } from "@/api/erro";
import type { components } from "@/api/esquema";

import { estiloDoStatus, URGENCIAS } from "../estilos";

export type EventoDaPasta = components["schemas"]["EventoDaPasta"];

// o formato que a conversa da equipe intercala entre as mensagens (spec 074, cenário 8)
export interface EventoDaConversa {
  id: string;
  quando: string;
  texto: string;
}

export const chaveDaAtividade = (id: string) =>
  ["controladoria", "atividade", id] as const;

export function useAtividadeDaPasta(id: string) {
  return useQuery({
    queryKey: chaveDaAtividade(id),
    queryFn: async () =>
      exigir(
        await cliente.GET("/v1/clientes/{id}/atividade", {
          params: { path: { id } },
        }),
        "ver atividade da pasta",
      ).itens,
  });
}

const rotuloDaUrgencia = (chave: string | undefined) =>
  Object.entries(URGENCIAS).find(([c]) => c === chave)?.[1].rotulo ??
  chave ??
  "";

function oQueFez(evento: EventoDaPasta): string {
  const { de, para } = evento;
  switch (evento.tipo) {
    case "criada":
      return "criou a pasta";
    case "status":
      return de === undefined || de === ""
        ? `alterou o status para ${estiloDoStatus(para ?? "").rotulo}`
        : `alterou o status de ${estiloDoStatus(de).rotulo} para ${estiloDoStatus(para ?? "").rotulo}`;
    case "responsavel":
      return para === undefined || para === ""
        ? "tirou o responsável"
        : `passou o responsável para ${para}`;
    case "urgencia":
      return `mudou a prioridade para ${rotuloDaUrgencia(para)}`;
    case "cor":
      return "mudou a cor";
    case "anexo":
      return `anexou ${para ?? "um documento"}`;
  }
}

// "Você alterou…" para quem está logado; senão o nome de quem fez (spec 074, cenário 8)
export function textoDoEvento(evento: EventoDaPasta, euId: string): string {
  const quem =
    evento.autor === undefined
      ? "O sistema"
      : evento.autor.id === euId
        ? "Você"
        : evento.autor.nome;
  return `${quem} ${oQueFez(evento)}`;
}

// a rota passa isto para a conversa; enquanto carrega ou se falhar, a conversa segue sem as mudanças
export function useEventosDaPasta(
  id: string,
  euId: string,
): EventoDaConversa[] {
  const atividade = useAtividadeDaPasta(id);
  return (atividade.data ?? []).map((e) => ({
    id: e.id,
    quando: e.criadoEm,
    texto: textoDoEvento(e, euId),
  }));
}
