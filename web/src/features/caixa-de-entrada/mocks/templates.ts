import { delay, http, HttpResponse } from "msw";

import type { ConversaResumo, Mensagem, Template } from "@/api/tipos";

import { exigeConfirmacao } from "./optout";

interface Contexto {
  conversas: ConversaResumo[];
  mensagens: Map<string, Mensagem[]>;
  eu: { id: string; nome: string };
  latencia: number;
}

// espelha dois aprovados do mock da feature de templates; só o modo mock usa
export const aprovadosDeExemplo: Template[] = [
  {
    id: "0199a1f0-0000-7000-8000-0000000000a1",
    nome: "retorno_do_processo",
    idioma: "pt_BR",
    categoria: "utilidade",
    situacao: "aprovado",
    texto: "Olá {{1}}, temos novidade no seu processo. Podemos falar?",
    variaveis: [{ nome: "1", exemplo: "Maria" }],
  },
  {
    id: "0199a1f0-0000-7000-8000-0000000000a2",
    nome: "lembrete_de_audiencia",
    idioma: "pt_BR",
    categoria: "utilidade",
    situacao: "aprovado",
    texto: "{{1}}, sua audiência é em {{2}}. Responda para confirmar.",
    variaveis: [
      { nome: "1", exemplo: "Maria" },
      { nome: "2", exemplo: "12/11/2026 às 14:00" },
    ],
  },
];

const problema = (status: number, title: string) =>
  HttpResponse.json({ status, title }, { status });

function preencher(texto: string, variaveis: Record<string, string>) {
  return texto.replace(
    /\{\{(\w+)\}\}/g,
    (marca, nome: string) => variaveis[nome] ?? marca,
  );
}

// o mock confere como o servidor: assumida, template aprovado, variáveis completas (spec 009, comportamento 8)
export function handlersDeTemplate(ctx: Contexto) {
  return http.post(
    "*/v1/conversas/:id/mensagens/template",
    async ({ params, request }) => {
      await delay(ctx.latencia);
      const alvo = ctx.conversas.find((c) => c.id === params.id);
      if (alvo === undefined) return problema(404, "conversa nao encontrada");
      if (alvo.atendimento !== "humano" || alvo.assumidaPor?.id !== ctx.eu.id) {
        return problema(409, "Assuma a conversa para responder");
      }
      const corpo = (await request.json()) as {
        templateId: string;
        variaveis?: Record<string, string>;
        chaveIdempotencia: string;
        confirmarBloqueado?: boolean;
      };
      const template = aprovadosDeExemplo.find(
        (t) => t.id === corpo.templateId,
      );
      if (template === undefined)
        return problema(409, "Este template não está aprovado");
      const variaveis = corpo.variaveis ?? {};
      if (template.variaveis.some((v) => (variaveis[v.nome] ?? "") === "")) {
        return problema(422, "Faltam variáveis do template");
      }
      const bloqueado = exigeConfirmacao(
        alvo,
        corpo.confirmarBloqueado === true,
      );
      if (bloqueado !== undefined) return bloqueado;
      const nova: Mensagem = {
        id: corpo.chaveIdempotencia,
        direcao: "enviada",
        autor: "humano",
        autorNome: ctx.eu.nome,
        tipo: "texto",
        texto: preencher(template.texto, variaveis),
        status: "enviada",
        enviadaEm: new Date().toISOString(),
      };
      ctx.mensagens.set(alvo.id, [nova, ...(ctx.mensagens.get(alvo.id) ?? [])]);
      alvo.ultimaMensagemEm = nova.enviadaEm;
      alvo.janelaAbertaAte = undefined;
      return HttpResponse.json(nova, { status: 201 });
    },
  );
}
