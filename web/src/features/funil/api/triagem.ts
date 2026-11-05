import { keepPreviousData, useMutation, useQuery, useQueryClient } from "@tanstack/react-query";

import { cliente } from "@/api/cliente";
import { ErroDaApi, exigir } from "@/api/erro";
import type { components } from "@/api/esquema";

export type ContatoParaTriar = components["schemas"]["ContatoParaTriar"];
export type Decisao = "lead" | "nao_lead";

// 50 por página no servidor (spec 036, item 14)
export const POR_PAGINA = 50;

async function lerFila(pagina: number) {
  const params = { query: { pagina } };
  return exigir(await cliente.GET("/v1/funil/triagem", { params }), "ver a triagem");
}

export function useFilaDeTriagem(pagina: number) {
  return useQuery({
    queryKey: ["funil", "triagem", pagina],
    queryFn: () => lerFila(pagina),
    placeholderData: keepPreviousData,
  });
}

interface Pedido {
  contatoId: string;
  decisao: Decisao;
}

async function classificar(pedido: Pedido) {
  const resultado = await cliente.POST("/v1/contatos/{id}/triagem", {
    params: {
      path: { id: pedido.contatoId },
      header: { "Idempotency-Key": crypto.randomUUID() },
    },
    body: { decisao: pedido.decisao },
  });
  return exigir(resultado, "classificar o contato");
}

// a fila e o quadro mudam juntos: "É lead" põe o cartão em Lead novo
export function useClassificar() {
  const queryClient = useQueryClient();
  return useMutation({
    mutationFn: classificar,
    onSettled: () => queryClient.invalidateQueries({ queryKey: ["funil"] }),
  });
}

export function textoDaDecisao(nome: string, decisao: Decisao): string {
  return decisao === "lead"
    ? `${nome} entrou no funil`
    : `${nome} saiu do funil — a conversa continua no WhatsApp`;
}

// a primeira decisão vale (item 20): o servidor devolve o estado atual sem trocar
export function textoDoResultado(
  nome: string,
  decisao: Decisao,
  valeu: { triagem: "pendente" | Decisao },
): AvisoDaTriagem {
  if (valeu.triagem === decisao) return { tipo: "ok", texto: textoDaDecisao(nome, decisao) };
  return { tipo: "erro", texto: `${nome} já tinha sido classificado e continua como estava` };
}

export interface AvisoDaTriagem {
  tipo: "ok" | "erro";
  texto: string;
}

export function textoDoErroDaTriagem(erro: unknown): string {
  if (erro instanceof ErroDaApi && erro.titulo !== undefined) {
    return `Não foi possível: ${erro.titulo}`;
  }
  return "Não foi possível: tente de novo";
}

const PALPITES = {
  recado: "parece recado, não atendimento",
  novo_caso: "parece caso novo",
  andamento: "parece cliente perguntando do processo",
} as const;

export function palpiteEmPalavras(palpite: ContatoParaTriar["palpite"]): string | undefined {
  return palpite === undefined ? undefined : PALPITES[palpite];
}
