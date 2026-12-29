// Decide quando pedir ao Realtime que fale o resultado das ferramentas: response.create com outra resposta
// ativa é recusado (conversation_already_has_active_response) e o resultado nunca é falado.
// doc: developers.openai.com/api/reference/resources/realtime/server-events (response.created e response.done)
export interface Vez {
  ativa: boolean; // o servidor está gerando uma resposta (o áudio dela pode tocar por mais tempo)
  pessoaFalando: boolean; // ao fim da fala o VAD abre a resposta sozinho (create_response: true na sessão)
  rodando: number; // ferramentas que ainda não voltaram
  pendente: boolean; // há resultado na conversa que nenhuma resposta cobriu
  transcrevendo: Set<string | undefined>; // falas da pessoa (item_id) cujo texto ainda não chegou
}

export const vezZerada = (): Vez => ({
  ativa: false,
  pessoaFalando: false,
  rodando: 0,
  pendente: false,
  transcrevendo: new Set(),
});

export function acompanharVez(
  v: Vez,
  ev: { type: string; item_id?: string; error?: { code?: string } },
) {
  if (ev.type === "response.created") {
    v.ativa = true;
    v.pessoaFalando = false;
    v.pendente = false;
  } else if (ev.type === "response.done") v.ativa = false;
  else if (ev.type === "input_audio_buffer.speech_started") {
    v.pessoaFalando = true;
    v.transcrevendo.add(ev.item_id);
  } else if (/^conversation\.item\.input_audio_transcription\.(completed|failed)$/.test(ev.type))
    v.transcrevendo.delete(ev.item_id);
  // o pedido cruzou no caminho com uma resposta aberta pelo VAD: pede de novo quando ela acabar
  else if (ev.type === "error" && ev.error?.code === "conversation_already_has_active_response")
    v.pendente = true;
}

/** true uma vez só: quem recebe true manda o response.create. */
export function chegouAVez(v: Vez): boolean {
  if (!v.pendente || v.ativa || v.pessoaFalando || v.rodando > 0) return false;
  v.pendente = false;
  return true;
}
