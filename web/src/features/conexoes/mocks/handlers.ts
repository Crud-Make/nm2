import { delay, http, HttpResponse } from "msw";

import type { components } from "@/api/esquema";

type Conexao = components["schemas"]["Conexao"];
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
}

export function criarHandlersDeConexoes({
  conexoes = conexoesDeExemplo,
  latencia = 0,
  login = [],
}: Opcoes = {}) {
  const passos = [...login];
  const trocar =
    (tipo: "whatsapp" | "instagram") =>
    async ({ request }: { request: Request }) => {
      await delay(latencia);
      const { token } = (await request.json()) as { token: string };
      if (token.startsWith("ruim")) {
        return HttpResponse.json({ status: 422, title: "token invalido" }, { status: 422 });
      }
      return HttpResponse.json({
        ...(conexoes.find((c) => c.tipo === tipo) as Conexao),
        situacao: "conectado",
      });
    };
  return [
    http.get("*/v1/conexoes", async () => {
      await delay(latencia);
      return HttpResponse.json({ itens: conexoes });
    }),
    http.put("*/v1/conexoes/whatsapp/token", trocar("whatsapp")),
    http.put("*/v1/conexoes/instagram/token", trocar("instagram")),
    http.post("*/v1/conexoes/outlook", () =>
      HttpResponse.json({
        situacao: "aguardando",
        codigo: "ABCD-1234",
        link: "https://microsoft.com/devicelogin",
      }),
    ),
    http.get("*/v1/conexoes/outlook", () =>
      HttpResponse.json(
        passos.shift() ?? {
          situacao: "aguardando",
          codigo: "ABCD-1234",
          link: "https://microsoft.com/devicelogin",
        },
      ),
    ),
  ];
}
