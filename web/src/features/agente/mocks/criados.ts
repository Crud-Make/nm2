import { delay, http } from "msw";
import { z } from "zod";

import { achar, problema, responder, type Contexto } from "./contexto";
import { novoCriado, TODOS_OS_NUMEROS, type EstadoDoPapel } from "./estado";

const LIMITE = 20;

// a régua do contrato (AgenteNovo e NumerosDoAgente)
const cadastroValido = z.object({
  nome: z.string().trim().min(1).max(60),
  assunto: z.string().trim().min(1).max(300),
  exemplos: z.array(z.string().trim().min(1).max(500)).min(3).max(10),
});
const numerosValidos = z.object({
  todos: z.boolean(),
  numeros: z.array(z.uuid()).max(50),
  instagram: z.boolean(),
});

const ativos = (ctx: Contexto) =>
  ctx.estado.filter((p) => p.cadastro !== undefined && p.cadastro.arquivadoEm === undefined);

// os mesmos 409 do servidor: limite de 20 e nome repetido entre os não arquivados (spec 029, cenários 1 e 8)
function conflito(ctx: Contexto, nome: string, outro?: EstadoDoPapel): string | undefined {
  const mesmoNome = ativos(ctx).some(
    (p) =>
      p !== outro &&
      p.cadastro?.nome.toLocaleLowerCase("pt-BR") === nome.toLocaleLowerCase("pt-BR"),
  );
  if (mesmoNome) return "Já existe um agente com esse nome";
  if (outro === undefined && ativos(ctx).length >= LIMITE)
    return "O escritório já tem 20 agentes; arquive um para criar outro";
  return undefined;
}

function criar(
  ctx: Contexto,
  cadastro: z.infer<typeof cadastroValido>,
  instrucoes: string,
  numeros = TODOS_OS_NUMEROS,
) {
  const novo = novoCriado({ id: crypto.randomUUID(), ...cadastro, numeros }, instrucoes);
  ctx.estado.push(novo);
  return novo;
}

function rotasDeCriar(ctx: Contexto) {
  return [
    http.post("*/v1/agentes", async ({ request }) => {
      await delay(ctx.latencia);
      const corpo = cadastroValido.safeParse(await request.json());
      if (!corpo.success) return problema(400, "Pedido inválido");
      const motivo = conflito(ctx, corpo.data.nome);
      if (motivo !== undefined) return problema(409, motivo);
      return responder(
        ctx,
        criar(ctx, corpo.data, "Instruções de exemplo do nicho (modo de exemplo)."),
        201,
      );
    }),
    http.post("*/v1/agentes/:papel/duplicar", async ({ params }) => {
      await delay(ctx.latencia);
      const origem = achar(ctx, params.papel);
      if (origem?.cadastro === undefined) return problema(404, "Agente não encontrado");
      const nome = `Cópia de ${origem.cadastro.nome}`.slice(0, 60);
      const motivo = conflito(ctx, nome);
      if (motivo !== undefined) return problema(409, motivo);
      const publicada = origem.versoes.find((v) => v.status === "publicada");
      const { assunto, exemplos, numeros } = origem.cadastro;
      const copia = criar(ctx, { nome, assunto, exemplos }, publicada?.instrucoes ?? "", numeros);
      return responder(ctx, copia, 201);
    }),
  ];
}

function rotasDoCadastro(ctx: Contexto) {
  return [
    http.put("*/v1/agentes/:papel/cadastro", async ({ params, request }) => {
      await delay(ctx.latencia);
      const corpo = cadastroValido.safeParse(await request.json());
      const alvo = achar(ctx, params.papel);
      if (!corpo.success) return problema(400, "Pedido inválido");
      if (alvo?.cadastro === undefined) return problema(404, "Agente não encontrado");
      const motivo = conflito(ctx, corpo.data.nome, alvo);
      if (motivo !== undefined) return problema(409, motivo);
      alvo.cadastro = { ...alvo.cadastro, ...corpo.data };
      return responder(ctx, alvo);
    }),
    http.post("*/v1/agentes/:papel/arquivar", async ({ params }) => {
      await delay(ctx.latencia);
      const alvo = achar(ctx, params.papel);
      if (alvo?.cadastro === undefined) return problema(404, "Agente não encontrado");
      alvo.cadastro = { ...alvo.cadastro, arquivadoEm: new Date().toISOString() };
      alvo.ligado = false;
      return responder(ctx, alvo);
    }),
    http.put("*/v1/agentes/:papel/numeros", async ({ params, request }) => {
      await delay(ctx.latencia);
      const corpo = numerosValidos.safeParse(await request.json());
      const alvo = achar(ctx, params.papel);
      if (!corpo.success) return problema(400, "Pedido inválido");
      if (alvo?.cadastro === undefined) return problema(404, "Agente não encontrado");
      alvo.cadastro = { ...alvo.cadastro, numeros: corpo.data };
      return responder(ctx, alvo);
    }),
  ];
}

// criar, editar, duplicar, arquivar e ligar números (spec 029); só o modo mock e os testes usam
export function criarHandlersDosCriados(ctx: Contexto) {
  return [...rotasDeCriar(ctx), ...rotasDoCadastro(ctx)];
}
