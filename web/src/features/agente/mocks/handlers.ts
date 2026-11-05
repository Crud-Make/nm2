import { delay, http, HttpResponse } from "msw";

import { achar, problema, responder, type Contexto } from "./contexto";
import { criarHandlersDosCriados } from "./criados";
import {
  criadosDeExemplo,
  estadoInicial,
  montarAgente,
  publicarRascunho,
  reverterPara,
  salvarRascunho,
  type EstadoDoPapel,
} from "./estado";
import { criarHandlersDosAtendimentos } from "./atendimentos";
import { criarHandlersDosMateriais } from "./materiais";
import { criarHandlersDoTeste } from "./teste";
import { criarHandlersDoUso } from "./uso";

interface Opcoes {
  // estado de partida por papel; padrão: papéis do sistema e dois criados, todos desligados na versão 1
  papeis?: EstadoDoPapel[];
  // nenhum canal conectado: publicar fica bloqueado (spec 018, cenário 29)
  semCanal?: boolean;
  latencia?: number;
  // quem aparece como autor do que o mock grava
  quem?: string;
}

function corpoDoRascunho(corpo: unknown): { instrucoes: string; palavras: string[] } | undefined {
  if (typeof corpo !== "object" || corpo === null) return undefined;
  if (!("instrucoes" in corpo) || typeof corpo.instrucoes !== "string") return undefined;
  if (!("palavras" in corpo) || !Array.isArray(corpo.palavras)) return undefined;
  const palavras = corpo.palavras.filter((p): p is string => typeof p === "string");
  return { instrucoes: corpo.instrucoes, palavras };
}

function ligadoDoCorpo(corpo: unknown): boolean | undefined {
  return typeof corpo === "object" &&
    corpo !== null &&
    "ligado" in corpo &&
    typeof corpo.ligado === "boolean"
    ? corpo.ligado
    : undefined;
}

function rotasDeLeitura(ctx: Contexto) {
  return [
    http.get("*/v1/agentes", async () => {
      await delay(ctx.latencia);
      // arquivados por último, como o servidor
      const ordem = [...ctx.estado].sort(
        (a, b) =>
          Number(a.cadastro?.arquivadoEm !== undefined) -
          Number(b.cadastro?.arquivadoEm !== undefined),
      );
      return HttpResponse.json({ itens: ordem.map((p) => montarAgente(p, ctx.semCanal)) });
    }),
    http.get("*/v1/agentes/:papel/versoes", async ({ params }) => {
      await delay(ctx.latencia);
      const alvo = achar(ctx, params.papel);
      if (alvo === undefined) return problema(400, "Pedido inválido");
      return HttpResponse.json({ itens: alvo.versoes });
    }),
  ];
}

function rotasDoRascunho(ctx: Contexto) {
  return [
    http.put("*/v1/agentes/:papel/ligado", async ({ params, request }) => {
      await delay(ctx.latencia);
      const ligado = ligadoDoCorpo(await request.json());
      const alvo = achar(ctx, params.papel);
      if (ligado === undefined || alvo === undefined) return problema(400, "Pedido inválido");
      if (
        ligado &&
        alvo.papel === "aviso_cliente" &&
        achar(ctx, "leitor_movimentacoes")?.ligado !== true
      ) {
        return problema(409, "Ligue antes o Leitor de movimentações");
      }
      alvo.ligado = ligado;
      return responder(ctx, alvo);
    }),
    http.put("*/v1/agentes/:papel/modo-assistido", async ({ params, request }) => {
      await delay(ctx.latencia);
      const corpo = await request.json();
      const alvo = achar(ctx, params.papel);
      if (typeof corpo !== "object" || corpo === null || !("modoAssistido" in corpo)) {
        return problema(400, "Pedido inválido");
      }
      if (alvo === undefined) return problema(400, "Pedido inválido");
      alvo.modoAssistido = corpo.modoAssistido === true;
      return responder(ctx, alvo);
    }),
    http.put("*/v1/agentes/:papel/rascunho", async ({ params, request }) => {
      await delay(ctx.latencia);
      const corpo = corpoDoRascunho(await request.json());
      const alvo = achar(ctx, params.papel);
      if (corpo === undefined || alvo === undefined) return problema(400, "Pedido inválido");
      salvarRascunho(alvo, corpo, ctx.quem);
      return responder(ctx, alvo);
    }),
  ];
}

function rotasDePublicar(ctx: Contexto) {
  return [
    http.post("*/v1/agentes/:papel/publicar", async ({ params }) => {
      await delay(ctx.latencia);
      const alvo = achar(ctx, params.papel);
      if (alvo === undefined) return problema(400, "Pedido inválido");
      const bloqueio = montarAgente(alvo, ctx.semCanal).bloqueioPublicar;
      if (bloqueio !== undefined) return problema(409, bloqueio);
      publicarRascunho(alvo, ctx.quem);
      return responder(ctx, alvo);
    }),
    http.post("*/v1/agentes/:papel/versoes/:numero/reverter", async ({ params }) => {
      await delay(ctx.latencia);
      const alvo = achar(ctx, params.papel);
      const origem = alvo?.versoes.find((v) => v.numero === Number(params.numero));
      if (alvo === undefined || origem === undefined) return problema(404, "Versão não encontrada");
      if (ctx.semCanal) return problema(409, "Conecte um canal antes de publicar");
      if (origem.status === "publicada")
        return problema(409, "O rascunho é igual à versão publicada");
      reverterPara(alvo, origem, ctx.quem);
      return responder(ctx, alvo);
    }),
  ];
}

// cada chamada cria o próprio estado: testes não vazam um para o outro
export function criarHandlersDoAgente({
  papeis = [...estadoInicial(), ...criadosDeExemplo()],
  semCanal = false,
  latencia = 0,
  quem = "Pessoa de exemplo",
}: Opcoes = {}) {
  const estado = papeis.map((p) => ({ ...p, versoes: p.versoes.map((v) => ({ ...v })) }));
  const ctx: Contexto = { estado, semCanal, latencia, quem };
  return [
    ...criarHandlersDosCriados(ctx),
    ...rotasDeLeitura(ctx),
    ...rotasDoRascunho(ctx),
    ...rotasDePublicar(ctx),
    ...criarHandlersDoTeste({ latencia }),
    ...criarHandlersDoUso({ latencia }),
    ...criarHandlersDosAtendimentos({ latencia }),
    ...criarHandlersDosMateriais({ latencia }),
  ];
}
