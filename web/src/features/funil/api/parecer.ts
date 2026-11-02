import { useMutation, useQuery } from "@tanstack/react-query";

import { cliente } from "@/api/cliente";
import { ErroDaApi, ehStatus, exigir } from "@/api/erro";
import type { paths } from "@/api/esquema";

export type ParecerContato =
  paths["/v1/contatos/{id}/parecer"]["get"]["responses"]["200"]["content"]["application/json"];
export type Parecer = NonNullable<ParecerContato["parecer"]>;

async function lerParecer(contatoId: string) {
  return exigir(
    await cliente.GET("/v1/contatos/{id}/parecer", { params: { path: { id: contatoId } } }),
    "ver o parecer",
  );
}

// só pedido quando o painel abre; o servidor guarda por contato e última mensagem (spec 036, item 21)
export function useParecer(contatoId: string) {
  return useQuery({
    queryKey: ["funil", "parecer", contatoId],
    queryFn: () => lerParecer(contatoId),
    staleTime: Infinity,
    refetchOnWindowFocus: false,
  });
}

interface Envio {
  conversaId: string;
  texto: string;
  chave: string;
}

async function enviar({ conversaId, texto, chave }: Envio) {
  return exigir(
    await cliente.POST("/v1/conversas/{id}/mensagens", {
      params: { path: { id: conversaId } },
      body: { texto, chaveIdempotencia: chave },
    }),
    "enviar mensagem",
  );
}

// envia o texto que está na tela, nunca o rascunho original (spec 036, item 26)
export function useEnviarMensagem() {
  return useMutation({ mutationFn: enviar });
}

export type Conversa =
  paths["/v1/conversas/{id}"]["get"]["responses"]["200"]["content"]["application/json"];

async function lerConversa(conversaId: string) {
  return exigir(
    await cliente.GET("/v1/conversas/{id}", { params: { path: { id: conversaId } } }),
    "ver a conversa",
  );
}

// a janela decide antes do envio se só template sai
export function useConversa(conversaId: string | undefined) {
  return useQuery({
    queryKey: ["funil", "conversa", conversaId],
    queryFn: () => lerConversa(conversaId ?? ""),
    enabled: conversaId !== undefined,
  });
}

// janelaAbertaAte no passado ou ausente: janela de 24 h fechada (contrato, ConversaResumo)
export function janelaFechada(conversa: Conversa, agora = Date.now()): boolean {
  const ate = conversa.janelaAbertaAte;
  return ate === undefined || Date.parse(ate) <= agora;
}

// reserva: a janela fechou entre a leitura e o envio; o 409 diz no title (spec 005)
export function recusaPorJanela(erro: unknown): boolean {
  return ehStatus(erro, 409) && erro instanceof ErroDaApi && /janela/i.test(erro.titulo ?? "");
}

export function textoDoEnvio(erro: unknown): string {
  const motivo = erro instanceof ErroDaApi ? erro.titulo : undefined;
  return `Não foi possível enviar: ${motivo ?? "tente de novo"}`;
}
