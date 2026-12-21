import { delay, http, HttpResponse } from "msw";

import type { components } from "@/api/esquema";

import { criarHandlersDoAcervo } from "./acervo";

type Conexao = components["schemas"]["Conexao"];
type SituacaoEvolution = components["schemas"]["SituacaoEvolution"];
type Login = {
  situacao: "aguardando" | "conectado" | "vencido" | "erro";
  codigo?: string;
  link?: string;
  email?: string;
};

export const conexoesDeExemplo: Conexao[] = [
  {
    tipo: "whatsapp",
    situacao: "conectado",
    conta: "+55 11 99999-0000",
    ultimaEm: "2026-10-23T15:00:00Z",
  },
  {
    tipo: "instagram",
    situacao: "vence_logo",
    conta: "@escritorio",
    venceEm: "2026-10-28T12:00:00Z",
  },
  { tipo: "outlook", situacao: "nao_conectado" },
  { tipo: "google_agenda", situacao: "caiu", conta: "Novaes Machado" },
];

interface Opcoes {
  conexoes?: Conexao[];
  latencia?: number;
  login?: Login[];
  // estados que o GET da Evolution devolve em ordem; o último se repete
  evolution?: SituacaoEvolution[];
}

function trocar(
  tipo: "whatsapp" | "instagram",
  conexoes: Conexao[],
  latencia: number,
) {
  return async ({ request }: { request: Request }) => {
    await delay(latencia);
    const { token } = (await request.json()) as { token: string };
    if (token.startsWith("ruim")) {
      return HttpResponse.json(
        { status: 422, title: "token invalido" },
        { status: 422 },
      );
    }
    const atual = conexoes.find((c) => c.tipo === tipo) ?? conexoesDeExemplo[0];
    return HttpResponse.json({ ...atual, situacao: "conectado" });
  };
}

const QR: SituacaoEvolution = { estado: "pareando", qrcode: "data:image/png;base64,iVBORw0KGgo=" };

const LINK = "https://microsoft.com/devicelogin";

export function criarHandlersDeConexoes({
  conexoes = conexoesDeExemplo,
  latencia = 0,
  login = [],
  evolution = [{ estado: "nao_conectado" }],
}: Opcoes = {}) {
  const estados = [...evolution];
  const passos = [...login];
  const aguardando = {
    situacao: "aguardando",
    codigo: "ABCD-1234",
    link: LINK,
  };
  return [
    http.get("*/v1/conexoes", async () => {
      await delay(latencia);
      return HttpResponse.json({ itens: conexoes });
    }),
    http.put(
      "*/v1/conexoes/whatsapp/token",
      trocar("whatsapp", conexoes, latencia),
    ),
    http.put(
      "*/v1/conexoes/instagram/token",
      trocar("instagram", conexoes, latencia),
    ),
    http.post("*/v1/conexoes/whatsapp/numeros", async ({ request }) => {
      await delay(latencia);
      const { phoneNumberId } = (await request.json()) as {
        phoneNumberId: string;
      };
      if (phoneNumberId === "999999") {
        return HttpResponse.json(
          { status: 409, title: "numero ja conectado" },
          { status: 409 },
        );
      }
      return HttpResponse.json(
        {
          numeroExibido: "+55 11 4000-0000",
          webhookCaminho: "/webhooks/whatsapp/CAMINHOSECRETO",
          verifyToken: "VERIFYSECRETO",
        },
        { status: 201 },
      );
    }),
    http.get("*/v1/conexoes/gmail", () =>
      HttpResponse.json({
        configurada: true,
        conectada: true,
        endereco: "escritorio@gmail.com",
        erro: "reconectar",
      }),
    ),
    http.get("*/v1/conexoes/drive", () =>
      HttpResponse.json({ configurada: true, conectada: false }),
    ),
    http.post("*/v1/conexoes/outlook", () => HttpResponse.json(aguardando)),
    http.get("*/v1/conexoes/outlook", () => HttpResponse.json(passos.shift() ?? aguardando)),
    http.get("*/v1/conexoes/evolution", () =>
      HttpResponse.json(estados.length > 1 ? estados.shift() : estados[0]),
    ),
    http.post("*/v1/conexoes/evolution", () => HttpResponse.json(QR)),
    http.delete("*/v1/conexoes/evolution", () => new HttpResponse(null, { status: 204 })),
    http.get("*/v1/conhecimento/canal/chaves", () => HttpResponse.json({ itens: [] })),
    http.get("*/v1/conhecimento/canal/bases", () => HttpResponse.json({ itens: [] })),
    ...criarHandlersDoAcervo(),
  ];
}
