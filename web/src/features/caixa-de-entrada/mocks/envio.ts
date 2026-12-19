import { delay, http, HttpResponse } from "msw";

import type { ConversaResumo, Mensagem } from "@/api/tipos";

import { motivoDeRecusa, sobraDoTexto } from "../regras/limites";
import { exigeConfirmacao } from "./optout";

interface Contexto {
  conversas: ConversaResumo[];
  mensagens: Map<string, Mensagem[]>;
  eu: { id: string; nome: string };
  latencia: number;
}

const problema = (status: number, title: string) =>
  HttpResponse.json({ status, title }, { status });

// o mock aplica as mesmas recusas do servidor (spec 005, cenários 1, 3, 5 e 15)
export function recusa(ctx: Contexto, id: unknown): Response | ConversaResumo {
  const alvo = ctx.conversas.find((c) => c.id === id);
  if (alvo === undefined) return problema(404, "conversa nao encontrada");
  if (alvo.atendimento !== "humano" || alvo.assumidaPor?.id !== ctx.eu.id) {
    return problema(409, "Assuma a conversa para responder");
  }
  const aberta =
    alvo.janelaAbertaAte !== undefined &&
    Date.parse(alvo.janelaAbertaAte) > Date.now();
  return aberta ? alvo : problema(409, "Janela de 24 h fechada");
}

// a mesma chave devolve a mesma mensagem, sem gravar de novo (cenário 12)
function gravar(
  ctx: Contexto,
  alvo: ConversaResumo,
  chave: string,
  nova: Mensagem,
) {
  const lista = ctx.mensagens.get(alvo.id) ?? [];
  const repetida = lista.find((m) => m.id === chave);
  if (repetida !== undefined)
    return HttpResponse.json(repetida, { status: 201 });
  ctx.mensagens.set(alvo.id, [nova, ...lista]);
  alvo.ultimaMensagemEm = nova.enviadaEm;
  return HttpResponse.json(nova, { status: 201 });
}

function enviada(
  ctx: Contexto,
  chave: string,
  conteudo: Pick<Mensagem, "tipo" | "texto" | "midia">,
) {
  return {
    id: chave,
    direcao: "enviada",
    autor: "humano",
    autorNome: ctx.eu.nome,
    status: "enviada",
    enviadaEm: new Date().toISOString(),
    ...conteudo,
  } satisfies Mensagem;
}

function lerCorpo(corpo: unknown) {
  if (typeof corpo !== "object" || corpo === null) {
    return { conteudo: "", chave: "", confirmou: false };
  }
  return {
    conteudo: "texto" in corpo ? String(corpo.texto) : "",
    chave: "chaveIdempotencia" in corpo ? String(corpo.chaveIdempotencia) : "",
    confirmou:
      "confirmarBloqueado" in corpo && corpo.confirmarBloqueado === true,
  };
}

function texto(ctx: Contexto) {
  return http.post(
    "*/v1/conversas/:id/mensagens",
    async ({ params, request }) => {
      await delay(ctx.latencia);
      const alvo = recusa(ctx, params.id);
      if (alvo instanceof Response) return alvo;
      const { conteudo, chave, confirmou } = lerCorpo(await request.json());
      if (conteudo === "" || chave === "")
        return problema(400, "texto obrigatorio");
      const bloqueado = exigeConfirmacao(alvo, confirmou);
      if (bloqueado !== undefined) return bloqueado;
      if (sobraDoTexto(alvo.canal, conteudo) < 0)
        return problema(422, "Texto acima do limite");
      return gravar(
        ctx,
        alvo,
        chave,
        enviada(ctx, chave, { tipo: "texto", texto: conteudo }),
      );
    },
  );
}

function tipoDe(arquivo: File, voz: boolean): string {
  if (voz) return "audio";
  if (arquivo.type.startsWith("image/")) return "imagem";
  return arquivo.type.startsWith("video/") ? "video" : "documento";
}

function midia(ctx: Contexto, arquivos: Map<string, File>) {
  return http.post(
    "*/v1/conversas/:id/mensagens/midia",
    async ({ params, request }) => {
      await delay(ctx.latencia);
      const alvo = recusa(ctx, params.id);
      if (alvo instanceof Response) return alvo;
      const dados = await request.formData();
      const arquivo = dados.get("arquivo");
      const chave = String(dados.get("chaveIdempotencia") ?? "");
      if (!(arquivo instanceof File) || chave === "")
        return problema(400, "arquivo obrigatorio");
      const bloqueado = exigeConfirmacao(
        alvo,
        dados.get("confirmarBloqueado") === "true",
      );
      if (bloqueado !== undefined) return bloqueado;
      const voz = dados.get("voz") === "true";
      const motivo = voz ? undefined : motivoDeRecusa(alvo.canal, arquivo);
      if (motivo !== undefined) return problema(422, motivo);
      arquivos.set(chave, arquivo);
      const tipo = tipoDe(arquivo, voz);
      const legenda = String(dados.get("legenda") ?? "") || undefined;
      const nomeArquivo = tipo === "documento" ? arquivo.name : undefined;
      const descricao = {
        disponivel: true,
        mime: arquivo.type,
        tamanho: arquivo.size,
        nomeArquivo,
        legenda,
        voz,
      };
      return gravar(
        ctx,
        alvo,
        chave,
        enviada(ctx, chave, { tipo, midia: descricao }),
      );
    },
  );
}

// o arquivo enviado no modo mock volta pela mesma rota de mídia; o resto segue para handlersDeMidia
function arquivoEnviado(arquivos: Map<string, File>) {
  return http.get("*/v1/mensagens/:id/midia", ({ params }) => {
    const arquivo = arquivos.get(String(params.id));
    if (arquivo === undefined) return undefined;
    return new HttpResponse(arquivo, {
      headers: {
        "Content-Type": arquivo.type,
        "X-Content-Type-Options": "nosniff",
      },
    });
  });
}

export function handlersDeEnvio(ctx: Contexto) {
  const arquivos = new Map<string, File>();
  return [texto(ctx), midia(ctx, arquivos), arquivoEnviado(arquivos)];
}
