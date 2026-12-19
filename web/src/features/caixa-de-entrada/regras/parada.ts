import type { components } from "@/api/esquema";

export type ParadaDaConversa = NonNullable<
  components["schemas"]["ConversaResumo"]["parada"]
>;

const HORA = 3_600_000;

// abaixo de 48 h em horas ("há 30 h"); dali em diante em dias inteiros
function haQuanto(desde: string, agora: Date): string {
  const horas = Math.max(
    0,
    Math.floor((agora.getTime() - Date.parse(desde)) / HORA),
  );
  if (horas < 48) return `há ${horas} h`;
  return `há ${Math.floor(horas / 24)} dias`;
}

export function textoDaParada(parada: ParadaDaConversa, agora: Date): string {
  if (parada.motivo === "reuniao_sem_retorno") return "Reunião sem retorno";
  const tempo = haQuanto(parada.desde, agora);
  return parada.vez === "cliente"
    ? `Cliente parado ${tempo}`
    : `Sem resposta ${tempo}`;
}
