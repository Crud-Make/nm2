import { delay, http, HttpResponse } from "msw";

import type { Automacao, EntradaAutomacao, Execucao } from "../api/automacoes";
import { catalogoDeExemplo } from "./catalogo";

interface Opcoes {
  regras?: Automacao[];
  execucoes?: Execucao[];
  latencia?: number;
}

const problema = (status: number, title: string) =>
  HttpResponse.json(
    { status, title },
    { status, headers: { "content-type": "application/problem+json" } },
  );

const TEMPLATE = "5a0c0000-0000-4000-8000-000000000001";
const DESTINO = "7d2f1a10-0000-4000-8000-000000000001";

const regraDeExemplo: Automacao = {
  id: "a0000000-0000-4000-8000-000000000001",
  nome: "Cobrar quem sumiu (exemplo)",
  gatilho: "sem_resposta",
  configGatilho: { horas: 48, direcao: "do_cliente" },
  alvoTipo: "conversa",
  condicoes: [],
  acoes: [{ tipo: "mandar_mensagem", texto: "Olá, {{primeiro_nome}}.", templateId: TEMPLATE }],
  ativa: false,
  alteradaPor: "Usuário de exemplo",
  alteradaEm: "2026-10-24T13:00:00Z",
};

// só o modo mock e os testes; nome com "recusada" devolve 422 do template, como o servidor
export function criarHandlersDeAutomacoes(o: Opcoes = {}) {
  const latencia = o.latencia ?? 0;
  const estado = { lista: [...(o.regras ?? [regraDeExemplo])] };
  return [
    ...handlersDasRegras(estado, latencia),
    ...handlersDoEstado(estado),
    ...handlersDasOpcoes(o.execucoes ?? []),
  ];
}

type Estado = { lista: Automacao[] };

const nova = (corpo: EntradaAutomacao, id: string = crypto.randomUUID()): Automacao => ({
  configGatilho: {},
  ...corpo,
  // como o servidor: o alvo vem do gatilho
  alvoTipo: corpo.gatilho.startsWith("tarefa.") ? "tarefa" : "conversa",
  id,
  ativa: false,
  alteradaPor: "Usuário de exemplo",
  alteradaEm: new Date().toISOString(),
});

function handlersDasRegras(estado: Estado, latencia: number) {
  return [
    http.get("*/v1/automacoes", async () => {
      await delay(latencia);
      return HttpResponse.json({ itens: estado.lista });
    }),
    http.post("*/v1/automacoes", async ({ request }) => {
      const corpo = (await request.json()) as EntradaAutomacao;
      if (corpo.nome.includes("recusada")) return problema(422, "Template não aprovado");
      const regra = nova(corpo);
      estado.lista = [...estado.lista, regra];
      return HttpResponse.json(regra, { status: 201 });
    }),
    http.patch("*/v1/automacoes/:id", async ({ params, request }) => {
      const atual = estado.lista.find((r) => r.id === params.id);
      if (atual === undefined) return problema(404, "Regra não encontrada");
      const regra = {
        ...nova((await request.json()) as EntradaAutomacao, atual.id),
        ativa: atual.ativa,
      };
      estado.lista = estado.lista.map((r) => (r.id === regra.id ? regra : r));
      return HttpResponse.json(regra);
    }),
    http.delete("*/v1/automacoes/:id", ({ params }) => {
      estado.lista = estado.lista.filter((r) => r.id !== params.id);
      return new HttpResponse(null, { status: 204 });
    }),
  ];
}

function handlersDoEstado(estado: Estado) {
  const marcar = (id: unknown, ativa: boolean) => {
    estado.lista = estado.lista.map((r) => (r.id === id ? { ...r, ativa } : r));
    const regra = estado.lista.find((r) => r.id === id);
    return regra === undefined ? problema(404, "Regra não encontrada") : HttpResponse.json(regra);
  };
  return [
    http.post("*/v1/automacoes/:id/ligar", ({ params }) => marcar(params.id, true)),
    http.post("*/v1/automacoes/:id/pausar", ({ params }) => marcar(params.id, false)),
    http.post("*/v1/automacoes/:id/duplicar", ({ params }) => {
      const atual = estado.lista.find((r) => r.id === params.id);
      if (atual === undefined) return problema(404, "Regra não encontrada");
      const copia = nova({ ...atual, nome: `${atual.nome} (cópia)` });
      estado.lista = [...estado.lista, copia];
      return HttpResponse.json(copia, { status: 201 });
    }),
  ];
}

function handlersDasOpcoes(execucoes: Execucao[]) {
  return [
    http.get("*/v1/automacoes/catalogo", () => HttpResponse.json(catalogoDeExemplo)),
    http.get("*/v1/automacoes/execucoes", ({ request }) => {
      const busca = new URL(request.url).searchParams;
      const filtradas = execucoes.filter(
        (e) =>
          (busca.get("regraId") ?? e.regraId) === e.regraId &&
          (busca.get("resultado") ?? e.resultado) === e.resultado,
      );
      const pagina = busca.get("cursor") === "2" ? 1 : 0;
      const itens = filtradas.slice(pagina * 20, pagina * 20 + 20);
      const proximoCursor = pagina === 0 && filtradas.length > 20 ? "2" : undefined;
      return HttpResponse.json({ itens, proximoCursor });
    }),
    ...handlersDeOutrasFeatures,
  ];
}

// o que o editor lê de outras specs (009, 011, 017)
const handlersDeOutrasFeatures = [
  http.get("*/v1/templates", () =>
    HttpResponse.json({
      itens: [
        {
          id: TEMPLATE,
          nome: "retomar_contato",
          idioma: "pt_BR",
          categoria: "utilidade",
          situacao: "aprovado",
          texto: "Olá, {{1}}.",
          variaveis: [],
        },
        {
          id: "5a0c0000-0000-4000-8000-000000000002",
          nome: "em_analise",
          idioma: "pt_BR",
          categoria: "utilidade",
          situacao: "em_analise",
          texto: "x",
          variaveis: [],
        },
      ],
    }),
  ),
  http.get("*/v1/destinos-webhook", () =>
    HttpResponse.json({
      itens: [
        {
          id: DESTINO,
          nome: "Planilha (exemplo)",
          url: "https://hooks.exemplo.com",
          eventos: ["lead.recebido"],
          ativo: true,
        },
      ],
    }),
  ),
  http.get("*/v1/etiquetas", () => HttpResponse.json({ itens: ["anuncio", "trabalhista"] })),
  http.get("*/v1/fontes-de-lead", () => HttpResponse.json({ itens: [] })),
];
