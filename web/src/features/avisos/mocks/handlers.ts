import { delay, http, HttpResponse } from "msw";

import type { Aviso } from "../api/avisos";

interface Opcoes {
  avisos?: Aviso[];
  latencia?: number;
}

const agora = Date.now();

export const avisosDeExemplo: Aviso[] = [
  {
    id: "7d1c2b9e-0a51-4c3f-9a7e-1f0d2c3b4a51",
    tipo: "conexao_caiu",
    gravidade: "critico",
    titulo: "Conexão do WhatsApp caiu",
    corpo: "O token venceu; reconecte para voltar a receber mensagens.",
    status: "aberto",
    criadoEm: new Date(agora - 3 * 3_600_000).toISOString(),
    destino: { rota: "/conexoes", rotulo: "Abrir Conexões", semPermissao: false },
  },
  {
    id: "2f6a8e41-5b3d-4c7a-8e9f-0a1b2c3d4e5f",
    tipo: "conversa_aguardando",
    gravidade: "atencao",
    titulo: "Conversa aguardando atendente",
    status: "aberto",
    criadoEm: new Date(agora - 12 * 60_000).toISOString(),
    destino: { rota: "/caixa?aba=fila", rotulo: "Abrir a conversa", semPermissao: false },
  },
];

const problema = (status: number, title: string) =>
  HttpResponse.json({ status, title }, { status });

export function criarHandlersDeAvisos({ avisos = avisosDeExemplo, latencia = 0 }: Opcoes = {}) {
  let lista = [...avisos];
  const abertos = () => lista.filter((a) => a.status === "aberto");
  return [
    http.get("*/v1/eu", () =>
      HttpResponse.json({
        id: "u1",
        nome: "Ana",
        email: "ana@x.com",
        papel: "admin",
        escritorio: "e",
      }),
    ),
    http.get("*/v1/avisos/contagem", async () => {
      await delay(latencia);
      return HttpResponse.json({ abertos: abertos().length });
    }),
    http.get("*/v1/avisos", async ({ request }) => {
      await delay(latencia);
      const status = new URL(request.url).searchParams.get("status") ?? "aberto";
      return HttpResponse.json({ itens: lista.filter((a) => a.status === status) });
    }),
    http.patch("*/v1/avisos/:id", async ({ params, request }) => {
      await delay(latencia);
      const atual = lista.find((a) => a.id === params.id);
      if (atual === undefined) return problema(404, "aviso nao encontrado");
      const { status } = (await request.json()) as { status: Aviso["status"] };
      const igual = abertos().some((a) => a.id !== atual.id && a.tipo === atual.tipo);
      if (status === "aberto" && igual) return problema(409, "aviso igual aberto");
      const novo = { ...atual, status };
      lista = lista.map((a) => (a.id === atual.id ? novo : a));
      return HttpResponse.json(novo);
    }),
    http.post("*/v1/avisos/resolver-todos", async () => {
      await delay(latencia);
      const resolvidos = abertos().length;
      lista = lista.map((a) => ({ ...a, status: "resolvido" }));
      return HttpResponse.json({ resolvidos });
    }),
  ];
}
