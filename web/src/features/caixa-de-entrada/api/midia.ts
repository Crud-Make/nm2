import type { paths } from "@/api/esquema";

// <img>, <video> e <audio> pedem pelo src (com o cookie da sessão e Range); o caminho vem do contrato
const rota = "/v1/mensagens/{id}/midia" satisfies keyof paths;

export function enderecoDaMidia(id: string, baixar = false): string {
  const caminho = rota.replace("{id}", encodeURIComponent(id));
  return baixar ? `${caminho}?baixar=true` : caminho;
}
