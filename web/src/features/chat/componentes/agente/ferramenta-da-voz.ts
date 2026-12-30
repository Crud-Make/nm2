import { rodarFerramenta } from "../../api/voz-ao-vivo";
import { chegouAVez, type Vez } from "./vez-de-responder";

// o servidor lê o "sim" (spec 113, item 5) e o que guardar (spec 115, item 6a) da fala gravada na conversa: estas só saem depois dela
const DEPENDEM_DA_FALA = new Set(["propor_acao", "confirmar_acao", "lembrar"]);
const ESPERA_MAXIMA_MS = 3000;

// ferramenta que volta depois de desligar encontra o canal fechado, e send() lançaria
export function enviar(dc: RTCDataChannel, ev: { type: string; item?: object }) {
  if (dc.readyState === "open") dc.send(JSON.stringify(ev));
}

// a transcrição corre à parte da resposta e pode chegar depois do pedido da ferramenta
// (developers.openai.com/api/reference/resources/realtime/server-events, input_audio_transcription.completed)
async function esperarAFala(vez: Vez, fila: () => Promise<void>) {
  const limite = performance.now() + ESPERA_MAXIMA_MS;
  while (vez.transcrevendo.size > 0 && performance.now() < limite)
    await new Promise((ok) => setTimeout(ok, 50));
  await fila(); // lida só agora: a fala que acabou de chegar já entrou nela
}

export async function usarFerramenta(
  dc: RTCDataChannel,
  vez: Vez,
  ev: { call_id?: string; arguments?: string },
  nome: string,
  fila: () => Promise<void>,
) {
  vez.rodando++;
  let resultado: unknown;
  try {
    if (DEPENDEM_DA_FALA.has(nome)) await esperarAFala(vez, fila);
    resultado = await rodarFerramenta(nome, JSON.parse(ev.arguments ?? "{}"));
  } catch {
    resultado = { erro: "a ferramenta falhou" };
  }
  vez.rodando--;
  vez.pendente = true;
  enviar(dc, {
    type: "conversation.item.create",
    item: { type: "function_call_output", call_id: ev.call_id, output: JSON.stringify(resultado) },
  });
  if (chegouAVez(vez)) enviar(dc, { type: "response.create" });
}
