import { delay, http, HttpResponse } from "msw";

import type { paths } from "@/api/esquema";

import type { FichaProcesso, Movimentacao } from "../tipos";
import { cnjValido, contatosDeExemplo, criarFichas } from "./dados";

type NovoProcesso = paths["/v1/processos"]["post"]["requestBody"]["content"]["application/json"];
type Correcao =
  paths["/v1/movimentacoes/{id}/leitura"]["put"]["requestBody"]["content"]["application/json"];
type Edicao = paths["/v1/processos/{id}"]["patch"]["requestBody"]["content"]["application/json"];

const TAMANHO_DA_PAGINA = 20;
const ERRO_DO_NUMERO = "Número do processo inválido: confira os 20 dígitos e o dígito verificador";

function problema(status: number, title: string) {
  return HttpResponse.json({ status, title }, { status });
}

function resumo({ linhaDoTempo: _l, ...processo }: FichaProcesso) {
  return processo;
}

export function criarHandlersDeProcessos({ latencia = 0 }: { latencia?: number } = {}) {
  const fichas = criarFichas();
  const movimentacoes = () => fichas.flatMap((f) => f.linhaDoTempo);
  return [
    ...handlersDoPainel(fichas, latencia),
    ...handlersDaLista(fichas, latencia),
    ...handlersDaFicha(fichas, latencia),
    ...handlersDaLinhaDoTempo(fichas, movimentacoes, latencia),
    ...handlersDoPrazo(movimentacoes, latencia),
  ];
}

function filtrar(fichas: FichaProcesso[], busca: URLSearchParams) {
  const texto = busca.get("busca")?.toLowerCase() ?? "";
  return fichas.filter(
    (f) =>
      (busca.get("situacao") === null || f.situacao === busca.get("situacao")) &&
      (busca.get("semCliente") !== "true" || f.cliente === undefined) &&
      (busca.get("parado") !== "true" || (f.situacao === "ativo" && (f.diasParado ?? 0) > 31)) &&
      (texto === "" ||
        f.numeroCnj.includes(texto.replace(/\D/g, "") || "-") ||
        (f.parteContraria ?? "").toLowerCase().includes(texto)),
  );
}

function cadastrar(fichas: FichaProcesso[], corpo: NovoProcesso) {
  const numero = corpo.numeroCnj.replace(/\D/g, "");
  if (!cnjValido(numero)) return problema(400, ERRO_DO_NUMERO);
  const existente = fichas.find((f) => f.numeroCnj === numero);
  if (existente) return HttpResponse.json(resumo(existente), { status: 200 });
  const contato = contatosDeExemplo.find((c) => c.id === corpo.contatoId);
  if (corpo.contatoId !== undefined && contato === undefined) {
    return problema(404, "Contato não encontrado");
  }
  const nova: FichaProcesso = {
    id: crypto.randomUUID(),
    numeroCnj: numero,
    cliente: contato && { id: contato.id, nome: contato.nome },
    ligadoPor: contato ? "equipe" : "ninguem",
    area: corpo.area,
    parteContraria: corpo.parteContraria,
    situacao: corpo.situacao ?? "ativo",
    segredoJustica: corpo.segredoJustica ?? false,
    linhaDoTempo: [],
  };
  fichas.unshift(nova);
  return HttpResponse.json(resumo(nova), { status: 201 });
}

function handlersDaLista(fichas: FichaProcesso[], latencia: number) {
  return [
    http.get("*/v1/processos", async ({ request }) => {
      await delay(latencia);
      const busca = new URL(request.url).searchParams;
      const filtradas = filtrar(fichas, busca);
      const inicio = Number(busca.get("depois") ?? 0);
      const fim = inicio + TAMANHO_DA_PAGINA;
      return HttpResponse.json({
        itens: filtradas.slice(inicio, fim).map(resumo),
        proximo: fim < filtradas.length ? String(fim) : undefined,
      });
    }),
    http.post("*/v1/processos", async ({ request }) => {
      await delay(latencia);
      return cadastrar(fichas, (await request.json()) as NovoProcesso);
    }),
    http.get("*/v1/contatos", async ({ request }) => {
      await delay(latencia);
      const busca = (new URL(request.url).searchParams.get("busca") ?? "").toLowerCase();
      return HttpResponse.json({
        itens: contatosDeExemplo.filter((c) => c.nome.toLowerCase().includes(busca)),
      });
    }),
  ];
}

function handlersDaFicha(fichas: FichaProcesso[], latencia: number) {
  const achar = (id: unknown) => fichas.find((f) => f.id === id);
  return [
    http.get("*/v1/processos/:id", async ({ params }) => {
      await delay(latencia);
      const f = achar(params.id);
      return f ? HttpResponse.json(f) : problema(404, "Processo não encontrado");
    }),
    http.patch("*/v1/processos/:id", async ({ params, request }) => {
      await delay(latencia);
      const f = achar(params.id);
      if (!f) return problema(404, "Processo não encontrado");
      const edicao = (await request.json()) as Edicao;
      Object.assign(f, edicao, {
        area: edicao.area === "" ? undefined : (edicao.area ?? f.area),
        parteContraria:
          edicao.parteContraria === "" ? undefined : (edicao.parteContraria ?? f.parteContraria),
      });
      return HttpResponse.json(resumo(f));
    }),
    // processo que não é daqui fica com o handler da aba Movimentações (modo mock)
    http.put("*/v1/processos/:id/contato", async ({ params, request }) => {
      const f = achar(params.id);
      if (!f) return undefined;
      await delay(latencia);
      const { contatoId } = (await request.json()) as { contatoId: string };
      const contato = contatosDeExemplo.find((c) => c.id === contatoId);
      if (!contato) return problema(404, "Contato não encontrado");
      Object.assign(f, { cliente: { id: contato.id, nome: contato.nome }, ligadoPor: "equipe" });
      return HttpResponse.json({ id: f.id, numeroCnj: f.numeroCnj, cliente: f.cliente });
    }),
  ];
}

function lancar(f: FichaProcesso, corpo: { dataMovimento: string; texto: string }) {
  const nova: Movimentacao = {
    id: crypto.randomUUID(),
    processoId: f.id,
    numeroCnj: f.numeroCnj,
    origem: "manual",
    recebidoEm: new Date().toISOString(),
    ...corpo,
  };
  f.linhaDoTempo = [nova, ...f.linhaDoTempo].sort((a, b) =>
    (b.dataMovimento ?? "").localeCompare(a.dataMovimento ?? ""),
  );
  return HttpResponse.json(nova, { status: 201 });
}

function handlersDaLinhaDoTempo(
  fichas: FichaProcesso[],
  movimentacoes: () => Movimentacao[],
  latencia: number,
) {
  return [
    http.post("*/v1/processos/:id/movimentacoes", async ({ params, request }) => {
      await delay(latencia);
      const f = fichas.find((x) => x.id === params.id);
      if (!f) return problema(404, "Processo não encontrado");
      return lancar(f, (await request.json()) as { dataMovimento: string; texto: string });
    }),
    http.put("*/v1/movimentacoes/:id/leitura", async ({ params, request }) => {
      await delay(latencia);
      const m = movimentacoes().find((x) => x.id === params.id);
      if (!m) return problema(404, "Movimentação não encontrada");
      const corpo = (await request.json()) as Correcao;
      m.leitura = { ...m.leitura, ...corpo, situacao: "lida", editadaPelaEquipe: true };
      return HttpResponse.json(m);
    }),
  ];
}

// mock: conta só fim de semana; o servidor também pula os feriados nacionais
function dataLimite(dias: number, corrido: boolean): string {
  const d = new Date();
  for (let restantes = dias; restantes > 0;) {
    d.setDate(d.getDate() + 1);
    if (corrido || (d.getDay() !== 0 && d.getDay() !== 6)) restantes -= 1;
  }
  return d.toISOString().slice(0, 10);
}

function handlersDoPainel(fichas: FichaProcesso[], latencia: number) {
  return [
    http.get("*/v1/processos/painel", async ({ request }) => {
      await delay(latencia);
      const periodo = new URL(request.url).searchParams.get("periodo") ?? "30";
      return HttpResponse.json(numerosDoPainel(periodo));
    }),
    http.get("*/v1/processos/prazos", async () => {
      await delay(latencia);
      return HttpResponse.json({ itens: prazosDeExemplo(fichas) });
    }),
  ];
}

function numerosDoPainel(periodo: string) {
  const vazio = periodo === "hoje";
  return {
    chegaram: { hoje: vazio ? 0 : 2, seteDias: vazio ? 0 : 5 },
    leitura: { naoLidas: vazio ? 0 : 3, aConferir: vazio ? 0 : 1, analisadas: vazio ? 0 : 4 },
    prazos: {
      vencidos: 2,
      vencemHoje: 1,
      vencemHojeOuAmanha: 2,
      vencemEm3: 3,
      proximos7: 4,
      abertos: 6,
    },
    porDia: vazio ? [] : [{ dia: "2026-10-30", total: 2 }],
    porTribunal: vazio ? [] : [{ tribunal: "TJBA", total: 2 }],
    porTipo: vazio ? [] : [{ tipo: "intimacao", total: 2 }],
    processos: { parados: 1, emAndamento: 8, emProducao: 2 },
  };
}

function prazosDeExemplo(fichas: FichaProcesso[]) {
  const ficha = fichas[0];
  if (ficha === undefined) return [];
  return [
    {
      id: "50000000-0000-4000-8000-000000000009",
      movimentacaoId: ficha.linhaDoTempo[0]?.id ?? ficha.id,
      processoId: ficha.id,
      numeroCnj: ficha.numeroCnj,
      parteContraria: ficha.parteContraria,
      dataLimite: "2026-10-28",
      dias: 5,
      corrido: false,
      tipo: "intimacao",
      resumoEquipe: "Contestar o aviso",
    },
  ];
}

function handlersDoPrazo(movimentacoes: () => Movimentacao[], latencia: number) {
  return [
    http.put("*/v1/movimentacoes/:id/prazo", async ({ params, request }) => {
      await delay(latencia);
      const m = movimentacoes().find((x) => x.id === params.id);
      if (!m) return problema(404, "Movimentação não encontrada");
      const { dias, corrido } = (await request.json()) as { dias: number; corrido: boolean };
      m.prazo = {
        id: m.prazo?.id ?? crypto.randomUUID(),
        dias,
        corrido,
        dataLimite: dataLimite(dias, corrido),
      };
      return HttpResponse.json(m.prazo);
    }),
    http.post("*/v1/prazos/:id/cumprir", async ({ params }) => {
      await delay(latencia);
      const prazo = movimentacoes().find((m) => m.prazo?.id === params.id)?.prazo;
      if (!prazo) return problema(404, "Prazo não encontrado");
      prazo.cumpridoEm ??= new Date().toISOString();
      return HttpResponse.json(prazo);
    }),
  ];
}
